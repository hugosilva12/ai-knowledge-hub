package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const cookieName = "kh_access"
const sessionLifetime = 12 * time.Hour
const issuer = "ai-knowledge-hub"
const audience = "knowledge-hub-web"

var usernamePattern = regexp.MustCompile(`^[a-z0-9_]{3,32}$`)
var ErrNotFound = errors.New("not found")
var ErrUsernameTaken = errors.New("username taken")

type User struct {
	ID                     int64
	Username, PasswordHash string
}
type Repository interface {
	CreateUser(context.Context, string, string) (User, error)
	FindUser(context.Context, string) (User, error)
	CreateSession(context.Context, string, int64, time.Time) error
	SessionUser(context.Context, string, int64) (User, error)
	RevokeSession(context.Context, string, int64) error
}

type Manager struct {
	repo           Repository
	secret         []byte
	dummyHash      []byte
	secureCookie   bool
	allowedOrigins map[string]struct{}
	mu             sync.Mutex
	attempts       map[string]attempt
}
type attempt struct {
	Count int
	Reset time.Time
}
type identityKey struct{}
type claims struct {
	Subject  string `json:"sub"`
	Session  string `json:"sid"`
	Issuer   string `json:"iss"`
	Audience string `json:"aud"`
	IssuedAt int64  `json:"iat"`
	Expires  int64  `json:"exp"`
}

func New(repo Repository, secret string, secureCookie bool, origins string) (*Manager, error) {
	if repo == nil || len(secret) < 32 {
		return nil, errors.New("AUTH_JWT_SECRET must contain at least 32 bytes")
	}
	dummyHash, err := bcrypt.GenerateFromPassword([]byte("invalid-account-placeholder"), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	allowed := make(map[string]struct{})
	for _, origin := range strings.Split(origins, ",") {
		origin = strings.TrimSpace(origin)
		if origin != "" {
			allowed[origin] = struct{}{}
		}
	}
	return &Manager{repo: repo, secret: []byte(secret), dummyHash: dummyHash, secureCookie: secureCookie, allowedOrigins: allowed, attempts: make(map[string]attempt)}, nil
}

func UserID(ctx context.Context) int64 {
	id, _ := ctx.Value(identityKey{}).(int64)
	return id
}

// WithUserID attaches a validated identity to a request context.
func WithUserID(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, identityKey{}, id)
}

func (m *Manager) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			next.ServeHTTP(w, r)
			return
		case "/auth/register":
			m.register(w, r)
			return
		case "/auth/login":
			m.login(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if !jsonRequest(r) {
				writeError(w, http.StatusUnsupportedMediaType, "application/json required")
				return
			}
			if !m.sameOrigin(r) {
				writeError(w, http.StatusForbidden, "invalid request origin")
				return
			}
		}
		user, token, err := m.authenticate(r)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				writeError(w, http.StatusUnauthorized, "unauthorized")
			} else {
				slog.Error("auth lookup", "error", err)
				writeError(w, http.StatusServiceUnavailable, "authentication unavailable")
			}
			return
		}
		switch r.URL.Path {
		case "/auth/session":
			if r.Method != http.MethodGet {
				methodNotAllowed(w, http.MethodGet)
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"username": user.Username})
			return
		case "/auth/logout":
			if r.Method != http.MethodPost {
				methodNotAllowed(w, http.MethodPost)
				return
			}
			if err := m.repo.RevokeSession(r.Context(), token.Session, user.ID); err != nil {
				slog.Error("revoke session", "error", err)
				writeError(w, http.StatusServiceUnavailable, "authentication unavailable")
				return
			}
			m.clearCookie(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithUserID(r.Context(), user.ID)))
	})
}

func (m *Manager) register(w http.ResponseWriter, r *http.Request) {
	if !m.authPost(w, r) {
		return
	}
	username, password, ok := credentials(w, r)
	if !ok {
		return
	}
	if !usernamePattern.MatchString(username) || len(password) < 8 || len(password) > 72 {
		writeError(w, http.StatusBadRequest, "username must be 3-32 lowercase letters, digits or underscores; password must be 8-72 bytes")
		return
	}
	if !m.allow(r, "register") {
		writeError(w, http.StatusTooManyRequests, "too many attempts; try again later")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create account")
		return
	}
	user, err := m.repo.CreateUser(r.Context(), username, string(hash))
	if errors.Is(err, ErrUsernameTaken) {
		writeError(w, http.StatusConflict, "username already exists")
		return
	}
	if err != nil {
		slog.Error("create user", "error", err)
		writeError(w, http.StatusServiceUnavailable, "authentication unavailable")
		return
	}
	if err := m.startSession(w, r, user); err != nil {
		slog.Error("create session", "error", err)
		writeError(w, http.StatusServiceUnavailable, "authentication unavailable")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"username": user.Username})
}

func (m *Manager) login(w http.ResponseWriter, r *http.Request) {
	if !m.authPost(w, r) {
		return
	}
	username, password, ok := credentials(w, r)
	if !ok {
		return
	}
	if !m.allow(r, "login") {
		writeError(w, http.StatusTooManyRequests, "too many attempts; try again later")
		return
	}
	user, err := m.repo.FindUser(r.Context(), username)
	if err != nil && !errors.Is(err, ErrNotFound) {
		slog.Error("find user", "error", err)
		writeError(w, http.StatusServiceUnavailable, "authentication unavailable")
		return
	}
	// Run bcrypt even for unknown users to avoid a fast username enumeration path.
	hash := []byte(user.PasswordHash)
	if len(hash) == 0 {
		hash = m.dummyHash
	}
	valid := bcrypt.CompareHashAndPassword(hash, []byte(password)) == nil
	if errors.Is(err, ErrNotFound) || !valid {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if err := m.startSession(w, r, user); err != nil {
		slog.Error("create session", "error", err)
		writeError(w, http.StatusServiceUnavailable, "authentication unavailable")
		return
	}
	m.clearAttempts(r, "login")
	writeJSON(w, http.StatusOK, map[string]string{"username": user.Username})
}

func (m *Manager) startSession(w http.ResponseWriter, r *http.Request, user User) error {
	idBytes := make([]byte, 32)
	if _, err := rand.Read(idBytes); err != nil {
		return err
	}
	id := base64.RawURLEncoding.EncodeToString(idBytes)
	now := time.Now()
	expires := now.Add(sessionLifetime)
	if err := m.repo.CreateSession(r.Context(), id, user.ID, expires); err != nil {
		return err
	}
	token, err := m.sign(claims{Subject: strconv.FormatInt(user.ID, 10), Session: id, Issuer: issuer, Audience: audience, IssuedAt: now.Unix(), Expires: expires.Unix()})
	if err != nil {
		_ = m.repo.RevokeSession(r.Context(), id, user.ID)
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, Path: "/", HttpOnly: true, Secure: m.secureCookie, SameSite: http.SameSiteStrictMode, MaxAge: int(sessionLifetime.Seconds())})
	return nil
}

func (m *Manager) authenticate(r *http.Request) (User, claims, error) {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return User{}, claims{}, ErrNotFound
	}
	token, err := m.verify(cookie.Value)
	if err != nil {
		return User{}, claims{}, ErrNotFound
	}
	id, _ := strconv.ParseInt(token.Subject, 10, 64)
	user, err := m.repo.SessionUser(r.Context(), token.Session, id)
	return user, token, err
}

func (m *Manager) sign(value claims) (string, error) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	part := header + "." + base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, m.secret)
	_, _ = mac.Write([]byte(part))
	return part + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func (m *Manager) verify(token string) (claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 || len(token) > 2048 {
		return claims{}, ErrNotFound
	}
	if parts[0] != base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) {
		return claims{}, ErrNotFound
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return claims{}, ErrNotFound
	}
	mac := hmac.New(sha256.New, m.secret)
	_, _ = mac.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return claims{}, ErrNotFound
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return claims{}, ErrNotFound
	}
	var value claims
	if json.Unmarshal(payload, &value) != nil || value.Issuer != issuer || value.Audience != audience || value.Session == "" || value.Expires <= time.Now().Unix() || value.IssuedAt > time.Now().Unix()+60 {
		return claims{}, ErrNotFound
	}
	id, err := strconv.ParseInt(value.Subject, 10, 64)
	if err != nil || id <= 0 {
		return claims{}, ErrNotFound
	}
	return value, nil
}

func (m *Manager) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Path: "/", HttpOnly: true, Secure: m.secureCookie, SameSite: http.SameSiteStrictMode, MaxAge: -1})
}

func (m *Manager) allow(r *http.Request, action string) bool {
	key := attemptKey(r, action)
	m.mu.Lock()
	defer m.mu.Unlock()
	item := m.attempts[key]
	if time.Now().After(item.Reset) {
		item = attempt{Reset: time.Now().Add(15 * time.Minute)}
	}
	if item.Count >= 10 {
		return false
	}
	item.Count++
	m.attempts[key] = item
	return true
}

func (m *Manager) clearAttempts(r *http.Request, action string) {
	m.mu.Lock()
	delete(m.attempts, attemptKey(r, action))
	m.mu.Unlock()
}

func attemptKey(r *http.Request, action string) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return action + ":" + host
}

func (m *Manager) authPost(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return false
	}
	if !jsonRequest(r) {
		writeError(w, http.StatusUnsupportedMediaType, "application/json required")
		return false
	}
	if !m.sameOrigin(r) {
		writeError(w, http.StatusForbidden, "invalid request origin")
		return false
	}
	return true
}
func (m *Manager) sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	if origin == "http://"+r.Host || origin == "https://"+r.Host {
		return true
	}
	_, ok := m.allowedOrigins[origin]
	return ok
}
func credentials(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if decoder.Decode(&input) != nil || decoder.Decode(&struct{}{}) != io.EOF || input.Username == "" || input.Password == "" {
		writeError(w, http.StatusBadRequest, "invalid login request")
		return "", "", false
	}
	return strings.ToLower(strings.TrimSpace(input.Username)), input.Password, true
}
func jsonRequest(r *http.Request) bool {
	return strings.EqualFold(strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]), "application/json")
}
func methodNotAllowed(w http.ResponseWriter, method string) {
	w.Header().Set("Allow", method)
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

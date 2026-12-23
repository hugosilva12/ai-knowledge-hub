package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type testRepo struct {
	mu       sync.Mutex
	users    map[string]User
	sessions map[string]struct {
		userID  int64
		expires time.Time
		revoked bool
	}
}

func newTestRepo() *testRepo {
	return &testRepo{users: map[string]User{}, sessions: map[string]struct {
		userID  int64
		expires time.Time
		revoked bool
	}{}}
}
func (s *testRepo) CreateUser(_ context.Context, username, hash string) (User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[username]; ok {
		return User{}, ErrUsernameTaken
	}
	user := User{ID: int64(len(s.users) + 1), Username: username, PasswordHash: hash}
	s.users[username] = user
	return user, nil
}
func (s *testRepo) FindUser(_ context.Context, username string) (User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	user, ok := s.users[username]
	if !ok {
		return User{}, ErrNotFound
	}
	return user, nil
}
func (s *testRepo) CreateSession(_ context.Context, id string, userID int64, expires time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[id] = struct {
		userID  int64
		expires time.Time
		revoked bool
	}{userID: userID, expires: expires}
	return nil
}
func (s *testRepo) SessionUser(_ context.Context, id string, userID int64) (User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[id]
	if !ok || session.userID != userID || session.revoked || !session.expires.After(time.Now()) {
		return User{}, ErrNotFound
	}
	for _, user := range s.users {
		if user.ID == userID {
			return user, nil
		}
	}
	return User{}, ErrNotFound
}
func (s *testRepo) RevokeSession(_ context.Context, id string, userID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	session := s.sessions[id]
	if session.userID == userID {
		session.revoked = true
		s.sessions[id] = session
	}
	return nil
}

func TestRegistrationLoginAndRevocation(t *testing.T) {
	repo := newTestRepo()
	manager, err := New(repo, strings.Repeat("s", 32), false, "http://localhost:5173")
	if err != nil {
		t.Fatal(err)
	}
	handler := manager.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	call := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if method == http.MethodPost {
			req.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	if got := call(http.MethodGet, "/documents", "", nil).Code; got != http.StatusUnauthorized {
		t.Fatalf("anonymous access: %d", got)
	}
	register := call(http.MethodPost, "/auth/register", `{"username":"alice","password":"a long password"}`, nil)
	if register.Code != http.StatusCreated {
		t.Fatalf("register: %d %s", register.Code, register.Body.String())
	}
	cookie := register.Result().Cookies()[0]
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatalf("unsafe cookie: %+v", cookie)
	}
	if got := call(http.MethodGet, "/auth/session", "", cookie).Code; got != http.StatusOK {
		t.Fatalf("session: %d", got)
	}
	if got := call(http.MethodGet, "/documents", "", cookie).Code; got != http.StatusOK {
		t.Fatalf("authorized: %d", got)
	}
	if got := call(http.MethodPost, "/auth/register", `{"username":"alice","password":"a long password"}`, nil).Code; got != http.StatusConflict {
		t.Fatalf("duplicate username: %d", got)
	}
	if got := call(http.MethodPost, "/auth/login", `{"username":"alice","password":"wrong password"}`, nil).Code; got != http.StatusUnauthorized {
		t.Fatalf("wrong password: %d", got)
	}
	if got := call(http.MethodPost, "/auth/logout", "", cookie).Code; got != http.StatusNoContent {
		t.Fatalf("logout: %d", got)
	}
	if got := call(http.MethodGet, "/documents", "", cookie).Code; got != http.StatusUnauthorized {
		t.Fatalf("revoked access: %d", got)
	}
	login := call(http.MethodPost, "/auth/login", `{"username":"alice","password":"a long password"}`, nil)
	if login.Code != http.StatusOK {
		t.Fatalf("login: %d %s", login.Code, login.Body.String())
	}
	other := login.Result().Cookies()[0]
	other.Value += "x"
	if got := call(http.MethodGet, "/documents", "", other).Code; got != http.StatusUnauthorized {
		t.Fatalf("tampered JWT: %d", got)
	}
	newManager, _ := New(repo, strings.Repeat("s", 32), false, "http://localhost:5173")
	valid := login.Result().Cookies()[0]
	request := httptest.NewRequest(http.MethodGet, "/documents", nil)
	request.AddCookie(valid)
	response := httptest.NewRecorder()
	newManager.Wrap(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })).ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("session did not survive manager restart: %d", response.Code)
	}
}

func TestRegistrationValidationAndOrigin(t *testing.T) {
	manager, _ := New(newTestRepo(), strings.Repeat("s", 32), true, "http://localhost:5173")
	handler := manager.Wrap(http.NotFoundHandler())
	for _, body := range []string{`{"username":"A","password":"a long password"}`, `{"username":"alice","password":"short"}`} {
		req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("invalid registration: %d", res.Code)
		}
	}
	req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(`{"username":"alice","password":"a long password"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://attacker.example")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusForbidden {
		t.Fatalf("cross-origin registration: %d", res.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(`{"username":"alice","password":"password"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://localhost:5173")
	res = httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("configured frontend origin: %d %s", res.Code, res.Body.String())
	}
}

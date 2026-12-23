import React, { useEffect, useState, type FormEvent } from 'react'
import ReactDOM from 'react-dom/client'
import App from './App'
import { api } from './api'
import './style.css'

function AuthGate() {
  const [username, setUsername] = useState<string | null>(null)
  const [checking, setChecking] = useState(true)
  const [loginName, setLoginName] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const [mode, setMode] = useState<'login' | 'register'>('login')

  useEffect(() => {
    let active = true
    api.session().then(session => { if (active) setUsername(session.username) }).catch(() => {}).finally(() => { if (active) setChecking(false) })
    const expire = () => setUsername(null)
    window.addEventListener('auth:expired', expire)
    return () => { active = false; window.removeEventListener('auth:expired', expire) }
  }, [])

  async function login(event: FormEvent) {
    event.preventDefault()
    setLoading(true)
    setError('')
    try {
      const session = mode === 'login' ? await api.login(loginName.trim(), password) : await api.register(loginName.trim(), password)
      setUsername(session.username)
      setPassword('')
    } catch (cause) { setError((cause as Error).message) }
    finally { setLoading(false) }
  }

  async function logout() {
    setError('')
    try { await api.logout(); setUsername(null) }
    catch (cause) { setError((cause as Error).message) }
  }

  if (checking) return <div className="auth-screen"><div className="auth-card">A verificar sessão…</div></div>
  if (username) return <App username={username} onLogout={() => void logout()} authError={error} />
  return <div className="auth-screen"><div className="auth-card"><div className="auth-brand"><span>✳</span><strong>knowledge<i>hub</i></strong></div><div className="eyebrow">{mode === 'login' ? 'BEM-VINDO DE VOLTA' : 'CRIA A TUA CONTA'}</div><h1>{mode === 'login' ? <>Entra no teu<br /><em>workspace.</em></> : <>Começa o teu<br /><em>workspace.</em></>}</h1><p>{mode === 'login' ? 'O teu conhecimento está à tua espera.' : 'Cria uma conta para guardar os teus documentos.'}</p><form onSubmit={login}><label htmlFor="username">Utilizador</label><input id="username" autoComplete="username" required minLength={3} maxLength={32} pattern="[a-z0-9_]+" value={loginName} onChange={event => setLoginName(event.target.value)} placeholder="letras minúsculas, números ou _" /><label htmlFor="password">Palavra-passe</label><input id="password" type="password" autoComplete={mode === 'login' ? 'current-password' : 'new-password'} required minLength={mode === 'register' ? 8 : undefined} value={password} onChange={event => setPassword(event.target.value)} placeholder={mode === 'register' ? 'Pelo menos 8 caracteres' : 'A tua palavra-passe'} />{error && <div className="notice error" role="alert">{error}</div>}<button className="primary-button" type="submit" disabled={loading}>{loading ? 'A processar…' : mode === 'login' ? 'Entrar no workspace' : 'Criar conta'} <span aria-hidden="true">→</span></button></form><button className="auth-switch" onClick={() => { setMode(mode === 'login' ? 'register' : 'login'); setError(''); setPassword('') }}>{mode === 'login' ? 'Ainda não tens conta? Regista-te' : 'Já tens conta? Entra'}</button></div><div className="auth-decoration" aria-hidden="true"><div className="auth-ring" /><span>✳</span><h2>O lugar certo para<br />as tuas ideias.</h2></div></div>
}

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode><AuthGate /></React.StrictMode>,
)

export type Document = { id: string; title: string; content: string }

type ApiError = { error?: string }

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Response
  try {
    response = await fetch(path, init)
  } catch {
    throw new Error('Não foi possível ligar à API. Confirma se o servidor está ligado.')
  }

  if (!response.ok) {
    if (response.status === 401 && path !== '/auth/login' && path !== '/auth/register') window.dispatchEvent(new Event('auth:expired'))
    const body = await response.json().catch(() => ({})) as ApiError
    if (path === '/chat' && response.status === 502) {
      throw new Error('O modelo de IA está indisponível. Confirma que o Ollama está ligado e que o modelo está instalado.')
    }
    throw new Error(body.error || `A API devolveu o erro ${response.status}.`)
  }
  return response.json() as Promise<T>
}

export const api = {
  session: () => request<{ username: string }>('/auth/session'),
  login: (username: string, password: string) => request<{ username: string }>('/auth/login', {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ username, password }),
  }),
  register: (username: string, password: string) => request<{ username: string }>('/auth/register', {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ username, password }),
  }),
  logout: async () => {
    let response: Response
    try { response = await fetch('/auth/logout', { method: 'POST', headers: { 'Content-Type': 'application/json' } }) }
    catch { throw new Error('Não foi possível terminar a sessão. Tenta novamente.') }
    if (!response.ok) throw new Error('Não foi possível terminar a sessão. Tenta novamente.')
  },
  documents: () => request<Document[]>('/documents'),
  createDocument: (title: string, content: string) => request<Document>('/documents', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ title, content }),
  }),
  chat: (question: string) => request<{ answer: string }>('/chat', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ question }),
  }),
}

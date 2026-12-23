import { useEffect, useState, type FormEvent } from 'react'
import { api, type Document } from './api'

type View = 'overview' | 'documents' | 'chat'
type Message = { role: 'user' | 'assistant'; text: string }

const icons = {
  grid: <><rect x="3" y="3" width="7" height="7" rx="1.5" /><rect x="14" y="3" width="7" height="7" rx="1.5" /><rect x="3" y="14" width="7" height="7" rx="1.5" /><rect x="14" y="14" width="7" height="7" rx="1.5" /></>,
  file: <><path d="M13 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V10z" /><path d="M13 3v7h7M8 15h8M8 18h5" /></>,
  chat: <path d="M21 11.5a8.5 8.5 0 0 1-8.5 8.5 9 9 0 0 1-4-.9L3 21l1.9-5.5a9 9 0 0 1-.9-4A8.5 8.5 0 0 1 12.5 3a8.5 8.5 0 0 1 8.5 8.5z" />,
  plus: <path d="M12 5v14M5 12h14" />,
  arrow: <path d="M5 12h14m-6-6 6 6-6 6" />,
  spark: <><path d="m12 3 1.9 6.1L20 11l-6.1 1.9L12 19l-1.9-6.1L4 11l6.1-1.9L12 3z" /><path d="m19 18 .5 1.5L21 20l-1.5.5L19 22l-.5-1.5L17 20l1.5-.5L19 18z" /></>,
  close: <path d="M18 6 6 18M6 6l12 12" />,
  refresh: <path d="M20 11a8 8 0 1 0-2.4 6M20 4v7h-7" />,
} as const

function Icon({ name, size = 20 }: { name: keyof typeof icons; size?: number }) {
  return <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">{icons[name]}</svg>
}

export default function App({ username, onLogout, authError }: { username: string; onLogout: () => void; authError: string }) {
  const [view, setView] = useState<View>('overview')
  const [documents, setDocuments] = useState<Document[]>([])
  const [loadingDocuments, setLoadingDocuments] = useState(true)
  const [documentsError, setDocumentsError] = useState('')
  const [showForm, setShowForm] = useState(false)
  const [title, setTitle] = useState('')
  const [content, setContent] = useState('')
  const [saving, setSaving] = useState(false)
  const [formError, setFormError] = useState('')
  const [question, setQuestion] = useState('')
  const [messages, setMessages] = useState<Message[]>([])
  const [asking, setAsking] = useState(false)
  const [chatError, setChatError] = useState('')

  async function loadDocuments() {
    setLoadingDocuments(true)
    setDocumentsError('')
    try { setDocuments(await api.documents()) }
    catch (error) { setDocumentsError((error as Error).message) }
    finally { setLoadingDocuments(false) }
  }

  useEffect(() => { void loadDocuments() }, [])

  async function submitDocument(event: FormEvent) {
    event.preventDefault()
    if (!title.trim() || !content.trim()) return
    setSaving(true)
    setFormError('')
    try {
      const created = await api.createDocument(title.trim(), content.trim())
      setDocuments(current => [...current, created])
      setTitle('')
      setContent('')
      setShowForm(false)
      setView('documents')
    } catch (error) { setFormError((error as Error).message) }
    finally { setSaving(false) }
  }

  async function submitQuestion(event: FormEvent) {
    event.preventDefault()
    const text = question.trim()
    if (!text || asking) return
    setMessages(current => [...current, { role: 'user', text }])
    setQuestion('')
    setChatError('')
    setAsking(true)
    try {
      const { answer } = await api.chat(text)
      setMessages(current => [...current, { role: 'assistant', text: answer }])
    } catch (error) { setChatError((error as Error).message); setQuestion(text) }
    finally { setAsking(false) }
  }

  const pageTitle = { overview: 'Visão geral', documents: 'Documentos', chat: 'Conversar com IA' }[view]

  return <div className="app-shell">
    <aside className="sidebar">
      <div className="brand"><div className="brand-mark"><span>✳</span></div><div><strong>knowledge<span>hub</span></strong><small>YOUR INTELLIGENT WORKSPACE</small></div></div>
      <div className="sidebar-label">WORKSPACE</div>
      <nav aria-label="Navegação principal">
        {([['overview', 'Visão geral', 'grid'], ['documents', 'Documentos', 'file'], ['chat', 'Conversar com IA', 'chat']] as const).map(([id, label, icon]) =>
          <button key={id} className={`nav-item ${view === id ? 'active' : ''}`} onClick={() => setView(id)}><Icon name={icon} size={18} /><span>{label}</span>{id === 'documents' && <em>{documents.length}</em>}</button>
        )}
      </nav>
      <div className="sidebar-bottom"><div className="sidebar-tip"><span className="tip-icon"><Icon name="spark" size={18} /></span><strong>O teu espaço de conhecimento</strong><p>Organiza documentos e explora ideias num só lugar.</p></div><div className="sidebar-foot"><span className="avatar">{username.slice(0, 2).toUpperCase()}</span><div><strong>{username}</strong><small>Sessão ativa</small></div><button className="logout-button" onClick={onLogout}>Sair</button></div></div>
    </aside>

    <main className="main">
      <header className="topbar"><div className="breadcrumb">Workspace <span>/</span> <strong>{pageTitle}</strong></div><div className="topbar-right"><span className={`status-dot ${documentsError ? 'offline' : ''}`} /> {documentsError ? 'API indisponível' : 'Workspace local'}<span className="top-avatar">{username.slice(0, 2).toUpperCase()}</span><button className="mobile-logout" onClick={onLogout}>Sair</button></div></header>
      <div className="content">
        {authError && <div className="notice error" role="alert">{authError}</div>}
        {view === 'overview' && <>
          <div className="eyebrow">O TEU ESPAÇO DE TRABALHO <span className="eyebrow-line" /></div>
          <div className="hero"><div><div className="hero-kicker"><Icon name="spark" size={16} /> CONHECIMENTO, ORGANIZADO</div><h1>As tuas ideias,<br /><i>num só lugar.</i></h1><p>Guarda o que importa, explora os teus documentos e conversa com IA para ir mais longe.</p><button className="primary-button" onClick={() => setShowForm(true)}>Adicionar documento <Icon name="arrow" size={17} /></button></div><div className="hero-art" aria-hidden="true"><div className="orbit orbit-one" /><div className="orbit orbit-two" /><div className="art-card art-card-back"><span>✦</span><div /><div /></div><div className="art-card art-card-front"><div className="art-top"><span>✳</span><span>•••</span></div><div className="art-line long" /><div className="art-line medium" /><div className="art-line short" /><div className="art-chip">KNOWLEDGE</div></div><span className="art-star star-one">✦</span><span className="art-star star-two">✳</span></div></div>
          <div className="section-heading"><div><div className="eyebrow">COMEÇA POR AQUI</div><h2>O teu workspace</h2><p>Tudo o que precisas para transformar informação em conhecimento.</p></div></div>
          <div className="feature-grid"><button className="feature-card" onClick={() => setView('documents')}><span className="feature-icon lavender"><Icon name="file" size={23} /></span><span className="feature-arrow"><Icon name="arrow" size={18} /></span><strong>Documentos</strong><p>Consulta e organiza a tua base de conhecimento.</p><span className="feature-meta">{loadingDocuments ? 'A carregar…' : `${documents.length} ${documents.length === 1 ? 'documento' : 'documentos'} guardados`}</span></button><button className="feature-card" onClick={() => setView('chat')}><span className="feature-icon peach"><Icon name="chat" size={23} /></span><span className="feature-arrow"><Icon name="arrow" size={18} /></span><strong>Conversar com IA</strong><p>Faz perguntas e explora novas perspetivas.</p><span className="feature-meta">Chat disponível</span></button></div>
          <div className="recent-section"><div className="section-row"><div><div className="eyebrow">BIBLIOTECA</div><h2>Documentos recentes</h2></div><button className="text-button" onClick={() => setView('documents')}>Ver todos <Icon name="arrow" size={16} /></button></div>{documentsError ? <div className="notice error">{documentsError} <button onClick={() => void loadDocuments()}>Tentar novamente</button></div> : loadingDocuments ? <div className="empty-inline">A carregar documentos…</div> : documents.length ? <div className="recent-list">{documents.slice(-3).reverse().map(doc => <DocumentRow key={doc.id} document={doc} />)}</div> : <div className="empty-inline">Ainda não há documentos. Adiciona o primeiro para começar.</div>}</div>
        </>}

        {view === 'documents' && <><div className="page-head"><div><div className="eyebrow">A TUA BIBLIOTECA</div><h1>Documentos</h1><p>Conteúdo guardado e pronto a explorar.</p></div><button className="primary-button" onClick={() => setShowForm(true)}><Icon name="plus" size={18} /> Novo documento</button></div><div className="list-toolbar"><span>{documents.length} {documents.length === 1 ? 'documento' : 'documentos'}</span><button className="icon-button" aria-label="Atualizar documentos" onClick={() => void loadDocuments()}><Icon name="refresh" size={18} /></button></div>{documentsError ? <div className="notice error">{documentsError} <button onClick={() => void loadDocuments()}>Tentar novamente</button></div> : loadingDocuments ? <div className="empty-state">A carregar documentos…</div> : documents.length ? <div className="document-list">{documents.map(doc => <DocumentRow key={doc.id} document={doc} />)}</div> : <div className="empty-state"><span className="empty-icon"><Icon name="file" size={27} /></span><h2>A tua biblioteca começa aqui</h2><p>Adiciona texto para guardar o teu primeiro documento.</p><button className="primary-button" onClick={() => setShowForm(true)}>Adicionar documento <Icon name="arrow" size={17} /></button></div>}</>}

        {view === 'chat' && <><div className="page-head"><div><div className="eyebrow">EXPLORA IDEIAS</div><h1>Conversar com IA</h1><p>Uma conversa para pensar, descobrir e criar.</p></div></div><div className="chat-layout"><div className="chat-note"><Icon name="spark" size={19} /><div><strong>Chat direto com o modelo</strong><p>As respostas ainda não consultam os documentos guardados. A pesquisa e as citações serão adicionadas numa próxima fase.</p></div></div><div className="chat-messages" aria-live="polite">{messages.length === 0 && <div className="chat-empty"><span><Icon name="spark" size={28} /></span><h2>Por onde começamos?</h2><p>Escreve uma pergunta para iniciar a conversa.</p></div>}{messages.map((message, index) => <div key={index} className={`message ${message.role}`}><span className="message-avatar">{message.role === 'assistant' ? '✳' : 'TU'}</span><div><small>{message.role === 'assistant' ? 'Knowledge Hub' : 'Tu'}</small><p>{message.text}</p></div></div>)}{asking && <div className="message assistant"><span className="message-avatar">✳</span><div><small>Knowledge Hub</small><p>A pensar…</p></div></div>}</div>{chatError && <div className="notice error" role="alert">{chatError}</div>}<form className="chat-form" onSubmit={submitQuestion}><input aria-label="A tua pergunta" placeholder="Escreve a tua pergunta…" value={question} onChange={event => setQuestion(event.target.value)} maxLength={8000} /><button type="submit" disabled={asking || !question.trim()} aria-label="Enviar pergunta"><Icon name="arrow" size={19} /></button></form><small className="chat-hint">As respostas podem conter erros. Confirma informações importantes.</small></div></>}
      </div>
    </main>

    {showForm && <div className="modal-backdrop" onMouseDown={event => { if (event.target === event.currentTarget && !saving) setShowForm(false) }}><div className="modal" role="dialog" aria-modal="true" aria-labelledby="modal-title"><div className="modal-head"><span className="feature-icon lavender"><Icon name="file" size={22} /></span><button className="icon-button" aria-label="Fechar" onClick={() => setShowForm(false)} disabled={saving}><Icon name="close" size={20} /></button></div><h2 id="modal-title">Novo documento</h2><p>Guarda conteúdo na tua biblioteca. O processamento pode demorar alguns segundos.</p><form onSubmit={submitDocument}><label htmlFor="doc-title">Título</label><input id="doc-title" autoFocus value={title} onChange={event => setTitle(event.target.value)} placeholder="Ex.: Notas sobre Go" required /><label htmlFor="doc-content">Conteúdo</label><textarea id="doc-content" value={content} onChange={event => setContent(event.target.value)} placeholder="Escreve ou cola aqui o conteúdo do documento…" rows={9} required />{formError && <div className="notice error" role="alert">{formError}</div>}<div className="modal-actions"><button type="button" className="secondary-button" onClick={() => setShowForm(false)} disabled={saving}>Cancelar</button><button type="submit" className="primary-button" disabled={saving || !title.trim() || !content.trim()}>{saving ? 'A guardar…' : 'Guardar documento'} <Icon name="arrow" size={17} /></button></div></form></div></div>}
  </div>
}

function DocumentRow({ document }: { document: Document }) {
  const [expanded, setExpanded] = useState(false)
  return <article className={`document-row ${expanded ? 'expanded' : ''}`}><button onClick={() => setExpanded(value => !value)} aria-expanded={expanded}><span className="row-icon"><Icon name="file" size={20} /></span><span className="row-copy"><strong>{document.title}</strong><small>{document.content.replace(/\s+/g, ' ').slice(0, 110)}{document.content.length > 110 ? '…' : ''}</small></span><span className="row-arrow"><Icon name="arrow" size={17} /></span></button>{expanded && <div className="document-content">{document.content}</div>}</article>
}

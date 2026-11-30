import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { ArrowRight } from 'lucide-react'
import { login, signup } from '../api'
import type { User } from '../types'

export default function Auth({ mode, onAuth }: { mode: 'login' | 'signup'; onAuth: (u: User) => void }) {
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const navigate = useNavigate()

  async function submit(e: React.FormEvent) {
    e.preventDefault(); setBusy(true); setError('')
    try {
      const u = mode === 'signup' ? await signup(name, email, password) : await login(email, password)
      onAuth(u); navigate('/')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Request failed')
    } finally { setBusy(false) }
  }

  return (
    <section className="auth-wrap">
      <div className="auth-card">
        <div className="eyebrow">WELCOME TO PULSE</div>
        <h2>{mode === 'signup' ? 'Create your account' : 'Good to see you'}</h2>
        <p className="muted">{mode === 'signup' ? 'Start asking better questions.' : 'Sign in to manage your polls.'}</p>
        <form onSubmit={submit} className="form">
          {mode === 'signup' && <label>Your name<input value={name} onChange={e => setName(e.target.value)} required minLength={2} maxLength={60} placeholder="Alex Morgan" /></label>}
          <label>Email address<input type="email" value={email} onChange={e => setEmail(e.target.value)} required placeholder="you@example.com" /></label>
          <label>Password<input type="password" value={password} onChange={e => setPassword(e.target.value)} required minLength={8} maxLength={72} placeholder="At least 8 characters" /></label>
          {error && <div className="error">{error}</div>}
          <button disabled={busy} className="button button-dark full">{busy ? 'Please wait…' : mode === 'signup' ? 'Create account' : 'Sign in'} <ArrowRight size={16} /></button>
        </form>
        <p className="auth-switch">{mode === 'signup' ? 'Already have an account?' : 'New to Pulse?'} <Link to={mode === 'signup' ? '/login' : '/signup'}>{mode === 'signup' ? 'Sign in' : 'Create an account'}</Link></p>
      </div>
    </section>
  )
}

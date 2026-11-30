import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { ArrowRight, Plus } from 'lucide-react'
import { createPoll } from '../api'

const DEADLINES: { label: string; ms: number | null }[] = [
  { label: 'No deadline', ms: null },
  { label: '5 minutes', ms: 5 * 60_000 },
  { label: '1 hour', ms: 60 * 60_000 },
  { label: '24 hours', ms: 24 * 60 * 60_000 },
  { label: '7 days', ms: 7 * 24 * 60 * 60_000 },
]

export default function CreatePoll() {
  const [question, setQuestion] = useState('')
  const [options, setOptions] = useState(['', ''])
  const [deadline, setDeadline] = useState('0')
  const [custom, setCustom] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const navigate = useNavigate()

  const update = (i: number, v: string) => setOptions(old => old.map((x, j) => (i === j ? v : x)))

  function expiresAt(): string | undefined {
    if (deadline === 'custom') return custom ? new Date(custom).toISOString() : undefined
    const ms = DEADLINES[Number(deadline)].ms
    return ms ? new Date(Date.now() + ms).toISOString() : undefined
  }

  async function submit(e: React.FormEvent) {
    e.preventDefault(); setBusy(true); setError('')
    try {
      const { poll } = await createPoll(question, options, expiresAt())
      navigate(`/p/${poll.id}`)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not create poll')
    } finally { setBusy(false) }
  }

  return (
    <section className="form-page">
      <Link to="/" className="back-link">← Back to dashboard</Link>
      <div className="eyebrow">NEW POLL</div>
      <h1>Ask the room.</h1>
      <p className="muted">Keep it clear, keep it interesting. You can share the link once it's ready.</p>
      <form className="create-card form" onSubmit={submit}>
        <label>Your question<input value={question} onChange={e => setQuestion(e.target.value)} maxLength={180} minLength={5} required placeholder="What should we focus on next?" /></label>
        <div className="options-heading"><b>Answer options</b><span className="muted small">{options.length}/8</span></div>
        {options.map((op, i) => (
          <div className="option-input" key={i}>
            <span>{String(i + 1).padStart(2, '0')}</span>
            <input value={op} onChange={e => update(i, e.target.value)} required maxLength={80} placeholder={`Option ${i + 1}`} />
            {options.length > 2 && <button type="button" className="remove" onClick={() => setOptions(old => old.filter((_, j) => j !== i))}>×</button>}
          </div>
        ))}
        {options.length < 8 && <button type="button" className="add-option" onClick={() => setOptions(old => [...old, ''])}><Plus size={15} /> Add another option</button>}
        <label>Voting closes
          <select value={deadline} onChange={e => setDeadline(e.target.value)}>
            {DEADLINES.map((d, i) => <option key={d.label} value={String(i)}>{d.label}</option>)}
            <option value="custom">Pick a date and time…</option>
          </select>
        </label>
        {deadline === 'custom' && <label>Closing time<input type="datetime-local" value={custom} onChange={e => setCustom(e.target.value)} required /></label>}
        {error && <div className="error">{error}</div>}
        <button disabled={busy} className="button button-dark full">{busy ? 'Creating…' : 'Create poll'} <ArrowRight size={16} /></button>
      </form>
    </section>
  )
}

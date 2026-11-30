import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Lock, Trash2, Unlock } from 'lucide-react'
import { closePoll, deletePoll, reopenPoll } from '../api'
import type { Poll } from '../types'

// Close / reopen / delete controls, shown only to the poll's creator. The server
// re-checks ownership on every call, so hiding this panel is purely a UX choice.
export default function OwnerPanel({ poll, onChanged }: { poll: Poll; onChanged: () => void }) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const navigate = useNavigate()

  async function run(action: () => Promise<unknown>, after?: () => void) {
    setBusy(true); setError('')
    try { await action(); after?.() } catch (e) { setError(e instanceof Error ? e.message : 'Something went wrong') } finally { setBusy(false) }
  }

  return (
    <div className="owner-panel">
      <div><b>Manage poll</b><p className="muted small">Only you can see these controls.</p></div>
      <div className="owner-actions">
        {poll.isClosed
          ? <button className="button button-light button-small" disabled={busy} onClick={() => run(() => reopenPoll(poll.id), onChanged)}><Unlock size={14} /> Reopen voting</button>
          : <button className="button button-light button-small" disabled={busy} onClick={() => run(() => closePoll(poll.id), onChanged)}><Lock size={14} /> Close voting</button>}
        <button
          className="button button-danger button-small"
          disabled={busy}
          onClick={() => { if (window.confirm('Delete this poll and all of its votes? This cannot be undone.')) run(() => deletePoll(poll.id), () => navigate('/')) }}
        ><Trash2 size={14} /> Delete</button>
      </div>
      {error && <div className="error">{error}</div>}
    </div>
  )
}

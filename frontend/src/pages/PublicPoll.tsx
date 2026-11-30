import { useEffect, useMemo, useRef, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { Activity, ArrowRight, Check, Clock, Eye, QrCode, WifiOff } from 'lucide-react'
import { currentUser, vote } from '../api'
import { useLivePoll } from '../hooks/useLivePoll'
import { formatRemaining, useCountdown } from '../hooks/useCountdown'
import ShareCard from '../components/ShareCard'
import OwnerPanel from '../components/OwnerPanel'

export default function PublicPoll() {
  const { id = '' } = useParams()
  const { data, setData, error: loadError, live, deleted, reload } = useLivePoll(id)
  const [selected, setSelected] = useState('')
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [showShare, setShowShare] = useState(false)
  const [votedFor, setVotedFor] = useState(() => localStorage.getItem(`pulse_voted_${id}`) || '')

  // Browser-generated voter id. It is a basic duplicate-vote control, not identity.
  const voterId = useMemo(() => {
    const key = `pulse_voter_${id}`
    let v = localStorage.getItem(key)
    if (!v) { v = crypto.randomUUID(); localStorage.setItem(key, v) }
    return v
  }, [id])

  const remaining = useCountdown(data?.poll.isClosed ? undefined : data?.poll.expiresAt)
  // When the deadline passes the server pushes a "closed" event; if it is slow, fall back to a refetch.
  const refetched = useRef(false)
  useEffect(() => {
    if (remaining === 0 && !refetched.current) {
      refetched.current = true
      const t = window.setTimeout(reload, 2000)
      return () => window.clearTimeout(t)
    }
    if (remaining !== null && remaining > 0) refetched.current = false
  }, [remaining, reload])

  async function castVote() {
    if (!selected) return
    setBusy(true); setMessage(''); setError('')
    try {
      const result = await vote(id, selected, voterId)
      setData(old => (old ? { ...old, results: result.results, total: result.total } : old))
      localStorage.setItem(`pulse_voted_${id}`, selected); setVotedFor(selected)
      setMessage('Your vote has been counted. Thanks for taking part!')
    } catch (e) {
      const msg = e instanceof Error ? e.message : 'Could not vote'
      if (msg.includes('already voted')) { localStorage.setItem(`pulse_voted_${id}`, selected); setVotedFor(selected) }
      setError(msg)
    } finally { setBusy(false) }
  }

  if (deleted) return <div className="empty"><h2>This poll was deleted</h2><p>The creator removed it.</p><Link to="/" className="button button-light">Go home</Link></div>
  if (loadError && !data) return <div className="empty"><h2>Poll unavailable</h2><p>{loadError}</p><Link to="/" className="button button-light">Go home</Link></div>
  if (!data) return <div className="loading">Loading poll…</div>

  const { poll } = data
  const counts = data.results || []
  const total = data.total || 0
  const isOwner = currentUser()?.id === poll.creatorId
  const locked = poll.isClosed || !!votedFor
  const url = window.location.href

  return (
    <section className="public-wrap">
      <div className="public-top">
        <Link to="/" className="brand"><span className="brand-mark"><Activity size={17} /></span> pulse</Link>
        <button className="button button-light button-small" onClick={() => setShowShare(s => !s)}><QrCode size={14} /> {showShare ? 'Hide share' : 'Share poll'}</button>
      </div>

      {(showShare || isOwner) && <ShareCard url={url} />}
      {isOwner && <OwnerPanel poll={poll} onChanged={reload} />}

      <div className="public-card">
        <div className="status-row">
          {poll.isClosed
            ? <span className="status-badge closed">Voting closed</span>
            : live
              ? <span className="live-pill"><span className="live-dot" /> LIVE</span>
              : <span className="status-badge offline"><WifiOff size={12} /> Reconnecting…</span>}
          <span className="viewer-pill" title="People watching right now"><Eye size={13} /> {data.viewers} watching</span>
          {remaining !== null && !poll.isClosed && <span className="viewer-pill"><Clock size={13} /> Closes in {remaining > 0 ? formatRemaining(remaining) : 'a moment'}</span>}
        </div>
        <h1>{poll.question}</h1>
        <p className="muted">{poll.isClosed ? 'This poll is no longer accepting votes. Final results are below.' : 'Choose the option that best represents your opinion.'}</p>

        {!poll.isClosed && (
          <>
            <div className="vote-options">
              {poll.options.map(op => {
                const mine = votedFor === op.id
                return (
                  <button key={op.id} disabled={locked} className={`vote-option ${(selected === op.id || mine) ? 'selected' : ''}`} onClick={() => setSelected(op.id)}>
                    <span className="radio">{(selected === op.id || mine) && <i />}</span>{op.text}{mine && <small className="your-vote">Your vote</small>}
                  </button>
                )
              })}
            </div>
            <button className="button button-dark full" disabled={!selected || busy || !!votedFor} onClick={castVote}>
              {votedFor ? 'You have voted' : busy ? 'Submitting…' : 'Submit vote'} <ArrowRight size={16} />
            </button>
          </>
        )}
        {message && <div className="success"><Check size={16} />{message}</div>}
        {error && <div className="error">{error}</div>}

        <div className="results-head">
          <div><h3>Live results</h3><p className="muted small">Updates automatically as votes arrive</p></div>
          <span className="vote-total">{total} {total === 1 ? 'vote' : 'votes'}</span>
        </div>
        <div className="result-list">
          {poll.options.map(op => {
            const n = counts.find(r => r.optionId === op.id)?.count || 0
            const pct = total ? Math.round((n / total) * 100) : 0
            return (
              <div className="result-item" key={op.id}>
                <div className="result-label"><span>{op.text}</span><b>{pct}%</b></div>
                <div className="bar"><i style={{ width: `${pct}%` }} /></div>
                <small className="muted">{n} {n === 1 ? 'vote' : 'votes'}</small>
              </div>
            )
          })}
        </div>
      </div>
      <p className="public-note"><Activity size={14} /> Powered by Pulse · Live results, no refresh required</p>
    </section>
  )
}

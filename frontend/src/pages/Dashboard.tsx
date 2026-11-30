import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { ArrowRight, Plus, Vote } from 'lucide-react'
import { myPolls } from '../api'
import type { Poll, User } from '../types'

export default function Dashboard({ user }: { user: User }) {
  const [polls, setPolls] = useState<Poll[]>([])
  const [error, setError] = useState('')
  useEffect(() => { myPolls().then(x => setPolls(x.polls)).catch(e => setError(e.message)) }, [])
  const open = polls.filter(p => !p.isClosed).length

  return (
    <section className="dashboard">
      <div className="page-heading">
        <div>
          <div className="eyebrow">YOUR WORKSPACE</div>
          <h1>Good to have you, {user.name.split(' ')[0]}.</h1>
          <p className="muted">A little curiosity can start a great conversation.</p>
        </div>
        <Link to="/create" className="button button-dark"><Plus size={17} /> Create a poll</Link>
      </div>
      <div className="stat-grid">
        <div className="stat-card"><span className="muted">Your polls</span><strong>{polls.length}</strong><small>Created by you</small></div>
        <div className="stat-card"><span className="muted">Open now</span><strong>{open}</strong><small>Accepting votes</small></div>
        <div className="stat-card"><span className="muted">Live engine</span><strong className="green-text">Active</strong><small>Redis + WebSockets</small></div>
      </div>
      <div className="section-title"><div><h2>Your polls</h2><p className="muted">Open a poll to share it, watch results, or manage it.</p></div></div>
      {error && <div className="error">{error}</div>}
      {polls.length === 0 ? (
        <div className="empty">
          <div className="empty-icon"><Vote /></div>
          <h3>Your first question starts here</h3>
          <p>Create a poll and share it with your audience.</p>
          <Link to="/create" className="button button-dark">Create your first poll <ArrowRight size={16} /></Link>
        </div>
      ) : (
        <div className="poll-list">
          {polls.map(p => (
            <Link className="poll-row" to={`/p/${p.id}`} key={p.id}>
              <div className="poll-symbol"><Vote size={18} /></div>
              <div className="poll-info">
                <b>{p.question}</b>
                <span>{p.options.length} options · Created {new Date(p.createdAt).toLocaleDateString()}</span>
              </div>
              <span className={`status-badge ${p.isClosed ? 'closed' : 'open'}`}>{p.isClosed ? 'Closed' : 'Open'}</span>
              <ArrowRight size={18} />
            </Link>
          ))}
        </div>
      )}
    </section>
  )
}

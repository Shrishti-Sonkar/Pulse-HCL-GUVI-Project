import { Link } from 'react-router-dom'
import { ArrowRight, Radio, Sparkles, Users, Vote } from 'lucide-react'

export default function Landing() {
  return (
    <section className="hero">
      <div className="eyebrow"><span className="live-dot" /> REAL-TIME POLLING, REIMAGINED</div>
      <h1>Make every voice<br /><em>count.</em></h1>
      <p className="hero-copy">Create a poll, share a link, and watch opinions come to life. No refresh. No waiting. Just the room, in sync.</p>
      <div className="hero-actions">
        <Link to="/signup" className="button button-dark">Get started <ArrowRight size={16} /></Link>
        <Link to="/login" className="button button-light">Sign in</Link>
      </div>
      <div className="preview-card">
        <div className="preview-top">
          <div><span className="eyebrow">LIVE POLL · SAMPLE</span><h3>What should we build next?</h3></div>
          <span className="live-pill"><span className="live-dot" /> LIVE</span>
        </div>
        {['Mobile experience', 'Team analytics', 'Community features'].map((x, i) => (
          <div className="preview-option" key={x}>
            <div className="preview-label"><span>{x}</span><b>{[54, 29, 17][i]}%</b></div>
            <div className="bar"><i style={{ width: `${[54, 29, 17][i]}%` }} /></div>
          </div>
        ))}
        <div className="preview-foot"><Users size={14} /> 124 people have voted <span>Updating live</span></div>
      </div>
      <div className="feature-row">
        <div><Radio /><b>Instant updates</b><span>Everyone stays in sync</span></div>
        <div><Vote /><b>Simple voting</b><span>One link is all it takes</span></div>
        <div><Sparkles /><b>Clear results</b><span>See the room's opinion</span></div>
      </div>
    </section>
  )
}

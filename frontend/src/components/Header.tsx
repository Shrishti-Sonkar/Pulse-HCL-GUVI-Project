import { Link, useNavigate } from 'react-router-dom'
import { Activity, ArrowRight, LogOut } from 'lucide-react'
import { logout } from '../api'
import type { User } from '../types'

export default function Header({ user, onSignOut }: { user: User | null; onSignOut: () => void }) {
  const navigate = useNavigate()
  function signOut() { logout(); onSignOut(); navigate('/') }
  return (
    <header className="topbar">
      <Link to="/" className="brand"><span className="brand-mark"><Activity size={17} /></span> pulse</Link>
      <nav>
        {user ? (
          <>
            <span className="muted small">Signed in as {user.name}</span>
            <button className="icon-button" onClick={signOut} title="Sign out"><LogOut size={17} /></button>
          </>
        ) : (
          <Link className="button button-dark button-small" to="/login">Sign in <ArrowRight size={15} /></Link>
        )}
      </nav>
    </header>
  )
}

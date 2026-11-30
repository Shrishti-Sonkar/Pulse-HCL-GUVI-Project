import { useEffect, useState } from 'react'
import { Route, Routes } from 'react-router-dom'
import { UNAUTHORIZED_EVENT, currentUser } from './api'
import type { User } from './types'
import Header from './components/Header'
import Landing from './pages/Landing'
import Auth from './pages/Auth'
import Dashboard from './pages/Dashboard'
import CreatePoll from './pages/CreatePoll'
import PublicPoll from './pages/PublicPoll'

export default function App() {
  const [user, setUser] = useState<User | null>(currentUser())

  // The API client fires this when the server rejects our session (e.g. it expired).
  useEffect(() => {
    const onUnauthorized = () => setUser(null)
    window.addEventListener(UNAUTHORIZED_EVENT, onUnauthorized)
    return () => window.removeEventListener(UNAUTHORIZED_EVENT, onUnauthorized)
  }, [])

  return (
    <div className="min-h-screen">
      <Header user={user} onSignOut={() => setUser(null)} />
      <main className="shell">
        <Routes>
          <Route path="/" element={user ? <Dashboard user={user} /> : <Landing />} />
          <Route path="/login" element={<Auth mode="login" onAuth={setUser} />} />
          <Route path="/signup" element={<Auth mode="signup" onAuth={setUser} />} />
          <Route path="/create" element={user ? <CreatePoll /> : <Auth mode="login" onAuth={setUser} />} />
          <Route path="/p/:id" element={<PublicPoll />} />
          <Route path="*" element={<Landing />} />
        </Routes>
      </main>
      <footer>Made for better questions. <span>Pulse · Live polling</span></footer>
    </div>
  )
}

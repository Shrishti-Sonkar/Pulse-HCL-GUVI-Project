import { useCallback, useEffect, useState } from 'react'
import { WS, getPoll } from '../api'
import type { PollEvent, PollResponse } from '../types'

// Keeps a poll in sync with the server: an initial fetch, then WebSocket events.
// If the socket drops it reconnects with backoff and re-fetches the poll, so a
// missed event can never leave the numbers stale.
export function useLivePoll(id: string) {
  const [data, setData] = useState<PollResponse | null>(null)
  const [error, setError] = useState('')
  const [live, setLive] = useState(false)
  const [deleted, setDeleted] = useState(false)

  const reload = useCallback(() => {
    getPoll(id).then(d => { setData(d); setError('') }).catch(e => setError(e instanceof Error ? e.message : 'Could not load poll'))
  }, [id])

  useEffect(() => {
    let socket: WebSocket | null = null
    let timer: number | undefined
    let attempt = 0
    let stopped = false

    const apply = (ev: PollEvent) => {
      if (ev.type === 'results') {
        setData(old => (old ? { ...old, results: ev.results, total: ev.total } : old))
      } else if (ev.type === 'viewers') {
        setData(old => (old ? { ...old, viewers: ev.viewers } : old))
      } else if (ev.type === 'status') {
        if (ev.deleted) { setDeleted(true); return }
        setData(old => {
          if (!old) return old
          const isClosed = !!ev.isClosed
          // Closing keeps any existing deadline; reopening replaces it (undefined = none).
          const expiresAt = isClosed ? ev.expiresAt ?? old.poll.expiresAt : ev.expiresAt
          return { ...old, poll: { ...old.poll, isClosed, expiresAt } }
        })
      }
    }

    const connect = () => {
      socket = new WebSocket(`${WS}/ws/polls/${id}`)
      socket.onopen = () => { attempt = 0; setLive(true); reload() }
      socket.onmessage = e => { try { apply(JSON.parse(e.data) as PollEvent) } catch { /* ignore malformed frames */ } }
      socket.onerror = () => socket?.close()
      socket.onclose = () => {
        setLive(false)
        if (stopped) return
        timer = window.setTimeout(connect, Math.min(1000 * 2 ** attempt, 15000))
        attempt += 1
      }
    }

    reload()
    connect()
    return () => { stopped = true; window.clearTimeout(timer); socket?.close() }
  }, [id, reload])

  return { data, setData, error, live, deleted, reload }
}

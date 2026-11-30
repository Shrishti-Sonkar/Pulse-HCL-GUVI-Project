import { useEffect, useState } from 'react'

// Seconds remaining until `iso`, ticking once per second. null when there is no deadline.
export function useCountdown(iso?: string): number | null {
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    if (!iso) return
    const t = window.setInterval(() => setNow(Date.now()), 1000)
    return () => window.clearInterval(t)
  }, [iso])
  if (!iso) return null
  return Math.max(0, Math.ceil((new Date(iso).getTime() - now) / 1000))
}

export function formatRemaining(s: number): string {
  const d = Math.floor(s / 86400), h = Math.floor((s % 86400) / 3600), m = Math.floor((s % 3600) / 60), sec = s % 60
  if (d > 0) return `${d}d ${h}h`
  if (h > 0) return `${h}h ${String(m).padStart(2, '0')}m`
  return `${m}:${String(sec).padStart(2, '0')}`
}

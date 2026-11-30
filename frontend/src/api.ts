import type { Poll, PollResponse, User } from './types'

const API = import.meta.env.VITE_API_URL || 'http://localhost:8080'
export const WS = import.meta.env.VITE_WS_URL || 'ws://localhost:8080'

export const UNAUTHORIZED_EVENT = 'pulse:unauthorized'

function token() { return localStorage.getItem('pulse_token') || '' }

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const hadToken = !!token()
  const response = await fetch(`${API}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(hadToken ? { Authorization: `Bearer ${token()}` } : {}),
      ...options.headers,
    },
  })
  const data = await response.json().catch(() => ({}))
  if (!response.ok) {
    // An expired or invalid session: drop it so the UI returns to the login screen.
    if (response.status === 401 && hadToken && !path.startsWith('/api/auth/')) {
      logout()
      window.dispatchEvent(new Event(UNAUTHORIZED_EVENT))
    }
    throw new Error(data.error || 'Something went wrong')
  }
  return data as T
}

function saveSession(data: { token: string; user: User }) {
  localStorage.setItem('pulse_token', data.token)
  localStorage.setItem('pulse_user', JSON.stringify(data.user))
  return data.user
}

export async function signup(name: string, email: string, password: string) {
  return saveSession(await request('/api/auth/signup', { method: 'POST', body: JSON.stringify({ name, email, password }) }))
}
export async function login(email: string, password: string) {
  return saveSession(await request('/api/auth/login', { method: 'POST', body: JSON.stringify({ email, password }) }))
}
export function logout() { localStorage.removeItem('pulse_token'); localStorage.removeItem('pulse_user') }
export function currentUser(): User | null {
  try { return JSON.parse(localStorage.getItem('pulse_user') || 'null') } catch { return null }
}

export const createPoll = (question: string, options: string[], expiresAt?: string) =>
  request<{ poll: Poll }>('/api/polls', { method: 'POST', body: JSON.stringify({ question, options, expiresAt }) })
export const myPolls = () => request<{ polls: Poll[] }>('/api/polls')
export const getPoll = (id: string) => request<PollResponse>(`/api/polls/${id}`)
export const closePoll = (id: string) => request<{ poll: Poll }>(`/api/polls/${id}/close`, { method: 'POST' })
export const reopenPoll = (id: string) => request<{ poll: Poll }>(`/api/polls/${id}/reopen`, { method: 'POST', body: JSON.stringify({}) })
export const deletePoll = (id: string) => request<unknown>(`/api/polls/${id}`, { method: 'DELETE' })
export const vote = (id: string, optionId: string, voterId: string) =>
  request<{ results: PollResponse['results']; total: number }>(`/api/polls/${id}/vote`, {
    method: 'POST',
    body: JSON.stringify({ optionId, voterId }),
  })

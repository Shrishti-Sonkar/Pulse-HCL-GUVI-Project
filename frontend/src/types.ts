export type Option = { id: string; text: string }
export type Poll = {
  id: string
  question: string
  options: Option[]
  creatorId: string
  createdAt: string
  closed: boolean
  isClosed: boolean
  expiresAt?: string
}
export type Result = { optionId: string; count: number }
export type PollResponse = { poll: Poll; results: Result[]; total: number; viewers: number }
export type User = { id: string; name: string; email: string }

// Events pushed by the server over the WebSocket (published through Redis Pub/Sub).
export type PollEvent =
  | { type: 'results'; pollId: string; results: Result[]; total: number }
  | { type: 'viewers'; pollId: string; viewers: number }
  | { type: 'status'; pollId: string; isClosed?: boolean; deleted?: boolean; expiresAt?: string }

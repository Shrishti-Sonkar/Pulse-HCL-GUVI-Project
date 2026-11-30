# Pulse: real-time polling

Create a poll, share a link, and watch votes arrive live. No refresh needed.
Built for the HCL GUVI developer task.

**Stack:** React (Vite, TypeScript) · Go (Gin) · MongoDB · Redis · WebSockets

```
/frontend   React app (pages / components / hooks)
/backend    Go API (cmd/api, internal/{config,handlers,middleware,models,ratelimit,realtime})
docker-compose.yml   local MongoDB + Redis
```

## Features

Core: signup/login (bcrypt + JWT), authenticated poll creation, public voting, live results.

Extras, and why each exists:

| Extra | Why |
|---|---|
| Close / reopen / delete + scheduled deadline | The brief says users must be able to *manage* polls. Closing, expiry and deletion are pushed to every open page instantly. |
| Live "watching" count | Shows Redis presence tracking and makes a demo feel alive. |
| QR code + copy link | Makes the "share link" step work in a room. |
| Redis rate limiting | Throttles brute-force logins and scripted vote spam. |

## How Redis and MongoDB are used

**MongoDB is the source of truth:** users, polls, and every vote. A unique index on `(pollId, voterId)` enforces one vote per voter even under concurrent requests.

**Redis drives everything live:**

- **Counters** `poll:{id}:option:{optionId}`: fast reads for results. If a counter is missing (e.g. Redis restarted) it is rebuilt from MongoDB with `SETNX` before use, so it can never restart from zero.
- **Pub/Sub** `poll:{id}:updates`: every vote, status change and viewer change is published as an event; each WebSocket connection subscribes and forwards events to its browser.
- **Presence** (sorted set, score = last heartbeat): the viewer count. Connections that stop heartbeating are pruned.
- **Expiry schedule** (sorted set `polls:expiry`, score = deadline): a worker publishes "closed" the second a deadline passes. It is rebuilt from MongoDB on startup, and `ZREM` makes it safe with multiple API instances.
- **Rate limiting:** an atomic Lua script (INCR + PEXPIRE) per key.

## Run locally

Prerequisites: Node.js LTS, Go 1.23+, Docker Desktop.

```bash
# 1. MongoDB + Redis
docker compose up -d

# 2. Backend
cd backend
cp .env.example .env          # Windows PowerShell: Copy-Item .env.example .env
# put a random 32+ char value in JWT_SECRET, e.g.:
#   node -e "console.log(require('crypto').randomBytes(32).toString('hex'))"
go mod tidy
go test ./...
go run ./cmd/api              # http://localhost:8080/health

# 3. Frontend (new terminal)
cd frontend
cp .env.example .env
npm install
npm run dev                   # http://localhost:5173
```

## Configuration (backend/.env)

| Variable | Purpose |
|---|---|
| `JWT_SECRET` | **Required**, 32+ chars. The server refuses to start without it. |
| `MONGO_URI`, `MONGO_DATABASE` | MongoDB connection (Atlas SRV strings work) |
| `REDIS_ADDR` / `REDIS_PASSWORD` or `REDIS_URL` | Redis connection; `REDIS_URL` (e.g. `rediss://...`) wins if set |
| `FRONTEND_ORIGIN` | Allowed browser origin(s), comma-separated. Used for CORS **and** the WebSocket origin check |
| `TRUSTED_PROXIES` | Proxy IPs/CIDRs allowed to set `X-Forwarded-For`. Needed behind a host's proxy so rate limits see real client IPs |
| `RATE_VOTE_PER_MIN` | Vote attempts per IP per minute (default 60) |

Frontend: `VITE_API_URL` (e.g. `https://api.example.com`) and `VITE_WS_URL` (`wss://api.example.com`).

## API

| Method | Endpoint | Auth | Purpose |
|---|---|:-:|---|
| GET | `/health` | no | Pings MongoDB and Redis |
| POST | `/api/auth/signup`, `/api/auth/login` | no | Auth (rate limited) |
| POST | `/api/polls` | yes | Create poll (optional `expiresAt`) |
| GET | `/api/polls` | yes | List your polls |
| GET | `/api/polls/:id` | no | Poll + results + viewer count |
| POST | `/api/polls/:id/vote` | no | Vote (rate limited) |
| POST | `/api/polls/:id/close` · `/reopen` | owner | Close / reopen voting |
| DELETE | `/api/polls/:id` | owner | Delete poll and its votes |
| GET | `/ws/polls/:id` | no | Live events: `results`, `viewers`, `status` |

## Key decisions and trade-offs

- **Vote = Mongo insert, then Redis INCR.** If Redis fails after the insert, the vote is still safe and results fall back to MongoDB counts. A transactional outbox would be the next step for strict consistency.
- **One vote per browser, not per person.** The voter id is generated in the browser so voting needs no account. Someone can clear storage or script requests to vote again. Rate limiting slows scripts but does not prove identity. Stronger control would require login to vote.
- **Per-IP limits and shared networks.** A whole room on one Wi-Fi shares one IP, so limits are generous (`RATE_VOTE_PER_MIN`). Raise it for big live demos.
- **Rate limiter fails open** if Redis is down, favouring availability over strictness.
- **Reconnect + resync.** The WebSocket reconnects with backoff and refetches the poll each time, so a missed event never leaves stale numbers.
- **Ownership checks return 404**, not 403, so poll ids cannot be probed.
- **Known limit:** each WebSocket opens its own Redis subscription. Fine for this scale; a per-poll hub would scale better.
- **Auth token lives in localStorage** (simple, but readable by XSS). httpOnly cookies would be the hardened option.

## Tests

`cd backend && go test ./...` covers poll open/closed logic, deadline validation and input patterns. The end-to-end flow is checked manually with `docs/IMPLEMENTATION-CHECKLIST.md`.

## Deploy (suggested)

- **Database:** MongoDB Atlas (free tier) → `MONGO_URI`
- **Redis:** a managed Redis with standard TCP Pub/Sub (Redis Cloud, Upstash) → `REDIS_URL`
- **Backend:** any Docker host with WebSocket support (Render, Railway, Fly.io). Root directory `backend`, uses the included `Dockerfile`, health check `/health`. Set `JWT_SECRET`, `MONGO_URI`, `REDIS_URL`, `FRONTEND_ORIGIN` (the exact deployed frontend URL), and `TRUSTED_PROXIES`.
- **Frontend:** Vercel or Netlify, root directory `frontend`, set `VITE_API_URL` and `VITE_WS_URL` (use `wss://`). SPA rewrites are included (`vercel.json`, `public/_redirects`).

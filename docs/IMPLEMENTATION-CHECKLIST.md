# Verification checklist

## Before running
- [ ] Node.js LTS, Go 1.23+, Git and Docker Desktop installed
- [ ] Docker Desktop is running
- [ ] `backend/.env` created from `.env.example` with a real `JWT_SECRET` (32+ chars)
- [ ] `frontend/.env` created from `.env.example`

## Core flow
- [ ] Sign up, then sign out and sign in again
- [ ] Create a poll with 2+ options
- [ ] Open the poll link in an incognito window and vote
- [ ] The first window's results change **without a refresh**
- [ ] Voting again from the same browser is rejected

## Extras
- [ ] **Deadline:** create a poll closing in 5 minutes; the countdown shows and voting locks on all open pages when it hits zero
- [ ] **Close / reopen:** closing locks voting instantly in every open window; reopening unlocks it
- [ ] **Delete:** other open windows show "This poll was deleted"
- [ ] **Viewers:** open the poll in 3 tabs, the "watching" count shows 3; close one, it drops to 2
- [ ] **Share:** QR code scans on a phone; "Copy link" works
- [ ] **Rate limits:** 11 wrong logins for one email in 15 minutes returns "too many requests"
- [ ] **Ownership:** a second account cannot close or delete someone else's poll (404)
- [ ] **Reconnect:** stop and restart the API; the page shows "Reconnecting…", then recovers and shows correct counts

## Redis / Mongo
- [ ] `docker exec -it pulse-redis redis-cli KEYS "*"` shows `poll:*` counters and `polls:expiry`
- [ ] `docker exec -it pulse-mongodb mongosh pulse --eval "db.votes.countDocuments()"` matches the totals on screen

## Before submission
- [ ] `cd backend && go test ./...` passes
- [ ] API and frontend deployed; WebSocket works over `wss://`
- [ ] `FRONTEND_ORIGIN` on the API equals the deployed frontend URL exactly
- [ ] Public GitHub repo, no `.env` committed
- [ ] 3–5 minute video recorded

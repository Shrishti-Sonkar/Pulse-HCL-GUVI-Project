package handlers

import (
	"context"
	"log"
	"net/http"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"pulse/backend/internal/models"
	"pulse/backend/internal/ratelimit"
	"pulse/backend/internal/realtime"
)

var (
	emailRe   = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	voterIDRe = regexp.MustCompile(`^[A-Za-z0-9-]{16,100}$`)
)

type Handler struct {
	db        *mongo.Database
	rdb       *redis.Client
	rt        *realtime.Service
	limiter   *ratelimit.Limiter
	jwtSecret []byte
	origins   map[string]bool
	upgrader  websocket.Upgrader
}

func New(db *mongo.Database, rdb *redis.Client, rt *realtime.Service, limiter *ratelimit.Limiter, secret []byte, origins []string) *Handler {
	h := &Handler{db: db, rdb: rdb, rt: rt, limiter: limiter, jwtSecret: secret, origins: map[string]bool{}}
	for _, o := range origins {
		h.origins[o] = true
	}
	h.upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin:     h.checkOrigin,
	}
	h.ensureIndexes()
	return h
}

// checkOrigin only allows browser WebSocket connections from the configured
// frontend origin(s). Non-browser clients send no Origin header and are allowed.
func (h *Handler) checkOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	return origin == "" || h.origins[origin]
}

func (h *Handler) ensureIndexes() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	specs := []struct {
		coll  string
		index mongo.IndexModel
	}{
		{"users", mongo.IndexModel{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)}},
		{"votes", mongo.IndexModel{Keys: bson.D{{Key: "pollId", Value: 1}, {Key: "voterId", Value: 1}}, Options: options.Index().SetUnique(true)}},
		{"polls", mongo.IndexModel{Keys: bson.D{{Key: "creatorId", Value: 1}, {Key: "createdAt", Value: -1}}}},
	}
	for _, m := range specs {
		if _, err := h.db.Collection(m.coll).Indexes().CreateOne(ctx, m.index); err != nil {
			log.Printf("index on %s: %v", m.coll, err)
		}
	}
}

func parsePollID(c *gin.Context) (primitive.ObjectID, bool) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid poll id"})
		return primitive.NilObjectID, false
	}
	return id, true
}

func (h *Handler) findPoll(ctx context.Context, filter bson.M) (models.Poll, error) {
	var poll models.Poll
	err := h.db.Collection("polls").FindOne(ctx, filter).Decode(&poll)
	poll.Refresh(time.Now())
	return poll, err
}

// loadOwnedPoll returns the poll only if the signed-in user created it.
// A missing poll and someone else's poll both give 404 so ids cannot be probed.
func (h *Handler) loadOwnedPoll(c *gin.Context) (models.Poll, bool) {
	id, ok := parsePollID(c)
	if !ok {
		return models.Poll{}, false
	}
	uid := c.MustGet("userID").(primitive.ObjectID)
	poll, err := h.findPoll(c.Request.Context(), bson.M{"_id": id, "creatorId": uid})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
		return models.Poll{}, false
	}
	return poll, true
}

// ensureCounters initialises any missing Redis counter from MongoDB (the source
// of truth) using SETNX, so a Redis restart can never make a counter restart at 0.
func (h *Handler) ensureCounters(ctx context.Context, poll models.Poll) {
	for _, op := range poll.Options {
		key := realtime.CounterKey(poll.ID.Hex(), op.ID)
		if exists, err := h.rdb.Exists(ctx, key).Result(); err == nil && exists == 0 {
			n, _ := h.db.Collection("votes").CountDocuments(ctx, bson.M{"pollId": poll.ID, "optionId": op.ID})
			_ = h.rdb.SetNX(ctx, key, n, 0).Err()
		}
	}
}

// results reads live counters from Redis, falling back to MongoDB per option.
func (h *Handler) results(ctx context.Context, poll models.Poll) ([]models.Result, int64) {
	out := make([]models.Result, 0, len(poll.Options))
	var total int64
	for _, op := range poll.Options {
		key := realtime.CounterKey(poll.ID.Hex(), op.ID)
		n, err := h.rdb.Get(ctx, key).Int64()
		if err != nil {
			n, _ = h.db.Collection("votes").CountDocuments(ctx, bson.M{"pollId": poll.ID, "optionId": op.ID})
			_ = h.rdb.SetNX(ctx, key, n, 0).Err()
		}
		out = append(out, models.Result{OptionID: op.ID, Count: n})
		total += n
	}
	return out, total
}

package handlers

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"

	"pulse/backend/internal/models"
	"pulse/backend/internal/realtime"
)

const (
	minExpiryLead = 10 * time.Second
	maxExpiryLead = 90 * 24 * time.Hour
)

// validExpiry checks a client-supplied deadline on the server; the client is never trusted.
func validExpiry(t time.Time) bool {
	now := time.Now()
	return t.After(now.Add(minExpiryLead)) && t.Before(now.Add(maxExpiryLead))
}

func (h *Handler) CreatePoll(c *gin.Context) {
	uid := c.MustGet("userID").(primitive.ObjectID)
	var req struct {
		Question  string     `json:"question"`
		Options   []string   `json:"options"`
		ExpiresAt *time.Time `json:"expiresAt"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	req.Question = strings.TrimSpace(req.Question)
	if q := utf8.RuneCountInString(req.Question); q < 5 || q > 180 || len(req.Options) < 2 || len(req.Options) > 8 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "question must be 5-180 chars and poll must have 2-8 options"})
		return
	}
	if req.ExpiresAt != nil && !validExpiry(*req.ExpiresAt) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "closing time must be between 10 seconds and 90 days from now"})
		return
	}
	opts := make([]models.PollOption, 0, len(req.Options))
	seen := map[string]bool{}
	for _, raw := range req.Options {
		text := strings.TrimSpace(raw)
		if n := utf8.RuneCountInString(text); n < 1 || n > 80 || seen[strings.ToLower(text)] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "options must be unique and 1-80 characters"})
			return
		}
		seen[strings.ToLower(text)] = true
		opts = append(opts, models.PollOption{ID: primitive.NewObjectID().Hex(), Text: text})
	}
	poll := models.Poll{Question: req.Question, Options: opts, CreatorID: uid, CreatedAt: time.Now(), ExpiresAt: req.ExpiresAt}
	ctx := c.Request.Context()
	res, err := h.db.Collection("polls").InsertOne(ctx, poll)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create poll"})
		return
	}
	poll.ID = res.InsertedID.(primitive.ObjectID)
	h.ensureCounters(ctx, poll)
	if poll.ExpiresAt != nil {
		h.rt.ScheduleExpiry(ctx, poll.ID.Hex(), *poll.ExpiresAt)
	}
	poll.Refresh(time.Now())
	c.JSON(http.StatusCreated, gin.H{"poll": poll})
}

func (h *Handler) ListPolls(c *gin.Context) {
	uid := c.MustGet("userID").(primitive.ObjectID)
	ctx := c.Request.Context()
	cur, err := h.db.Collection("polls").Find(ctx, bson.M{"creatorId": uid},
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetLimit(200))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load polls"})
		return
	}
	defer cur.Close(ctx)
	polls := []models.Poll{}
	if cur.All(ctx, &polls) != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not decode polls"})
		return
	}
	now := time.Now()
	for i := range polls {
		polls[i].Refresh(now)
	}
	c.JSON(http.StatusOK, gin.H{"polls": polls})
}

func (h *Handler) GetPoll(c *gin.Context) {
	id, ok := parsePollID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	poll, err := h.findPoll(ctx, bson.M{"_id": id})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
		return
	}
	results, total := h.results(ctx, poll)
	c.JSON(http.StatusOK, models.PollResponse{Poll: poll, Results: results, Total: total, Viewers: h.rt.CountViewers(ctx, id.Hex())})
}

func (h *Handler) ClosePoll(c *gin.Context) {
	poll, ok := h.loadOwnedPoll(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	if _, err := h.db.Collection("polls").UpdateByID(ctx, poll.ID, bson.M{"$set": bson.M{"closed": true}}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not close poll"})
		return
	}
	h.rt.CancelExpiry(ctx, poll.ID.Hex())
	poll.Closed = true
	poll.Refresh(time.Now())
	h.publishStatus(ctx, poll)
	c.JSON(http.StatusOK, gin.H{"poll": poll})
}

// ReopenPoll reopens a closed or expired poll. An optional new "expiresAt" can be
// supplied; otherwise an already-passed deadline is cleared so the poll really reopens.
func (h *Handler) ReopenPoll(c *gin.Context) {
	poll, ok := h.loadOwnedPoll(c)
	if !ok {
		return
	}
	var req struct {
		ExpiresAt *time.Time `json:"expiresAt"`
	}
	_ = c.ShouldBindJSON(&req) // body is optional
	update := bson.M{"$set": bson.M{"closed": false}}
	switch {
	case req.ExpiresAt != nil:
		if !validExpiry(*req.ExpiresAt) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "closing time must be between 10 seconds and 90 days from now"})
			return
		}
		update = bson.M{"$set": bson.M{"closed": false, "expiresAt": *req.ExpiresAt}}
		poll.ExpiresAt = req.ExpiresAt
	case poll.ExpiresAt != nil && !poll.ExpiresAt.After(time.Now()):
		update = bson.M{"$set": bson.M{"closed": false}, "$unset": bson.M{"expiresAt": ""}}
		poll.ExpiresAt = nil
	}
	ctx := c.Request.Context()
	if _, err := h.db.Collection("polls").UpdateByID(ctx, poll.ID, update); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not reopen poll"})
		return
	}
	if poll.ExpiresAt != nil {
		h.rt.ScheduleExpiry(ctx, poll.ID.Hex(), *poll.ExpiresAt)
	} else {
		h.rt.CancelExpiry(ctx, poll.ID.Hex())
	}
	poll.Closed = false
	poll.Refresh(time.Now())
	h.publishStatus(ctx, poll)
	c.JSON(http.StatusOK, gin.H{"poll": poll})
}

func (h *Handler) DeletePoll(c *gin.Context) {
	poll, ok := h.loadOwnedPoll(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	res, err := h.db.Collection("polls").DeleteOne(ctx, bson.M{"_id": poll.ID, "creatorId": poll.CreatorID})
	if err != nil || res.DeletedCount == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete poll"})
		return
	}
	if _, err := h.db.Collection("votes").DeleteMany(ctx, bson.M{"pollId": poll.ID}); err != nil {
		log.Printf("delete votes for %s: %v", poll.ID.Hex(), err)
	}
	pollID := poll.ID.Hex()
	keys := make([]string, 0, len(poll.Options))
	for _, op := range poll.Options {
		keys = append(keys, realtime.CounterKey(pollID, op.ID))
	}
	_ = h.rdb.Del(ctx, keys...).Err()
	h.rt.CancelExpiry(ctx, pollID)
	closed := true
	h.rt.Publish(ctx, models.Event{Type: "status", PollID: pollID, IsClosed: &closed, Deleted: true})
	h.rt.ClearViewers(ctx, pollID)
	c.Status(http.StatusNoContent)
}

func (h *Handler) publishStatus(ctx context.Context, poll models.Poll) {
	closed := poll.IsClosed
	h.rt.Publish(ctx, models.Event{Type: "status", PollID: poll.ID.Hex(), IsClosed: &closed, ExpiresAt: poll.ExpiresAt})
}

// RestoreSchedules rebuilds the Redis expiry schedule from MongoDB on startup,
// so a Redis restart can never cause a deadline to be missed.
func (h *Handler) RestoreSchedules(ctx context.Context) {
	cur, err := h.db.Collection("polls").Find(ctx, bson.M{"closed": false, "expiresAt": bson.M{"$gt": time.Now()}})
	if err != nil {
		log.Printf("restore schedules: %v", err)
		return
	}
	defer cur.Close(ctx)
	count := 0
	for cur.Next(ctx) {
		var p models.Poll
		if cur.Decode(&p) == nil && p.ExpiresAt != nil {
			h.rt.ScheduleExpiry(ctx, p.ID.Hex(), *p.ExpiresAt)
			count++
		}
	}
	log.Printf("restored %d poll expiry schedule(s)", count)
}

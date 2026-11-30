package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"pulse/backend/internal/models"
	"pulse/backend/internal/realtime"
)

// Vote records a vote. MongoDB is the source of truth (its unique index on
// pollId+voterId enforces one vote); Redis holds the live counters and fans out events.
func (h *Handler) Vote(c *gin.Context) {
	id, ok := parsePollID(c)
	if !ok {
		return
	}
	var req struct {
		OptionID string `json:"optionId"`
		VoterID  string `json:"voterId"`
	}
	if c.ShouldBindJSON(&req) != nil || !voterIDRe.MatchString(req.VoterID) || req.OptionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "valid voterId and optionId are required"})
		return
	}
	ctx := c.Request.Context()
	poll, err := h.findPoll(ctx, bson.M{"_id": id})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
		return
	}
	if poll.IsClosed {
		c.JSON(http.StatusGone, gin.H{"error": "this poll is closed"})
		return
	}
	valid := false
	for _, op := range poll.Options {
		if op.ID == req.OptionID {
			valid = true
			break
		}
	}
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid poll option"})
		return
	}

	h.ensureCounters(ctx, poll)
	vote := models.Vote{PollID: id, OptionID: req.OptionID, VoterID: req.VoterID, CreatedAt: time.Now()}
	if _, err := h.db.Collection("votes").InsertOne(ctx, vote); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			c.JSON(http.StatusConflict, gin.H{"error": "you have already voted"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not record vote"})
		return
	}
	// The vote is durable. If Redis is down, results() falls back to MongoDB counts.
	if err := h.rdb.Incr(ctx, realtime.CounterKey(id.Hex(), req.OptionID)).Err(); err != nil {
		log.Printf("redis incr failed (vote is saved in MongoDB): %v", err)
	}
	results, total := h.results(ctx, poll)
	h.rt.Publish(ctx, models.Event{Type: "results", PollID: id.Hex(), Results: results, Total: &total})
	c.JSON(http.StatusCreated, gin.H{"message": "vote recorded", "results": results, "total": total})
}

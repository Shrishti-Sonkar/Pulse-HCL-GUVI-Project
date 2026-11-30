// Package realtime wraps the Redis features that drive live behaviour:
// Pub/Sub event fan-out, viewer presence, and scheduled poll expiry.
package realtime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"pulse/backend/internal/models"
)

const (
	expiryZSet     = "polls:expiry"
	viewerStaleAge = 45 * time.Second
	// HeartbeatEvery must be well below viewerStaleAge.
	HeartbeatEvery = 15 * time.Second
)

type Service struct{ rdb *redis.Client }

func New(rdb *redis.Client) *Service { return &Service{rdb: rdb} }

func ChannelKey(pollID string) string           { return "poll:" + pollID + ":updates" }
func CounterKey(pollID, optionID string) string { return "poll:" + pollID + ":option:" + optionID }
func viewersKey(pollID string) string           { return "poll:" + pollID + ":viewers" }

func NewConnID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Publish sends an event to everyone subscribed to the poll's channel.
func (s *Service) Publish(ctx context.Context, ev models.Event) {
	payload, err := json.Marshal(ev)
	if err != nil {
		return
	}
	if err := s.rdb.Publish(ctx, ChannelKey(ev.PollID), payload).Err(); err != nil {
		log.Printf("realtime: publish failed: %v", err)
	}
}

// --- viewer presence (sorted set: member = connection, score = last heartbeat) ---

// Touch registers or refreshes a connection as a live viewer.
func (s *Service) Touch(ctx context.Context, pollID, connID string) {
	key := viewersKey(pollID)
	pipe := s.rdb.Pipeline()
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(time.Now().Unix()), Member: connID})
	pipe.Expire(ctx, key, 5*time.Minute)
	if _, err := pipe.Exec(ctx); err != nil {
		log.Printf("realtime: viewer touch failed: %v", err)
	}
}

func (s *Service) Leave(ctx context.Context, pollID, connID string) {
	_ = s.rdb.ZRem(ctx, viewersKey(pollID), connID).Err()
}

// CountViewers drops connections that stopped heartbeating (crashed servers,
// dead sockets) and returns how many are still live.
func (s *Service) CountViewers(ctx context.Context, pollID string) int64 {
	key := viewersKey(pollID)
	cutoff := time.Now().Add(-viewerStaleAge).Unix()
	_ = s.rdb.ZRemRangeByScore(ctx, key, "-inf", "("+strconv.FormatInt(cutoff, 10)).Err()
	n, err := s.rdb.ZCard(ctx, key).Result()
	if err != nil {
		return 0
	}
	return n
}

func (s *Service) PublishViewers(ctx context.Context, pollID string) {
	n := s.CountViewers(ctx, pollID)
	s.Publish(ctx, models.Event{Type: "viewers", PollID: pollID, Viewers: &n})
}

func (s *Service) ClearViewers(ctx context.Context, pollID string) {
	_ = s.rdb.Del(ctx, viewersKey(pollID)).Err()
}

// --- scheduled expiry (sorted set: member = poll id, score = expiry unix time) ---

func (s *Service) ScheduleExpiry(ctx context.Context, pollID string, at time.Time) {
	if err := s.rdb.ZAdd(ctx, expiryZSet, redis.Z{Score: float64(at.Unix()), Member: pollID}).Err(); err != nil {
		log.Printf("realtime: schedule expiry failed: %v", err)
	}
}

func (s *Service) CancelExpiry(ctx context.Context, pollID string) {
	_ = s.rdb.ZRem(ctx, expiryZSet, pollID).Err()
}

// RunExpiryWorker publishes a "closed" status event the moment a poll's
// deadline passes, so open pages lock voting without any client polling.
// ZREM returns 1 for exactly one caller, so running several API instances is safe.
func (s *Service) RunExpiryWorker(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			due, err := s.rdb.ZRangeByScore(ctx, expiryZSet, &redis.ZRangeBy{
				Min: "-inf", Max: strconv.FormatInt(time.Now().Unix(), 10), Count: 100,
			}).Result()
			if err != nil {
				continue
			}
			for _, pollID := range due {
				if removed, err := s.rdb.ZRem(ctx, expiryZSet, pollID).Result(); err == nil && removed == 1 {
					closed := true
					s.Publish(ctx, models.Event{Type: "status", PollID: pollID, IsClosed: &closed})
				}
			}
		}
	}
}

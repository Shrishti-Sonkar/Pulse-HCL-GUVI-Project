package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson"

	"pulse/backend/internal/realtime"
)

const (
	pingEvery  = 25 * time.Second
	pongWait   = 60 * time.Second
	writeWait  = 10 * time.Second
	maxMsgSize = 512
)

// PollWebSocket streams a poll's Redis Pub/Sub events (results, status, viewers)
// to one browser, and registers that browser as a live viewer while connected.
func (h *Handler) PollWebSocket(c *gin.Context) {
	id, ok := parsePollID(c)
	if !ok {
		return
	}
	pollID := id.Hex()
	// Only subscribe for polls that exist.
	if n, err := h.db.Collection("polls").CountDocuments(c.Request.Context(), bson.M{"_id": id}); err != nil || n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
		return
	}
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Subscribe first and wait for the confirmation so this client also
	// receives the "viewers" event that its own arrival triggers.
	pubsub := h.rdb.Subscribe(ctx, realtime.ChannelKey(pollID))
	defer pubsub.Close()
	if _, err := pubsub.Receive(ctx); err != nil {
		return
	}
	events := pubsub.Channel()

	connID := realtime.NewConnID()
	h.rt.Touch(ctx, pollID, connID)
	h.rt.PublishViewers(ctx, pollID)
	defer func() {
		// The request is over, so use a fresh context for cleanup.
		cleanup, done := context.WithTimeout(context.Background(), 3*time.Second)
		defer done()
		h.rt.Leave(cleanup, pollID, connID)
		h.rt.PublishViewers(cleanup, pollID)
	}()

	conn.SetReadLimit(maxMsgSize)
	_ = conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error { return conn.SetReadDeadline(time.Now().Add(pongWait)) })

	// Reader goroutine: only exists to process pongs and detect a closed connection.
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	ping := time.NewTicker(pingEvery)
	heartbeat := time.NewTicker(realtime.HeartbeatEvery)
	defer ping.Stop()
	defer heartbeat.Stop()

	// This loop is the only writer, as gorilla/websocket requires.
	for {
		select {
		case msg, ok := <-events:
			if !ok {
				return
			}
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if conn.WriteMessage(websocket.TextMessage, []byte(msg.Payload)) != nil {
				return
			}
		case <-ping.C:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if conn.WriteMessage(websocket.PingMessage, nil) != nil {
				return
			}
		case <-heartbeat.C:
			h.rt.Touch(ctx, pollID, connID)
		case <-closed:
			return
		}
	}
}

package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name         string             `bson:"name" json:"name"`
	Email        string             `bson:"email" json:"email"`
	PasswordHash string             `bson:"passwordHash" json:"-"`
	CreatedAt    time.Time          `bson:"createdAt" json:"createdAt"`
}

type PollOption struct {
	ID   string `bson:"id" json:"id"`
	Text string `bson:"text" json:"text"`
}

type Poll struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Question  string             `bson:"question" json:"question"`
	Options   []PollOption       `bson:"options" json:"options"`
	CreatorID primitive.ObjectID `bson:"creatorId" json:"creatorId"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
	Closed    bool               `bson:"closed" json:"closed"`
	ExpiresAt *time.Time         `bson:"expiresAt,omitempty" json:"expiresAt,omitempty"`
	// IsClosed is computed (manual close OR expiry passed); never stored.
	IsClosed bool `bson:"-" json:"isClosed"`
}

// Refresh recomputes derived fields. Call before returning a poll to a client.
func (p *Poll) Refresh(now time.Time) {
	p.IsClosed = p.Closed || (p.ExpiresAt != nil && !now.Before(*p.ExpiresAt))
}

type Vote struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	PollID    primitive.ObjectID `bson:"pollId" json:"pollId"`
	OptionID  string             `bson:"optionId" json:"optionId"`
	VoterID   string             `bson:"voterId" json:"-"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
}

type Result struct {
	OptionID string `json:"optionId"`
	Count    int64  `json:"count"`
}

type PollResponse struct {
	Poll    Poll     `json:"poll"`
	Results []Result `json:"results"`
	Total   int64    `json:"total"`
	Viewers int64    `json:"viewers"`
}

// Event is what travels over Redis Pub/Sub and the WebSocket.
// Type is one of: "results", "status", "viewers".
type Event struct {
	Type      string     `json:"type"`
	PollID    string     `json:"pollId"`
	Results   []Result   `json:"results,omitempty"`
	Total     *int64     `json:"total,omitempty"`
	Viewers   *int64     `json:"viewers,omitempty"`
	IsClosed  *bool      `json:"isClosed,omitempty"`
	Deleted   bool       `json:"deleted,omitempty"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

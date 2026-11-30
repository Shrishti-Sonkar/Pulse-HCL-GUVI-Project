package models

import (
	"testing"
	"time"
)

func TestPollRefresh(t *testing.T) {
	now := time.Now()
	past, future := now.Add(-time.Minute), now.Add(time.Minute)

	cases := []struct {
		name string
		poll Poll
		want bool
	}{
		{"open, no deadline", Poll{}, false},
		{"manually closed", Poll{Closed: true}, true},
		{"deadline in the future", Poll{ExpiresAt: &future}, false},
		{"deadline passed", Poll{ExpiresAt: &past}, true},
		{"closed with future deadline", Poll{Closed: true, ExpiresAt: &future}, true},
	}
	for _, tc := range cases {
		tc.poll.Refresh(now)
		if tc.poll.IsClosed != tc.want {
			t.Errorf("%s: IsClosed = %v, want %v", tc.name, tc.poll.IsClosed, tc.want)
		}
	}
}

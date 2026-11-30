package handlers

import (
	"testing"
	"time"
)

func TestValidExpiry(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name string
		at   time.Time
		want bool
	}{
		{"in the past", now.Add(-time.Hour), false},
		{"too soon", now.Add(2 * time.Second), false},
		{"one hour from now", now.Add(time.Hour), true},
		{"too far away", now.Add(120 * 24 * time.Hour), false},
	}
	for _, tc := range cases {
		if got := validExpiry(tc.at); got != tc.want {
			t.Errorf("%s: validExpiry = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestVoterIDPattern(t *testing.T) {
	good := []string{"3f2504e0-4f89-11d3-9a0c-0305e82c3301", "abcdefghijklmnop"}
	bad := []string{"", "short", "has space in it 123456", "semi;colon-injection-123456", "{\"$ne\":\"x\"}-----------"}
	for _, v := range good {
		if !voterIDRe.MatchString(v) {
			t.Errorf("expected %q to be accepted", v)
		}
	}
	for _, v := range bad {
		if voterIDRe.MatchString(v) {
			t.Errorf("expected %q to be rejected", v)
		}
	}
}

func TestEmailPattern(t *testing.T) {
	if !emailRe.MatchString("a@b.co") {
		t.Error("valid email rejected")
	}
	for _, v := range []string{"", "nope", "a@b", "a b@c.de"} {
		if emailRe.MatchString(v) {
			t.Errorf("expected %q to be rejected", v)
		}
	}
}

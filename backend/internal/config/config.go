// Package config loads and validates environment configuration.
package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port           string
	MongoURI       string
	MongoDatabase  string
	RedisAddr      string
	RedisPassword  string
	RedisURL       string
	JWTSecret      []byte
	AllowedOrigins []string
	TrustedProxies []string
	VoteLimit      int // vote attempts per IP per minute
}

func Load() (Config, error) {
	cfg := Config{
		Port:          get("PORT", "8080"),
		MongoURI:      get("MONGO_URI", "mongodb://localhost:27017"),
		MongoDatabase: get("MONGO_DATABASE", "pulse"),
		RedisAddr:     get("REDIS_ADDR", "localhost:6379"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RedisURL:      os.Getenv("REDIS_URL"),
		VoteLimit:     getInt("RATE_VOTE_PER_MIN", 30),
	}
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		return cfg, errors.New("JWT_SECRET must be set and at least 32 characters long")
	}
	cfg.JWTSecret = []byte(secret)
	cfg.AllowedOrigins = split(get("FRONTEND_ORIGIN", "http://localhost:5173"))
	cfg.TrustedProxies = split(os.Getenv("TRUSTED_PROXIES"))
	return cfg, nil
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getInt(key string, fallback int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil && v > 0 {
		return v
	}
	return fallback
}

func split(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

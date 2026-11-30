package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"pulse/backend/internal/config"
	"pulse/backend/internal/handlers"
	"pulse/backend/internal/middleware"
	"pulse/backend/internal/ratelimit"
	"pulse/backend/internal/realtime"
)

func main() {
	_ = godotenv.Load()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("config: ", err)
	}

	startCtx, cancelStart := context.WithTimeout(context.Background(), 15*time.Second)
	mongoClient, err := mongo.Connect(startCtx, options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		log.Fatal("MongoDB connection: ", err)
	}
	if err := mongoClient.Ping(startCtx, nil); err != nil {
		log.Fatal("MongoDB ping: ", err)
	}
	rdb, err := newRedis(cfg)
	if err != nil {
		log.Fatal("Redis config: ", err)
	}
	if err := rdb.Ping(startCtx).Err(); err != nil {
		log.Fatal("Redis connection: ", err)
	}
	cancelStart()

	appCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db := mongoClient.Database(cfg.MongoDatabase)
	rt := realtime.New(rdb)
	limiter := ratelimit.New(rdb)
	app := handlers.New(db, rdb, rt, limiter, cfg.JWTSecret, cfg.AllowedOrigins)
	auth := middleware.NewAuth(cfg.JWTSecret)

	app.RestoreSchedules(appCtx)
	go rt.RunExpiryWorker(appCtx)

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), limitBody(64<<10))
	// ClientIP() is what rate limiting keys on. Only trust X-Forwarded-For from proxies you list.
	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Fatal("TRUSTED_PROXIES: ", err)
	}
	router.Use(cors.New(cors.Config{
		AllowOrigins: cfg.AllowedOrigins,
		AllowMethods: []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
		MaxAge:       12 * time.Hour,
	}))

	router.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if mongoClient.Ping(ctx, nil) != nil || rdb.Ping(ctx).Err() != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "degraded"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "pulse-api"})
	})

	api := router.Group("/api")
	api.POST("/auth/signup", limiter.Middleware("signup", 10, time.Hour), app.Signup)
	api.POST("/auth/login", limiter.Middleware("login", 20, 5*time.Minute), app.Login)
	api.GET("/polls/:id", app.GetPoll)
	api.GET("/polls/:id/results", app.GetPoll)
	api.POST("/polls/:id/vote", limiter.Middleware("vote", cfg.VoteLimit, time.Minute), app.Vote)

	protected := api.Group("")
	protected.Use(auth.Require())
	protected.POST("/polls", limiter.Middleware("create", 30, time.Hour), app.CreatePoll)
	protected.GET("/polls", app.ListPolls)
	protected.POST("/polls/:id/close", app.ClosePoll)
	protected.POST("/polls/:id/reopen", app.ReopenPoll)
	protected.DELETE("/polls/:id", app.DeletePoll)

	router.GET("/ws/polls/:id", limiter.Middleware("ws", 300, time.Minute), app.PollWebSocket)

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: router, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		log.Printf("Pulse API listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-appCtx.Done()
	log.Println("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func newRedis(cfg config.Config) (*redis.Client, error) {
	if cfg.RedisURL != "" { // e.g. rediss://default:password@host:6379 from a managed provider
		opts, err := redis.ParseURL(cfg.RedisURL)
		if err != nil {
			return nil, err
		}
		return redis.NewClient(opts), nil
	}
	return redis.NewClient(&redis.Options{Addr: cfg.RedisAddr, Password: cfg.RedisPassword}), nil
}

func limitBody(max int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max)
		c.Next()
	}
}

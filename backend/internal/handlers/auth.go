package handlers

import (
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"

	"pulse/backend/internal/middleware"
	"pulse/backend/internal/models"
	"pulse/backend/internal/ratelimit"
)

func (h *Handler) Signup(c *gin.Context) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	// bcrypt only uses the first 72 bytes, so longer passwords are rejected outright.
	if n := utf8.RuneCountInString(name); n < 2 || n > 60 ||
		len(email) > 254 || !emailRe.MatchString(email) ||
		len(req.Password) < 8 || len(req.Password) > 72 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provide a name (2-60 chars), a valid email and a password of 8-72 characters"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not secure password"})
		return
	}
	user := models.User{Name: name, Email: email, PasswordHash: string(hash), CreatedAt: time.Now()}
	res, err := h.db.Collection("users").InsertOne(c.Request.Context(), user)
	if mongo.IsDuplicateKeyError(err) {
		c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create account"})
		return
	}
	user.ID = res.InsertedID.(primitive.ObjectID)
	h.respondWithToken(c, http.StatusCreated, user)
}

func (h *Handler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	// Per-account throttle (in addition to the per-IP one) stops a distributed
	// brute-force against a single account.
	if ok, retry := h.limiter.Allow(c.Request.Context(), "login-email:"+email, 10, 15*time.Minute); !ok {
		ratelimit.Reject(c, retry)
		return
	}
	var user models.User
	err := h.db.Collection("users").FindOne(c.Request.Context(), bson.M{"email": email}).Decode(&user)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}
	h.respondWithToken(c, http.StatusOK, user)
}

func (h *Handler) respondWithToken(c *gin.Context, status int, user models.User) {
	token, err := middleware.CreateToken(user.ID, h.jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create session"})
		return
	}
	c.JSON(status, gin.H{"token": token, "user": gin.H{"id": user.ID.Hex(), "name": user.Name, "email": user.Email}})
}

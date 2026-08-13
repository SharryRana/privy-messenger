package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/privatemessenger/backend/internal/config"
)

// Middleware validates the Bearer access token and attaches an Actor to the
// Gin context. Requests with invalid or missing tokens are rejected with 401.
func Middleware(cfg *config.AuthConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractBearerToken(c)
		if token == "" {
			respondAuthError(c, http.StatusUnauthorized, "unauthenticated", "Missing or malformed Authorization header.")
			return
		}

		claims, err := ParseAccessToken(cfg, token)
		if err != nil {
			if errors.Is(err, ErrTokenInvalid) {
				respondAuthError(c, http.StatusUnauthorized, "token_invalid", "Access token is invalid.")
			} else {
				respondAuthError(c, http.StatusUnauthorized, "token_expired", "Access token has expired.")
			}
			return
		}

		actor, err := claimsToActor(claims)
		if err != nil {
			respondAuthError(c, http.StatusUnauthorized, "token_invalid", "Malformed token claims.")
			return
		}

		c.Set(ActorKey, actor)
		c.Next()
	}
}

// MustGetActor retrieves the Actor from the Gin context. Panics if not set
// (which means the route is missing the auth middleware — a programming error).
func MustGetActor(c *gin.Context) Actor {
	v, exists := c.Get(ActorKey)
	if !exists {
		panic("auth.Middleware not applied to this route")
	}
	return v.(Actor)
}

func extractBearerToken(c *gin.Context) string {
	header := c.GetHeader("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(header, "Bearer ")
}

func claimsToActor(claims *AccessClaims) (Actor, error) {
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return Actor{}, err
	}
	deviceID, err := uuid.Parse(claims.DeviceID)
	if err != nil {
		return Actor{}, err
	}
	sessionID, err := uuid.Parse(claims.SessionID)
	if err != nil {
		return Actor{}, err
	}
	return Actor{UserID: userID, DeviceID: deviceID, SessionID: sessionID}, nil
}

func respondAuthError(c *gin.Context, status int, code, message string) {
	reqID, _ := c.Get("request_id")
	c.AbortWithStatusJSON(status, gin.H{
		"error": gin.H{
			"code":       code,
			"message":    message,
			"request_id": reqID,
		},
	})
}

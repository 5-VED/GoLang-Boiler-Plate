package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"github.com/yourorg/go-boilerplate/internal/auth"
	"github.com/yourorg/go-boilerplate/internal/config"
	"github.com/yourorg/go-boilerplate/internal/models"
	"github.com/yourorg/go-boilerplate/pkg/response"
)

const (
	headerRequestID   = "X-Request-ID"
	ctxKeyRequestID   = "request_id"
	ctxKeyUserID      = "user_id"
	ctxKeyUserEmail   = "user_email"
	ctxKeyUserRole    = "user_role"
)

// ─── RequestID ────────────────────────────────────────────────────────────────

// RequestID injects a unique request ID into the context and response headers.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader(headerRequestID)
		if rid == "" {
			rid = uuid.New().String()
		}
		c.Set(ctxKeyRequestID, rid)
		c.Header(headerRequestID, rid)
		c.Next()
	}
}

// ─── Logger ───────────────────────────────────────────────────────────────────

// Logger logs every request using zerolog with method, path, status, latency.
func Logger(log zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		c.Next()

		rid, _ := c.Get(ctxKeyRequestID)
		ridStr, _ := rid.(string)
		log.Info().
			Str("request_id", ridStr).
			Str("method", c.Request.Method).
			Str("path", path).
			Int("status", c.Writer.Status()).
			Dur("latency", time.Since(start)).
			Str("ip", c.ClientIP()).
			Str("user_agent", c.Request.UserAgent()).
			Msg("request")
	}
}

// ─── Recovery ─────────────────────────────────────────────────────────────────

// Recovery catches panics and returns a 500.
func Recovery(log zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Error().Interface("panic", err).Msg("recovered from panic")
				response.Error(c, http.StatusInternalServerError, "internal server error", nil)
				c.Abort()
			}
		}()
		c.Next()
	}
}

// ─── CORS ─────────────────────────────────────────────────────────────────────

// CORS sets appropriate cross-origin headers based on config.
func CORS(cfg config.CORSConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		allowed := false
		for _, o := range cfg.AllowedOrigins {
			if o == "*" || o == origin {
				allowed = true
				break
			}
		}

		if allowed {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
		}

		c.Header("Access-Control-Allow-Methods", strings.Join(cfg.AllowedMethods, ", "))
		c.Header("Access-Control-Allow-Headers", strings.Join(cfg.AllowedHeaders, ", "))
		c.Header("Access-Control-Max-Age", "86400")
		c.Header("Vary", "Origin")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// ─── JWT Auth ─────────────────────────────────────────────────────────────────

// Authenticate validates the Bearer token and populates Gin context with user claims.
func Authenticate(authSvc *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractBearerToken(c)
		if token == "" {
			response.Error(c, http.StatusUnauthorized, "authorization header required", nil)
			c.Abort()
			return
		}

		// Check blacklist
		if authSvc.IsAccessTokenBlacklisted(c.Request.Context(), token) {
			response.Error(c, http.StatusUnauthorized, "token has been revoked", nil)
			c.Abort()
			return
		}

		claims, err := authSvc.ValidateAccessToken(token)
		if err != nil {
			status := http.StatusUnauthorized
			msg := "invalid token"
			if err == auth.ErrExpiredToken {
				msg = "token has expired"
			}
			response.Error(c, status, msg, nil)
			c.Abort()
			return
		}

		c.Set(ctxKeyUserID, claims.UserID)
		c.Set(ctxKeyUserEmail, claims.Email)
		c.Set(ctxKeyUserRole, string(claims.Role))
		c.Next()
	}
}

// RequireRole gates access to users with specific roles.
func RequireRole(roles ...models.Role) gin.HandlerFunc {
	roleSet := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		roleSet[string(r)] = struct{}{}
	}

	return func(c *gin.Context) {
		role, exists := c.Get(ctxKeyUserRole)
		if !exists {
			response.Error(c, http.StatusUnauthorized, "unauthorized", nil)
			c.Abort()
			return
		}
		roleStr, ok := role.(string)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "unauthorized", nil)
			c.Abort()
			return
		}
		if _, ok := roleSet[roleStr]; !ok {
			response.Error(c, http.StatusForbidden, "insufficient permissions", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}

// ─── Rate Limiter ─────────────────────────────────────────────────────────────

// RateLimiter limits requests per IP using Redis sliding window counters.
func RateLimiter(rdb *redis.Client, maxRequests int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := "rate_limit:" + c.ClientIP()
		ctx := c.Request.Context()

		pipe := rdb.Pipeline()
		incr := pipe.Incr(ctx, key)
		pipe.Expire(ctx, key, window)
		_, err := pipe.Exec(ctx)

		if err != nil {
			// Fail open — don't block on Redis error
			c.Next()
			return
		}

		count := incr.Val()
		c.Header("X-RateLimit-Limit", itoa(maxRequests))
		c.Header("X-RateLimit-Remaining", itoa(max(0, maxRequests-int(count))))

		if int(count) > maxRequests {
			c.Header("Retry-After", itoa(int(window.Seconds())))
			response.Error(c, http.StatusTooManyRequests, "rate limit exceeded", nil)
			c.Abort()
			return
		}

		c.Next()
	}
}

// ─── helpers ──────────────────────────────────────────────────────────────────

func extractBearerToken(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(h, "Bearer ")
}

func itoa(n int) string {
	return strings.TrimRight(strings.TrimRight(
		// Fast int-to-string without importing strconv everywhere
		func() string {
			if n == 0 {
				return "0"
			}
			b := make([]byte, 0, 10)
			neg := n < 0
			if neg {
				n = -n
			}
			for n > 0 {
				b = append([]byte{byte('0' + n%10)}, b...)
				n /= 10
			}
			if neg {
				b = append([]byte{'-'}, b...)
			}
			return string(b)
		}(), ""), "")
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

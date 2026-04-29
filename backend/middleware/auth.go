package middleware

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"xq-backend/config"
)

const ctxUserIDKey = "userID"

// GetCurrentUserID：
// - 优先读取 header: X-User-Id
// - 若无，则读取 query: userId
// - 若依然无，则根据 DEMO_MODE 使用 DEMO_USER_ID（便于你前端未接登录态时联调）
func GetCurrentUserID(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := parseUserID(c)
		if userID == 0 {
			if cfg.DemoMode && cfg.DemoUserID > 0 {
				userID = cfg.DemoUserID
			} else {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"message": "Missing user id (X-User-Id header or userId query).",
				})
				return
			}
		}

		c.Set(ctxUserIDKey, userID)
		c.Next()
	}
}

func parseUserID(c *gin.Context) uint64 {
	// header
	if v := c.GetHeader("X-User-Id"); v != "" {
		if u, err := strconv.ParseUint(v, 10, 64); err == nil {
			return u
		}
	}
	// query
	if v := c.Query("userId"); v != "" {
		if u, err := strconv.ParseUint(v, 10, 64); err == nil {
			return u
		}
	}
	return 0
}

func CurrentUserID(c *gin.Context) uint64 {
	v, ok := c.Get(ctxUserIDKey)
	if !ok {
		return 0
	}
	if id, ok := v.(uint64); ok {
		return id
	}
	return 0
}


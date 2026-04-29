package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"xq-backend/middleware"
	"xq-backend/models"
)

func RecommendList(db *sqlx.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := middleware.CurrentUserID(c)

		page := parseIntDefault(c.Query("page"), 1)
		pageSize := parseIntDefault(c.Query("pageSize"), 10)
		if page < 1 {
			page = 1
		}
		if pageSize < 1 {
			pageSize = 10
		}

		offset := (page - 1) * pageSize

		var list []models.User
		err := db.Select(&list, `
			SELECT id, nickname, avatar, gender, birthday, city, intro, education, salary, marriage
			FROM users
			WHERE id <> ?
			ORDER BY created_at DESC
			LIMIT ? OFFSET ?`, userID, pageSize, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"list": list})
	}
}

func parseIntDefault(s string, def int) int {
	if s == "" {
		return def
	}
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return def
}


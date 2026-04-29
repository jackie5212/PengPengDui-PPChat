package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"xq-backend/models"
)

func UserDetail(db *sqlx.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Query("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Missing id"})
			return
		}

		var user models.User
		if err := db.Get(&user, `
			SELECT id, phone, nickname, avatar, gender, birthday, city, intro, education, salary, marriage
			FROM users WHERE id = ? LIMIT 1`, id); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": user})
	}
}


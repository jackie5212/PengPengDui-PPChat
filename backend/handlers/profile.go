package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"xq-backend/middleware"
)

type UserProfileUpdateReq struct {
	Avatar   string `json:"avatar"`
	Nickname string `json:"nickname"`
	Gender   string `json:"gender"`
	Birthday string `json:"birthday"` // YYYY-MM-DD
	City     string `json:"city"`
	Intro    string `json:"intro"`
}

func UserProfileUpdate(db *sqlx.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := middleware.CurrentUserID(c)
		if userID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Missing current user"})
			return
		}

		var req UserProfileUpdateReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid body"})
			return
		}

		// 简单校验
		if req.Nickname == "" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "nickname required"})
			return
		}

		_, err := db.Exec(`
			UPDATE users
			SET avatar = ?,
				nickname = ?,
				gender = ?,
				birthday = ?,
				city = ?,
				intro = ?
			WHERE id = ?`,
			req.Avatar,
			req.Nickname,
			nullIfEmpty(req.Gender),
			nullIfEmpty(req.Birthday),
			nullIfEmpty(req.City),
			nullIfEmpty(req.Intro),
			userID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		// 返回更新后的信息（前端直接 merge 到 store）
		c.JSON(http.StatusOK, gin.H{
			"avatar":    req.Avatar,
			"nickname":  req.Nickname,
			"gender":    req.Gender,
			"birthday":  req.Birthday,
			"city":      req.City,
			"intro":     req.Intro,
		})
	}
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}


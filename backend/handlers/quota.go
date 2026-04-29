package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"xq-backend/middleware"
	"xq-backend/models"
)

type QuotaActivateReq struct {
	Extra        int    `json:"extra"`
	Reason       string `json:"reason"`
	ActivatedBy  string `json:"activatedBy"`
}

func QuotaInfo(db *sqlx.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := middleware.CurrentUserID(c)
		if userID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Missing current user"})
			return
		}

		// ensure quota row
		_, _ = db.Exec(`
			INSERT IGNORE INTO chat_quota(user_id, limit_total, used_count)
			VALUES (?, 10, 0)
		`, userID)

		var q models.Quota
		if err := db.Get(&q, `
			SELECT user_id, limit_total, used_count
			FROM chat_quota
			WHERE user_id = ?
			LIMIT 1
		`, userID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"quota": q})
	}
}

func QuotaActivate(db *sqlx.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := middleware.CurrentUserID(c)
		if userID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Missing current user"})
			return
		}

		var req QuotaActivateReq
		// Allow empty body
		_ = c.ShouldBindJSON(&req)
		extra := req.Extra
		if extra <= 0 {
			extra = 5
		}

		tx, err := db.Beginx()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Begin tx failed"})
			return
		}
		defer func() { _ = tx.Rollback() }()

		_, _ = tx.Exec(`
			INSERT IGNORE INTO chat_quota(user_id, limit_total, used_count)
			VALUES (?, 10, 0)
		`, userID)

		// lock row
		var limitTotal int
		var usedCount int
		row := tx.QueryRowx(`
			SELECT limit_total, used_count
			FROM chat_quota
			WHERE user_id = ?
			LIMIT 1
			FOR UPDATE
		`, userID)
		if err := row.Scan(&limitTotal, &usedCount); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Quota lock failed"})
			return
		}

		_, err = tx.Exec(`
			UPDATE chat_quota
			SET limit_total = limit_total + ?
			WHERE user_id = ?`, extra, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		// new limit
		newLimitTotal := limitTotal + extra

		_, err = tx.Exec(`
			INSERT INTO chat_quota_activations(user_id, extra_added, reason, activated_by)
			VALUES (?, ?, ?, ?)`, userID, extra, req.Reason, req.ActivatedBy)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		if err := tx.Commit(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Commit failed"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"added":      extra,
			"limitTotal": newLimitTotal,
			"usedCount":  usedCount,
		})
	}
}


package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"xq-backend/middleware"
	"xq-backend/models"
)

type ChatCreateReq struct {
	TargetUserID uint64 `json:"targetUserId"`
}

func ChatCreate(db *sqlx.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req ChatCreateReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid body"})
			return
		}

		myID := middleware.CurrentUserID(c)
		if myID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Missing current user"})
			return
		}
		if req.TargetUserID == 0 || req.TargetUserID == myID {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid target user"})
			return
		}

		// 配对去重：保证 conversation 的 user_a_id/user_b_id 顺序固定
		a := myID
		b := req.TargetUserID
		if a > b {
			a, b = b, a
		}

		tx, err := db.Beginx()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Begin tx failed"})
			return
		}
		defer func() {
			_ = tx.Rollback()
		}()

		// 确保当前用户有 quota 行
		_, _ = tx.Exec(`
			INSERT IGNORE INTO chat_quota(user_id, limit_total, used_count)
			VALUES (?, 10, 0)`, myID)

		var limitTotal int
		var usedCount int
		row := tx.QueryRowx(`SELECT limit_total, used_count FROM chat_quota WHERE user_id = ? LIMIT 1`, myID)
		if err := row.Scan(&limitTotal, &usedCount); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Quota not found"})
			return
		}

		if usedCount >= limitTotal {
			c.JSON(http.StatusForbidden, gin.H{
				"message": "Chat quota used up. Please ask the matchmaker to activate more quota.",
			})
			return
		}

		// 创建/复用会话
		_, err = tx.Exec(`
			INSERT INTO conversations(user_a_id, user_b_id) VALUES (?, ?)
			ON DUPLICATE KEY UPDATE id = id`, a, b)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Create conversation failed"})
			return
		}

		var conversationID uint64
		if err := tx.Get(&conversationID, `SELECT id FROM conversations WHERE user_a_id=? AND user_b_id=? LIMIT 1`, a, b); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Conversation not found after insert"})
			return
		}

		if err := tx.Commit(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Commit failed"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"conversationId": conversationID})
	}
}

func ChatConversations(db *sqlx.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		myID := middleware.CurrentUserID(c)

		rows := []models.ConversationItem{}

		// unread 没实现：先返回 0，前端只做展示
		// lastMessage：取最后一条消息
		query := `
			SELECT
				c.id,
				u.nickname,
				u.avatar,
				m.content AS lastMessage,
				m.created_at AS updateTime,
				0 AS unread
			FROM conversations c
			JOIN users u
			  ON u.id = (CASE WHEN c.user_a_id = ? THEN c.user_b_id ELSE c.user_a_id END)
			LEFT JOIN messages m
			  ON m.id = (
			    SELECT mm.id FROM messages mm
			    WHERE mm.conversation_id = c.id
			    ORDER BY mm.created_at DESC
			    LIMIT 1
			  )
			WHERE c.user_a_id = ? OR c.user_b_id = ?
			ORDER BY m.created_at DESC
			LIMIT 50
		`

		// 扫描 updateTime：因为 models.ConversationItem 里 updateTime 是 *string
		// 所以用自定义结构中转：最后再转成 string
		type tmpRow struct {
			ID          uint64        `db:"id"`
			Nickname    string        `db:"nickname"`
			Avatar      string        `db:"avatar"`
			LastMessage sql.NullString `db:"lastMessage"`
			UpdateTime  sql.NullTime `db:"updateTime"`
			Unread      int           `db:"unread"`
		}
		var tmp []tmpRow
		if err := db.Select(&tmp, query, myID, myID, myID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		for _, r := range tmp {
			var ut *string
			if r.UpdateTime.Valid {
				s := r.UpdateTime.Time.Format("2006-01-02 15:04")
				ut = &s
			}
			var lm *string
			if r.LastMessage.Valid {
				s := r.LastMessage.String
				lm = &s
			}
			rows = append(rows, models.ConversationItem{
				ID:          r.ID,
				Nickname:    r.Nickname,
				Avatar:      r.Avatar,
				LastMessage: lm,
				UpdateTime:  ut,
				Unread:      r.Unread,
			})
		}

		// 前端会用 lastMessage/updateTime 字段渲染
		c.JSON(http.StatusOK, gin.H{"list": rows})
	}
}

func ChatMessages(db *sqlx.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		conversationIDStr := c.Query("conversationId")
		if conversationIDStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Missing conversationId"})
			return
		}

		conversationID, err := strconv.ParseUint(conversationIDStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid conversationId"})
			return
		}

		type msgRow struct {
			ID       uint64 `db:"id" json:"id"`
			SenderID uint64 `db:"senderId" json:"senderId"`
			Content  string `db:"content" json:"content"`
		}
		var rows []msgRow
		if err := db.Select(&rows, `
			SELECT id, sender_id AS senderId, content
			FROM messages
			WHERE conversation_id = ?
			ORDER BY created_at ASC
			LIMIT 200
		`, conversationID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"list": rows})
	}
}

type ChatSendReq struct {
	ConversationID uint64 `json:"conversationId"`
	Content        string `json:"content"`
}

func ChatSend(db *sqlx.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req ChatSendReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid body"})
			return
		}
		myID := middleware.CurrentUserID(c)
		if myID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Missing current user"})
			return
		}
		if req.ConversationID == 0 || req.Content == "" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request"})
			return
		}

		res, err := db.Exec(`
			INSERT INTO messages(conversation_id, sender_id, content, message_type)
			VALUES (?, ?, ?, 'text')
		`, req.ConversationID, myID, req.Content)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		lastID, _ := res.LastInsertId()
		c.JSON(http.StatusOK, gin.H{"id": lastID})
	}
}


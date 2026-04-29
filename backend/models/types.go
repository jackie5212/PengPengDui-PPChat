package models

import "time"

type User struct {
	ID        uint64 `db:"id" json:"id"`
	Phone     string `db:"phone" json:"-"`
	Nickname  string `db:"nickname" json:"nickname"`
	Avatar    string `db:"avatar" json:"avatar"`
	Gender    *string `db:"gender" json:"gender,omitempty"`
	Birthday  *time.Time `db:"birthday" json:"birthday,omitempty"`
	City      *string `db:"city" json:"city,omitempty"`
	Intro     *string `db:"intro" json:"intro,omitempty"`
	Education *string `db:"education" json:"education,omitempty"`
	Salary    *string `db:"salary" json:"salary,omitempty"`
	Marriage  *string `db:"marriage" json:"marriage,omitempty"`
}

type Message struct {
	ID         uint64    `db:"id" json:"id"`
	ConversationID uint64 `db:"conversation_id" json:"conversationId"`
	SenderID   uint64    `db:"sender_id" json:"senderId"`
	Content    string    `db:"content" json:"content"`
	CreatedAt  time.Time `db:"created_at" json:"createdAt"`
}

type ConversationItem struct {
	ID          uint64  `db:"id" json:"id"` // conversation id
	Nickname    string  `db:"nickname" json:"nickname"`
	Avatar      string  `db:"avatar" json:"avatar"`
	LastMessage *string `db:"lastMessage" json:"lastMessage"`
	UpdateTime  *string `db:"updateTime" json:"updateTime"`
	Unread      int     `db:"unread" json:"unread"`
}

type Quota struct {
	UserID     uint64 `db:"user_id" json:"userId"`
	LimitTotal int    `db:"limit_total" json:"limitTotal"`
	UsedCount  int    `db:"used_count" json:"usedCount"`
}


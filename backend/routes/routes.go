package routes

import (
	"xq-backend/config"
	"xq-backend/handlers"
	"xq-backend/middleware"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func SetupRouter(cfg config.Config, database *sqlx.DB) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	// 可选：方便你前端调用跨域（H5 时才需要）
	// r.Use(cors.New(...))

	api := r.Group("/api")
	api.Use(middleware.GetCurrentUserID(cfg))

	api.GET("/recommend/list", handlers.RecommendList(database))
	api.GET("/discover/list", handlers.DiscoverList(database))
	api.GET("/user/detail", handlers.UserDetail(database))
	api.PUT("/user/profile", handlers.UserProfileUpdate(database))

	api.POST("/chat/create", handlers.ChatCreate(database))
	api.GET("/chat/conversations", handlers.ChatConversations(database))
	api.GET("/chat/messages", handlers.ChatMessages(database))
	api.POST("/chat/send", handlers.ChatSend(database))

	api.POST("/quota/activate", handlers.QuotaActivate(database))
	api.GET("/quota/info", handlers.QuotaInfo(database))

	return r
}


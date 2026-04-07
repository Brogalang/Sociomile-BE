package routes

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sociomile/internal/handler"
	"sociomile/internal/middleware"
)

func SetupRouter(
	db *gorm.DB,
	authHandler *handler.AuthHandler,
	conversationHandler *handler.ConversationHandler,
	channelHandler *handler.ChannelHandler,
	ticketHandler *handler.TicketHandler,
	userHandler *handler.UserHandler,
	dashboardHandler *handler.DashboardHandler,
) *gin.Engine {

	r := gin.Default()
	r.SetTrustedProxies(nil)

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	const (
		RoleAdmin     = "admin"
		RoleAgent     = "agent"
		RoleDeveloper = "developer"
	)

	api := r.Group("/api")

	api.GET("/dashboard/stats", dashboardHandler.GetStats)
	api.POST("/channel/webhook", channelHandler.Webhook)
	api.GET("/channel/messages", channelHandler.GetMessagesByExternalUser)

	api.POST("/login", authHandler.Login)
	api.POST("/register", authHandler.Register)
	api.POST("/logout", middleware.AuthMiddleware(), authHandler.Logout)

	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		users := protected.Group("/users")
		{
			users.GET("/agents", userHandler.GetAgents)
		}

		conversations := protected.Group("/conversations")
		{
			conversations.GET("", conversationHandler.GetConversations)
			conversations.POST("/:id/messages", conversationHandler.SendMessage)
			conversations.GET("/:id/messages", conversationHandler.GetMessages)
			conversations.PATCH("/:id/read", conversationHandler.MarkAsRead)
			conversations.PUT("/:id/status", conversationHandler.UpdateStatus)

			conversations.POST(
				"/:id/escalate",
				middleware.RoleMiddleware(RoleAdmin, RoleAgent),
				ticketHandler.Escalate,
			)
		}

		tickets := protected.Group("/tickets")
		{
			tickets.GET("", ticketHandler.List)

			tickets.PUT(
				"/:id/status",
				middleware.RoleMiddleware(RoleAdmin, RoleAgent, RoleDeveloper),
				ticketHandler.UpdateStatus,
			)
		}
	}

	return r
}
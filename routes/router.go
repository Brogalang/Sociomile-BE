package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sociomile/internal/handler"
	"sociomile/internal/middleware"
	"sociomile/internal/service"
	"sociomile/internal/repository"
)

func SetupRouter(db *gorm.DB, authHandler *handler.AuthHandler, conversationHandler *handler.ConversationHandler, channelHandler *handler.ChannelHandler, ticketHandler *handler.TicketHandler) *gin.Engine {

	r := gin.Default()
	r.SetTrustedProxies(nil)

	api := r.Group("/api")

	// channel webhook
	channelRepo := repository.NewChannelRepository(db)
    channelService := service.NewChannelService(channelRepo)
    channelHandler = handler.NewChannelHandler(channelService)

    conversationRepo := repository.NewConversationRepository(db)
    conversationService := service.NewConversationService(conversationRepo)
    conversationHandler = handler.NewConversationHandler(conversationService)

	api.POST("/channel/webhook", channelHandler.Webhook)

	// auth
	api.POST("/login", authHandler.Login)
	api.POST("/register", authHandler.Register)

	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
        conversations := protected.Group("/conversations")
        {
            conversations.GET("", conversationHandler.GetConversations)
            conversations.POST("/:id/messages", conversationHandler.SendMessage)
            conversations.GET("/:id/messages", conversationHandler.GetMessages)
            conversations.PATCH("/:id/read", conversationHandler.MarkAsRead)

            conversations.POST("/:id/escalate",middleware.RoleMiddleware("agent"),ticketHandler.Escalate)
        }

        tickets := protected.Group("/tickets")
        {
            tickets.GET("", ticketHandler.List)
            tickets.PUT("/:id/status",middleware.RoleMiddleware("admin"),ticketHandler.UpdateStatus)
        }
	}

	return r
}
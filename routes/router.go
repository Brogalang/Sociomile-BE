package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"github.com/gin-contrib/cors"
	"time"

	"sociomile/internal/handler"
	"sociomile/internal/middleware"
	"sociomile/internal/service"
	"sociomile/internal/repository"
)

func SetupRouter(db *gorm.DB, authHandler *handler.AuthHandler, conversationHandler *handler.ConversationHandler, channelHandler *handler.ChannelHandler, ticketHandler *handler.TicketHandler) *gin.Engine {

	r := gin.Default()
	r.SetTrustedProxies(nil)

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge: 12 * time.Hour,
	}))

	api := r.Group("/api")

	// channel webhook
	channelRepo := repository.NewChannelRepository(db)
    channelService := service.NewChannelService(channelRepo)
    channelHandler = handler.NewChannelHandler(channelService)

    conversationRepo := repository.NewConversationRepository(db)
    conversationService := service.NewConversationService(conversationRepo)
    conversationHandler = handler.NewConversationHandler(conversationService)

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	api.POST("/channel/webhook", channelHandler.Webhook)
	api.GET("/channel/messages", channelHandler.GetMessagesByExternalUser)

	// auth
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
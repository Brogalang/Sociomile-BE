package main

import (
	"log"

	"sociomile/config"
	"sociomile/internal/domain"
	"sociomile/internal/handler"
	"sociomile/internal/repository"
	"sociomile/internal/service"
	"sociomile/pkg/database"
	"sociomile/routes"
)

func main() {

	config.LoadEnv()

	db := database.Connect()

	db.AutoMigrate(
		&domain.Tenant{},
		&domain.User{},
		&domain.Customer{},
		&domain.Conversation{},
		&domain.Message{},
		&domain.Ticket{},
	)

	// auth
	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo)
	authHandler := handler.NewAuthHandler(authService)

	// conversation
	conversationRepo := repository.NewConversationRepository(db)
	conversationService := service.NewConversationService(conversationRepo)
	conversationHandler := handler.NewConversationHandler(conversationService)

	// channel
	channelRepo := repository.NewChannelRepository(db)
	channelService := service.NewChannelService(channelRepo)
	channelHandler := handler.NewChannelHandler(channelService)

	// ticket
	ticketRepo := repository.NewTicketRepository(db)
	ticketService := service.NewTicketService(ticketRepo)
	ticketHandler := handler.NewTicketHandler(ticketService)

	// router
	r := routes.SetupRouter(
		db,
		authHandler,
		conversationHandler,
		channelHandler,
		ticketHandler,
	)

	log.Println("Server running on :8080")

	r.Run(":8080")
}
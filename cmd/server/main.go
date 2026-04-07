package main

import (
	"log"

	"sociomile/config"
	"sociomile/internal/domain"
	"sociomile/internal/handler"
	"sociomile/internal/repository"
	"sociomile/internal/service"
	"sociomile/internal/worker"
	"sociomile/pkg/database"
	"sociomile/pkg/redis"
	"sociomile/routes"
)

func main() {

	config.LoadEnv()

	// database
	db := database.Connect()

	db.AutoMigrate(
		&domain.Tenant{},
		&domain.User{},
		&domain.Customer{},
		&domain.Conversation{},
		&domain.Message{},
		&domain.Ticket{},
		&domain.ActivityLog{},
	)
	// Seed
	database.Seed(db)

	// redis
	rdb := redis.NewRedis()

	// start async worker
	go worker.StartEventWorker(rdb)

	// repositories
	userRepo := repository.NewUserRepository(db)
	conversationRepo := repository.NewConversationRepository(db)
	channelRepo := repository.NewChannelRepository(db)
	ticketRepo := repository.NewTicketRepository(db)
	activityRepo := repository.NewActivityRepository(db)
	dashboardRepo := repository.NewDashboardRepository(db)

	// services
	authService := service.NewAuthService(userRepo)
	userService := service.NewUserService(userRepo)
	eventService := service.NewEventService(activityRepo, rdb)
	conversationService := service.NewConversationService(conversationRepo, userRepo, rdb)
	channelService := service.NewChannelService(channelRepo, rdb)
	ticketService := service.NewTicketService(ticketRepo, conversationRepo, eventService)
	dashboardService := service.NewDashboardService(dashboardRepo, rdb)

	// handlers
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	conversationHandler := handler.NewConversationHandler(conversationService)
	channelHandler := handler.NewChannelHandler(channelService)
	ticketHandler := handler.NewTicketHandler(ticketService)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)

	// router
	r := routes.SetupRouter(
		db,
		authHandler,
		conversationHandler,
		channelHandler,
		ticketHandler,
		userHandler,
		dashboardHandler,
	)

	log.Println("Server running on :8080")

	r.Run(":8080")
}
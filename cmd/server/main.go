// Room Booking Service API
//
// Сервис бронирования переговорок
//
//	Schemes: http
//	BasePath: /
//	Version: 1.0.0
//
// Consumes:
// - application/json
//
// Produces:
// - application/json
//
// Security:
// - BearerAuth: []
//
// SecurityDefinitions:
// BearerAuth:
//
//	type: http
//	scheme: bearer
//	bearerFormat: JWT
//
// swagger:meta
package main

import (
	"log"
	"room-booking-service/internal/config"
	"room-booking-service/internal/handler"
	"room-booking-service/internal/middleware"
	"room-booking-service/internal/repository"
	"room-booking-service/internal/service"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	cfg := config.Load()

	db, err := repository.InitDB(cfg.DSN)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	repos := repository.New(db)
	services := service.New(repos, cfg.JWTSecret)
	handlers := handler.New(services)

	r := gin.Default()

	// Health check - 200 on ANY request to /_info
	r.Any("/_info", handlers.Info)

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Auth endpoints (no auth required)
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)
	r.POST("/dummyLogin", handlers.DummyLogin)

	// Protected endpoints
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		// Rooms
		protected.GET("/rooms/list", handlers.ListRooms)
		protected.POST("/rooms/create", handlers.CreateRoom)

		// Schedules
		protected.POST("/rooms/:roomId/schedule/create", handlers.CreateSchedule)

		// Slots
		protected.GET("/rooms/:roomId/slots/list", handlers.ListSlots)

		// Bookings
		protected.POST("/bookings/create", handlers.CreateBooking)
		protected.GET("/bookings/list", handlers.ListAllBookings)
		protected.GET("/bookings/my", handlers.MyBookings)
		protected.POST("/bookings/:bookingId/cancel", handlers.CancelBooking)
	}

	log.Printf("Server starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

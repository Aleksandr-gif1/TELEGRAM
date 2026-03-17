package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"telegram-clone/internal/handlers"
	"telegram-clone/internal/middleware"
	"telegram-clone/internal/models"
	"telegram-clone/internal/repository"
	"telegram-clone/internal/services"
	"telegram-clone/internal/websocket"
	"telegram-clone/pkg/auth"
)

func main() {
	// Загрузка .env
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}

	// Инициализация базы данных
	db, err := initDB()
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	// Инициализация JWT менеджера
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default-secret-key"
	}
	jwtManager := auth.NewJWTManager(jwtSecret)

	// Инициализация репозиториев
	userRepo := repository.NewUserRepository(db)
	chatRepo := repository.NewChatRepository(db)
	memberRepo := repository.NewChatMemberRepository(db)
	messageRepo := repository.NewMessageRepository(db)

	// Инициализация WebSocket хаба
	hub := websocket.NewHub()
	go hub.Run()

	// Инициализация сервисов
	authService := services.NewAuthService(userRepo, jwtManager)
	chatService := services.NewChatService(chatRepo, memberRepo, userRepo, messageRepo, hub)
	messageService := services.NewMessageService(messageRepo, chatRepo, memberRepo, userRepo, hub)

	// Инициализация обработчиков
	authHandler := handlers.NewAuthHandler(authService)
	chatHandler := handlers.NewChatHandler(chatService, messageService)
	messageHandler := handlers.NewMessageHandler(messageService)
	userHandler := handlers.NewUserHandler(authService)
	uploadHandler := handlers.NewUploadHandler("./uploads")
	wsHandler := websocket.NewWSHandler(hub)

	// Настройка Gin
	gin.SetMode(gin.DebugMode)
	router := gin.Default()

	// Middleware
	router.Use(middleware.Cors())
	router.Use(middleware.RateLimit())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Serve uploaded files
	router.Static("/uploads", "./uploads")

	// API routes
	v1 := router.Group("/api/v1")
	{
		// Auth routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)

			// Protected routes
			protected := auth.Group("")
			protected.Use(middleware.JWTAuth(jwtManager))
			{
				protected.GET("/me", authHandler.Me)
				protected.POST("/logout", authHandler.Logout)
			}
		}

		// User routes
		users := v1.Group("/users")
		{
			users.GET("/me", middleware.JWTAuth(jwtManager), userHandler.GetMe)
			users.PUT("/me", middleware.JWTAuth(jwtManager), userHandler.UpdateProfile)
			users.GET("/search", middleware.JWTAuth(jwtManager), userHandler.SearchUsers)
			users.GET("/:id", middleware.JWTAuth(jwtManager), userHandler.GetUser)
		}

		// Chat routes
		chats := v1.Group("/chats")
		chats.Use(middleware.JWTAuth(jwtManager))
		{
			chats.GET("", chatHandler.GetChats)
			chats.POST("", chatHandler.CreateChat)
			chats.GET("/:id", chatHandler.GetChat)
			chats.GET("/:id/messages", chatHandler.GetMessages)
			chats.GET("/:id/members", chatHandler.GetMembers)
			chats.POST("/:id/read", messageHandler.MarkAsRead)
			chats.GET("/:id/unread", messageHandler.GetUnreadCount)
			chats.POST("/private/:user_id", chatHandler.GetOrCreatePrivateChat)
		}

		// Message routes
		messages := v1.Group("/messages")
		messages.Use(middleware.JWTAuth(jwtManager))
		{
			messages.POST("", messageHandler.SendMessage)
			messages.GET("/:id", messageHandler.GetMessage)
			messages.PUT("/:id", messageHandler.EditMessage)
			messages.DELETE("/:id", messageHandler.DeleteMessage)
		}

		// Upload routes
		uploads := v1.Group("/upload")
		uploads.Use(middleware.JWTAuth(jwtManager))
		{
			uploads.POST("", uploadHandler.UploadFile)
		}

		// WebSocket route
		v1.GET("/ws", middleware.JWTAuth(jwtManager), wsHandler.HandleWS)
	}

	// Graceful shutdown
	srv := &http.Server{
		Addr:    ":" + getEnv("APP_PORT", "8080"),
		Handler: router,
	}

	go func() {
		log.Printf("server starting on port %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}

	log.Println("server stopped")
}

func initDB() (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "postgres"),
		getEnv("DB_NAME", "telegram_clone"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_SSLMODE", "disable"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	// Auto migration (для разработки)
	err = db.AutoMigrate(
		&models.User{},
		&models.Chat{},
		&models.ChatMember{},
		&models.Message{},
		&models.MessageStatus{},
		&models.Contact{},
	)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

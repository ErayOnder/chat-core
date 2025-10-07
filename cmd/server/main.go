package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/ErayOnder/chat-core/internal/clients"
	"github.com/ErayOnder/chat-core/internal/config"
	"github.com/ErayOnder/chat-core/internal/database"
	"github.com/ErayOnder/chat-core/internal/handlers"
	"github.com/ErayOnder/chat-core/internal/middleware"
	"github.com/ErayOnder/chat-core/internal/repositories"
	"github.com/ErayOnder/chat-core/internal/services"
	"github.com/gorilla/mux"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	db, err := database.New(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := db.AutoMigrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize router
	router := mux.NewRouter()

	// Enable CORS for all routes
	router.Use(middleware.CORS)

	// Initialize clients
	llmClient := clients.NewLLMClient(cfg.LLM.ServiceURL)

	// Initialize repositories
	conversationRepo := repositories.NewConversationRepository(db.DB)
	messageRepo := repositories.NewMessageRepository(db.DB)

	// Initialize services
	conversationService := services.NewConversationService(conversationRepo)
	messageService := services.NewMessageService(messageRepo, conversationRepo, llmClient)

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler(db)
	conversationHandler := handlers.NewConversationHandler(conversationService)
	messageHandler := handlers.NewMessageHandler(messageService)

	// Health check endpoint
	router.HandleFunc("/health", healthHandler.Check).Methods("GET")

	// Conversation routes
	router.HandleFunc("/conversations", conversationHandler.ListConversations).Methods("GET")
	router.HandleFunc("/conversations", conversationHandler.CreateConversation).Methods("POST")
	router.HandleFunc("/conversations/{id}", conversationHandler.GetConversation).Methods("GET")
	router.HandleFunc("/conversations/{id}", conversationHandler.UpdateConversation).Methods("PATCH")
	router.HandleFunc("/conversations/{id}", conversationHandler.DeleteConversation).Methods("DELETE")

	// Message routes
	router.HandleFunc("/conversations/{id}/messages", messageHandler.GetMessages).Methods("GET")
	router.HandleFunc("/conversations/{id}/messages/chat", messageHandler.SendMessage).Methods("POST")
	router.HandleFunc("/messages/{messageId}", messageHandler.GetMessage).Methods("GET")
	router.HandleFunc("/messages/{messageId}", messageHandler.DeleteMessage).Methods("DELETE")

	// Start server
	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Starting chat-core service on %s", addr)

	// Graceful shutdown
	go func() {
		if err := http.ListenAndServe(addr, router); err != nil {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down chat-core service...")
}

package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"docuai/backend/config"
	"docuai/backend/db"
	"docuai/backend/handlers"
	"docuai/backend/middleware"
	"docuai/backend/services"
	"docuai/backend/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// Connect to MongoDB.
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	database, err := db.Connect(ctx, cfg.MongoURI, cfg.MongoDB)
	cancel()
	if err != nil {
		log.Fatalf("mongodb: %v", err)
	}
	log.Printf("connected to MongoDB database %q", cfg.MongoDB)

	sessionStore := store.New(database)

	geminiSvc, err := services.NewGeminiService(cfg.GeminiAPIKey)
	if err != nil {
		log.Fatalf("gemini: %v", err)
	}
	defer geminiSvc.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", handlers.Health)
	mux.HandleFunc("/api/upload", handlers.NewUploadHandler(sessionStore).Handle)
	mux.HandleFunc("/api/questions", handlers.NewQuestionsHandler(sessionStore, geminiSvc).Handle)
	mux.HandleFunc("/api/questionnaire", handlers.NewQuestionnaireHandler(sessionStore).Handle)
	mux.HandleFunc("/api/analyse", handlers.NewAnalyseHandler(sessionStore, geminiSvc).Handle)

	chain := middleware.Logger(middleware.CORS(mux))

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      chain,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	shutdownCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("ClauseIQ backend running on :%s (env=%s)", cfg.Port, cfg.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	<-shutdownCtx.Done()
	log.Println("shutting down...")

	drainCtx, drainCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer drainCancel()

	_ = srv.Shutdown(drainCtx)

	disconnectCtx, disconnectCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer disconnectCancel()
	if err := database.Disconnect(disconnectCtx); err != nil {
		log.Printf("mongo disconnect: %v", err)
	}
}

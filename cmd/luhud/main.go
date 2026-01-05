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

	"github.com/apingbos/luhud/internal/alert"
	"github.com/apingbos/luhud/internal/api"
	"github.com/apingbos/luhud/internal/auth"
	"github.com/apingbos/luhud/internal/monitor"
	"github.com/apingbos/luhud/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// Load environment variables
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbUrl := os.Getenv("DB_URL")
	redisUrl := os.Getenv("REDIS_URL")

	// Initialize Store
	s, err := store.NewStore(dbUrl, redisUrl)
	if err != nil {
		log.Fatalf("Failed to initialize store: %v", err)
	}
	defer s.Close()

	// Initialize Alerting
	alertSvc := alert.NewService()

	// Initialize Monitor Engine
	monitorEngine := monitor.NewEngine(s, alertSvc)

	// Context for background processes
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start Monitor Engine
	go monitorEngine.Start(ctx)

	r := chi.NewRouter()

	// Generic Middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// API Server
	apiSrv := api.NewServer(s)

	// Initialize Auth
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "your-secret-key-change-this-in-production" // fallback for dev
	}
	
	authRepo := auth.NewRepository(s.DB())
	authSvc := auth.NewService(authRepo, jwtSecret)
	authHandler := auth.NewHandler(authSvc)

	// Health Checks
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Metrics
	r.Handle("/metrics", promhttp.Handler())

	// Serve static files
	fileServer := http.FileServer(http.Dir("web"))
	r.Handle("/assets/*", http.StripPrefix("/assets/", fileServer))
	r.Handle("/login.html", fileServer)
	r.Handle("/register.html", fileServer)
	r.Handle("/index.html", fileServer)
	r.Handle("/styles.css", fileServer)
	r.Handle("/script.js", fileServer)

	// Auth Routes (public)
	r.Post("/api/v1/auth/register", authHandler.Register)
	r.Post("/api/v1/auth/login", authHandler.Login)
	r.Post("/api/v1/auth/logout", authHandler.Logout)

	// Protected Routes
	r.Group(func(protected chi.Router) {
		protected.Use(authHandler.AuthMiddleware)
		
		// User Info
		protected.Get("/api/v1/auth/me", authHandler.Me)
		
		// Dashboard and services (protected)
		protected.Mount("/dashboard", apiSrv.Routes())
		protected.Mount("/api/v1/services", apiSrv.Routes())
	})
	
	// Mount public dashboard at root
	r.Mount("/", apiSrv.Routes())
	
	// Also mount API v1 for clarity (will overlap with root mounting but that's ok)
	// This way both / and /api/v1/services work
	r.Route("/api/v1", func(api chi.Router) {
		api.Mount("/", apiSrv.Routes())
	})

	// Main Server
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		fmt.Printf("🚀 Luhud starting on :%s\n", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	<-done
	log.Print("Server stopping...")

	// Stop background services
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server Shutdown Failed:%+v", err)
	}
	log.Print("Server exited gracefully")
}

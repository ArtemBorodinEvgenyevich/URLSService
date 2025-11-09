package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"

	cache_redis "github.com/ArtemBorodinEvgenyevich/URLSService/internal/cache/redis"
	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/handler"
	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/repository"
	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/repository/postgres"
	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

const (
	shutdownPeriod      = 15 * time.Second
	shutdownHardPeriod  = 3 * time.Second
	readinessDrainDelay = 5 * time.Second
)

var isShuttingDown atomic.Bool

func main() {
	exitCode := 0
	defer func() { os.Exit(exitCode) }()

	log.Println("🚀 URL Shortener starting...")

	// Load environment variables
	envFilePath := filepath.Join("docker", ".env")
	if err := godotenv.Load(envFilePath); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	// Build database connection string from environment variables
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		// Construct DB_URL from individual components
		host := getEnvOrDefault("POSTGRES_HOST", "localhost")
		port := getEnvOrDefault("POSTGRES_PORT", "5432")
		user := getEnvOrDefault("POSTGRES_USER", "urlshortener")
		password := getEnvOrDefault("POSTGRES_PASSWORD", "yourpassword")
		dbName := getEnvOrDefault("POSTGRES_DB", "urlshortener")

		dbURL = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
			user, password, host, port, dbName)
	}

	// Setup signal context - cancels on sigterm or sigint
	rootCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	// Setup ongoing context for inflight requests
	// 	not canceled immediately on shutdown signal
	ongoingCtx, stopOngoingGracefully := context.WithCancel(context.Background())
	defer stopOngoingGracefully()

	// Create pool connection to db
	log.Println("📦 Connecting to PostgreSQL...")
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Printf("❌ Unable to create connection pool: %v\n", err)
		exitCode = 1
		return
	}
	defer func() {
		log.Println("🔌 Closing PostgreSQL connection pool...")
		pool.Close()
		log.Println("✅ PostgreSQL connection pool closed")
	}()

	// verify connection
	if err := pool.Ping(context.Background()); err != nil {
		log.Printf("❌ Unable to connect to database: %v\n", err)
		exitCode = 1
		return
	}
	log.Println("✅ Successfully connected to PostgreSQL")

	// Redis setup
	redisClient := setupRedis(context.Background())
	defer func() {
		log.Println("🔌 Closing Redis connection...")
		if err := redisClient.Close(); err != nil {
			log.Printf("⚠️  Error closing Redis connection: %v", err)
		} else {
			log.Println("✅ Redis connection closed")
		}
	}()

	// Setup DI containers
	postgresRepo := postgres.NewURLRepository(pool)

	urlCache := cache_redis.NewURLCache(redisClient)
	urlRepo := repository.NewCachingRepository(postgresRepo, urlCache)
	urlService := service.NewURLService(urlRepo)
	urlHandler := handler.NewURLHandler(urlService)

	// Setup chi router
	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Timeout(60 * time.Second))

	// Setup health endpoints
	serviceHealthCheck := &handler.ServiceHealthCheck{}
	router.Get("/healthz", serviceHealthCheck.HealthCheck())
	router.Get("/readiness", serviceHealthCheck.ReadinessCheck(pool, redisClient, &isShuttingDown))

	// Setup API routes
	router.Get("/{shortCode}", urlHandler.Get)
	router.Post("/shortlink", urlHandler.Create)
	router.Delete("/{shortCode}", urlHandler.Delete)

	// HTTP Server configuration
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "9091"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadTimeout:       15 * time.Second,
		ReadHeaderTimeout: 15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,

		BaseContext: func(listener net.Listener) context.Context {
			return ongoingCtx
		},
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Unable to start server: %v\n", err)
			exitCode = 1
			stop()
		}
		log.Printf("✅ Server listening on port %s", port)
	}()

	// Wait for shutdown signal
	<-rootCtx.Done()
	stop()

	log.Println("\n🛑 Received shutdown signal")

	// readiness prob should start to return 503
	log.Println("📍 Phase 1: Marking service as unavailable...")
	isShuttingDown.Store(true)

	// give time for load balancer to notice service is unavailable
	log.Printf("📍 Phase 2: Waiting %v for load balancer to drain traffic...", readinessDrainDelay)
	time.Sleep(readinessDrainDelay)

	// graceful shutdown
	log.Printf("📍 Phase 3: Shutting down server (timeout: %v)...", shutdownPeriod)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownPeriod)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("⚠️  Graceful shutdown failed: %v", err)
		log.Println("📍 Phase 4: Cancelling ongoing requests...")

		// cancel ongoing requests
		stopOngoingGracefully()

		// hard timeout
		log.Printf("📍 Phase 5: Waiting %v for forced cancellation...", shutdownHardPeriod)
		time.Sleep(shutdownHardPeriod)

		log.Println("⚠️  Forcing server to close...")
		if err := server.Close(); err != nil {
			log.Printf("❌ Error forcing server close: %v", err)
			exitCode = 1
		}

	} else {
		log.Println("✅ Server stopped gracefully")
	}

	log.Println("🎉 Application shutdown complete")
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}

func setupRedis(ctx context.Context) *redis.Client {
	host := getEnvOrDefault("REDIS_HOST", "localhost")
	port := getEnvOrDefault("REDIS_PORT", "6379")
	password := os.Getenv("REDIS_PASSWORD")
	db := getEnvAsInt("REDIS_DB", 0)

	log.Printf("📦 Connecting to Redis at %s:%s...", host, port)

	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%s", host, port),
		Password:     password,
		DB:           db,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		MinIdleConns: 5,
		MaxRetries:   3,
	})

	// verify connection
	pingCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		log.Fatalf("❌ Unable to connect to Redis: %v", err)
	}

	log.Println("✓ Successfully connected to Redis")
	return client
}

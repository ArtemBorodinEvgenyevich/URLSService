package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"

	api_middleware "github.com/ArtemBorodinEvgenyevich/URLSService/internal/api/middleware"
	apiv1 "github.com/ArtemBorodinEvgenyevich/URLSService/internal/api/v1"
	cache_redis "github.com/ArtemBorodinEvgenyevich/URLSService/internal/cache/redis"
	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/config"
	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/logger"
	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/repository"
	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/repository/postgres"
	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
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

	// Logger initialize
	if err := logger.Initialize(); err != nil {
		log.Fatal("Failed to initialize logger:", err)
	}
	defer logger.Sync()

	logger.Info("URL Shortener starting")

	// Load environment variables
	envFilePath := filepath.Join("docker", ".env")
	if err := godotenv.Load(envFilePath); err != nil {
		logger.Warn("Warning: .env file not found, using system environment variables")
	}

	// Load database configuration from environment
	logger.Info("Loading database configuration")
	dbConfig, err := config.LoadDatabaseConfigFromEnv()
	if err != nil {
		logger.Error("Failed to load database configuration", zap.Error(err))
		exitCode = 1
		return
	}

	// Load Redis configuration from environment
	logger.Info("Loading Redis configuration")
	redisConfig, err := config.LoadRedisConfigFromEnv()
	if err != nil {
		logger.Error("Failed to load Redis configuration", zap.Error(err))
		exitCode = 1
		return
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

	// Create pool connection to db with configured timeouts
	logger.Info("Connecting to PostgreSQL")
	pool, err := dbConfig.CreatePool(context.Background())
	if err != nil {
		logger.Error("Unable to create connection pool", zap.Error(err))
		exitCode = 1
		return
	}
	defer func() {
		logger.Info("Closing PostgreSQL connection pool")
		pool.Close()
		logger.Info("PostgreSQL connection pool closed")
	}()
	logger.Info("Successfully connected to PostgreSQL")

	// Create Redis client with configured timeouts
	logger.Info("Connecting to Redis")
	redisClient, err := redisConfig.CreateClient(context.Background())
	if err != nil {
		logger.Error("Unable to connect to Redis", zap.Error(err))
		exitCode = 1
		return
	}
	defer func() {
		logger.Info("Closing Redis connection")
		if err := redisClient.Close(); err != nil {
			logger.Error("Error closing Redis connection", zap.Error(err))
		} else {
			logger.Info("Redis connection closed")
		}
	}()
	logger.Info("Successfully connected to Redis")

	// Setup DI containers
	postgresRepo := postgres.NewURLRepository(pool, dbConfig.QueryTimeout())

	urlCache := cache_redis.NewURLCache(redisClient)
	urlRepo := repository.NewCachingRepository(postgresRepo, urlCache)
	urlService := service.NewURLService(urlRepo)

	// Setup chi router
	router := chi.NewRouter()
	router.Use(middleware.Recoverer)
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(api_middleware.Logging())
	router.Use(middleware.Timeout(60 * time.Second))

	// Register versioned API routes
	apiConfig := &apiv1.Config{
		URLService:   urlService,
		PgPool:       pool,
		RedisClient:  redisClient,
		ShuttingDown: &isShuttingDown,
	}
	apiv1.RegisterRoutes(router, apiConfig)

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
			logger.Error("Unable to start server", zap.Error(err))
			exitCode = 1
			stop()
		}
		logger.Info("Server listening on port", zap.String("port", port))
	}()

	// Wait for shutdown signal
	<-rootCtx.Done()
	stop()

	logger.Info("Received shutdown signal")

	// readiness prob should start to return 503
	logger.Info("Marking service as unavailable")
	isShuttingDown.Store(true)

	// give time for load balancer to notice service is unavailable
	logger.Info(
		"Waiting for load balancer to drain traffic",
		zap.Duration("duration", readinessDrainDelay),
	)
	time.Sleep(readinessDrainDelay)

	// graceful shutdown
	logger.Info(
		"Shutting down server",
		zap.Duration("duration", shutdownPeriod),
	)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownPeriod)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Warn("Graceful shutdown failed", zap.Error(err))
		logger.Info("Cancelling ongoing requests")

		// cancel ongoing requests
		stopOngoingGracefully()

		// hard timeout
		logger.Info(
			"Waiting for forced cancellation",
			zap.Duration("duration", shutdownHardPeriod),
		)
		time.Sleep(shutdownHardPeriod)

		logger.Warn("Forcing server to close")
		if err := server.Close(); err != nil {
			logger.Error("Error forcing server close", zap.Error(err))
			exitCode = 1
		}

	} else {
		logger.Info("Server stopped gracefully")
	}

	logger.Info("Application shutdown complete")
}

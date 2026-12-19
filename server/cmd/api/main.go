package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/config"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/database"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/logger"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/middleware"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/modules/auth"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/modules/health"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/modules/root"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/modules/user"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/queue"
)

const (
	closeTimeout             = 5 * time.Second  // releasing database connections
	shutdownTimeout          = 10 * time.Second // graceful HTTP server shutdown
	globalRateLimitPerMinute = 300
	fallbackProfilePhotoPath = "data/assets/fallback-profile-photo.webp"
	defaultGeoIPDBPath       = "data/geoip/GeoLite2-City.mmdb"
)

func main() {
	log := logger.Get()
	if err := run(); err != nil {
		log.Error(fmt.Sprintf("Application error: %v", err))
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log := logger.Get()
	log.Info("Initialize the process")

	// loading the application configuration
	cfg, err := config.Get()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	log.Info("Environment is valid")

	// making a connection with the mongo database
	mongoStore, err := database.NewMongo(ctx, database.MongoOptions{
		URI:            cfg.MongoURI,
		Database:       cfg.MongoDatabase,
		MaxPoolSize:    cfg.MongoMaxPoolSize,
		MinPoolSize:    cfg.MongoMinPoolSize,
		ConnectTimeout: cfg.MongoConnectTimeout,
		PingTimeout:    cfg.MongoPingTimeout,
	})

	if err != nil {
		return fmt.Errorf("mongo error: %w", err)
	}

	defer func() {
		closeCtx, closeCancel := context.WithTimeout(context.Background(), closeTimeout)
		defer closeCancel()

		if err := mongoStore.Close(closeCtx); err != nil {
			log.Error(fmt.Sprintf("failed to close MongoDB connection: %v", err))
		}
	}()

	log.Info("MongoDB connection established")

	// making a connection with the redis database
	redisStore, err := database.NewRedis(ctx, database.RedisOptions{
		Host:         cfg.RedisHost,
		Port:         cfg.RedisPort,
		Username:     cfg.RedisUsername,
		Password:     cfg.RedisPassword,
		DB:           cfg.RedisDB,
		PoolSize:     cfg.RedisPoolSize,
		MinIdleConns: cfg.RedisMinIdleConns,
		DialTimeout:  cfg.RedisDialTimeout,
		ReadTimeout:  cfg.RedisReadTimeout,
		WriteTimeout: cfg.RedisWriteTimeout,
		PingTimeout:  cfg.RedisPingTimeout,
	})
	if err != nil {
		return fmt.Errorf("redis error: %w", err)
	}
	defer func() {
		if err := redisStore.Close(); err != nil {
			log.Error(fmt.Sprintf("failed to close Redis connection: %v", err))
		}
	}()

	log.Info("Redis connection established")

	// making a connection with S3 and ensuring bucket, policy, CORS, and fallback assets
	s3Store, err := database.NewS3(ctx, database.S3Options{
		Endpoint:                 cfg.S3Endpoint,
		Region:                   cfg.S3Region,
		Bucket:                   cfg.S3Bucket,
		AccessKeyID:              cfg.AWSAccessKeyID,
		SecretAccessKey:          cfg.AWSSecretAccessKey,
		ForcePathStyle:           cfg.S3ForcePathStyle,
		PublicPrefix:             cfg.S3PublicPrefix,
		PublicBaseURL:            cfg.S3PublicBaseURL,
		PresignExpires:           time.Duration(cfg.S3PresignExpiresSeconds) * time.Second,
		CORSAllowedOrigins:       cfg.S3CORSAllowedOrigins,
		FallbackProfilePhotoPath: fallbackProfilePhotoPath,
		PingTimeout:              cfg.S3PingTimeout,
	})
	if err != nil {
		return fmt.Errorf("s3 error: %w", err)
	}

	log.Info("S3 connection and bucket ready")

	// task queue: the raw asynq client stays a compositional-root detail;
	// modules receive it only behind the producer-facing queue.Queue wall
	queueClient := asynq.NewClient(asynq.RedisClientOpt{
		Addr:         fmt.Sprintf("%s:%d", cfg.RedisHost, cfg.RedisPort),
		Username:     cfg.RedisUsername,
		Password:     cfg.RedisPassword,
		DB:           cfg.RedisDB,
		DialTimeout:  cfg.RedisDialTimeout,
		ReadTimeout:  cfg.RedisReadTimeout,
		WriteTimeout: cfg.RedisWriteTimeout,
		PoolSize:     cfg.RedisPoolSize,
	})
	defer func() {
		if err := queueClient.Close(); err != nil {
			log.Error(fmt.Sprintf("failed to close queue client: %v", err))
		}
	}()

	log.Info("Queue client ready")

	taskQueue := queue.New(queueClient)

	// setting the gin mode based on the environment
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// registering middlewares
	dbPath := cfg.GeoIPDBPath
	if dbPath == "" {
		dbPath = defaultGeoIPDBPath
	}

	geo, err := middleware.NewGeoResolver(middleware.GeoResolverConfig{
		DBPath: dbPath,
	})
	if err != nil {
		return fmt.Errorf("failed to initialize GeoResolver: %w", err)
	}
	defer func() {
		if err := geo.Close(); err != nil {
			log.Error(fmt.Sprintf("failed to close GeoResolver: %v", err))
		}
	}()

	router.Use(
		gin.Recovery(),
		middleware.RequestID(),
		middleware.RequestIP(),
		middleware.RequestLogger(),
		middleware.CORS(middleware.CORSConfig{
			AllowedOrigins: cfg.CORSAllowedOrigins,
		}),
		middleware.RequestUserAgent(),
		middleware.RequestGeo(geo),
		middleware.RateLimiter(
			middleware.RateLimiterConfig{
				Client: redisStore.Client(),
				Limit:  globalRateLimitPerMinute,
				Window: time.Minute,
				KeyGen: func(c *gin.Context) string {
					return "global:" + middleware.GetRequestIP(c)
				},
			},
		),
	)

	authGuard := middleware.AuthGuard(middleware.AuthGuardConfig{AccessTokenSecret: cfg.AccessTokenSecret, Client: redisStore.Client()})

	// registering routes
	root.Register(router, redisStore, mongoStore, s3Store, taskQueue)
	health.Register(router, redisStore, mongoStore, s3Store, taskQueue)
	auth.Register(router, authGuard, cfg.FrontendAppURL, cfg.AccessTokenSecret, cfg.MFAEncryptionKey, cfg.EmailSignOutSecret, cfg.AppEnv == "production", redisStore, mongoStore, s3Store, taskQueue)
	user.Register(router, authGuard, redisStore, mongoStore, s3Store)

	// starting the HTTP server
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// starting the server in a separate goroutine to allow graceful shutdown
	serverErr := make(chan error, 1)

	go func() {
		log.Info(fmt.Sprintf("Server listening on port %d", cfg.Port))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- fmt.Errorf("server failed to start: %w", err)
		}
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		log.Info("Shutdown signal received")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server forced to shutdown: %w", err)
	}

	log.Info("Server stopped cleanly")

	return nil
}

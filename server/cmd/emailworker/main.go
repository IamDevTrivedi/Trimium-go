package main

import (
	"fmt"
	"os"

	"github.com/hibiken/asynq"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/config"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/logger"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/mailer"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/tasks"
	"github.com/IamDevTrivedi/Trimium-go/server/internal/workers"
)

func main() {
	log := logger.Get()
	if err := run(); err != nil {
		log.Error(fmt.Sprintf("Application error: %v", err))
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Get()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	mailClient, err := mailer.New(mailer.Options{
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
		Username: cfg.SMTPUsername,
		Password: cfg.SMTPPassword,
		TLS:      mailer.TLSOpportunistic,
	})
	if err != nil {
		return fmt.Errorf("mailer init error: %w", err)
	}

	emailWorker := workers.NewEmailWorker(cfg.FromEmail, mailClient)

	server := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:         fmt.Sprintf("%s:%d", cfg.RedisHost, cfg.RedisPort),
			Username:     cfg.RedisUsername,
			Password:     cfg.RedisPassword,
			DB:           cfg.RedisDB,
			DialTimeout:  cfg.RedisDialTimeout,
			ReadTimeout:  cfg.RedisReadTimeout,
			WriteTimeout: cfg.RedisWriteTimeout,
			PoolSize:     cfg.RedisPoolSize,
		},
		asynq.Config{Concurrency: cfg.AsynqConcurrency},
	)

	mux := asynq.NewServeMux()
	mux.HandleFunc(tasks.TypeEmailSend, emailWorker.HandleEmailSend)

	if err := server.Run(mux); err != nil {
		return fmt.Errorf("could not run asynq server: %w", err)
	}

	return nil
}

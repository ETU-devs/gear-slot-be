package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ETU-devs/gear-slot-be/internal/auth"
	"github.com/ETU-devs/gear-slot-be/internal/config"
	"github.com/ETU-devs/gear-slot-be/internal/database"
	"github.com/ETU-devs/gear-slot-be/internal/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		// Не выводим ошибку драйвера: она может содержать DSN.
		return errors.New("не удалось подключиться к PostgreSQL; проверьте DATABASE_URL и службу")
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	gin.SetMode(gin.ReleaseMode)
	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           routes.New(db, auth.Tokens{Secret: cfg.JWTSecret, TTL: cfg.JWTTTL}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	failures := make(chan error, 1)
	go func() { log.Printf("API слушает %s", cfg.Addr); failures <- server.ListenAndServe() }()
	select {
	case err := <-failures:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdown)
}

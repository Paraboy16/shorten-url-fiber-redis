package main

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/Paraboy16/shorten-url-fiber-redis/config"
	"github.com/Paraboy16/shorten-url-fiber-redis/database"
	"github.com/Paraboy16/shorten-url-fiber-redis/routes"
)

func main() {
	// .env is only a convenience for local runs; in Docker the variables are
	// already set.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("reading .env: %v", err)
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	store := database.New(cfg.RedisAddr, cfg.RedisPassword)
	defer store.Close()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := store.Ping(ctx); err != nil {
		log.Fatalf("connecting to Redis at %s: %v", cfg.RedisAddr, err)
	}

	app := routes.NewApp(cfg, store)
	go func() {
		<-ctx.Done()
		log.Print("shutting down")
		if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
			log.Printf("shutdown: %v", err)
		}
	}()

	log.Printf("listening on :%s, short links start with %s", cfg.Port, cfg.BaseURL)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}

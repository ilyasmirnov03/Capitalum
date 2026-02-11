package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"capitalum/api/internal/config"
	"capitalum/api/internal/database"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load(nil)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	if err := database.RunMigrations(cfg.DB.DSN()); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	pool, err := database.NewPool(ctx, &cfg.DB)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	fmt.Println("Hello, World!")
	<-ctx.Done()
}

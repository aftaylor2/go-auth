package main

import (
	"log"
	"time"

	"github.com/aftaylor2/go-auth/internal/config"
	"github.com/aftaylor2/go-auth/internal/database"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	userRepo := database.NewUserRepository(db)

	cutoff := time.Now().Add(-1 * time.Hour)
	deleted, err := userRepo.DeleteExpiredRefreshTokens(cutoff)
	if err != nil {
		log.Fatalf("Token cleanup failed: %v", err)
	}

	log.Printf("Token cleanup complete: deleted %d expired refresh tokens", deleted)
}

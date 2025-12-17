package main

import (
	"log"
	"net/http"
	"time"

	"github.com/aftaylor2/go-auth/internal/auth"
	"github.com/aftaylor2/go-auth/internal/config"
	"github.com/aftaylor2/go-auth/internal/database"
	"github.com/aftaylor2/go-auth/internal/handlers"
	"github.com/aftaylor2/go-auth/internal/middleware"
	"github.com/aftaylor2/go-auth/internal/models"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	log.Println("Database connected and migrated successfully")

	jwtManager := auth.NewJWTManager(cfg.JWTSecret, cfg.AccessExpiry, cfg.RefreshExpiry)
	userRepo := database.NewUserRepository(db)

	if cfg.DBGoRoutines {
		go startTokenCleanup(userRepo)
		log.Println("Token cleanup goroutine started")
	}

	authHandler := handlers.NewAuthHandler(userRepo, jwtManager)
	profileHandler := handlers.NewProfileHandler(userRepo, jwtManager)
	usersHandler := handlers.NewUsersHandler(userRepo, jwtManager)

	r := chi.NewRouter()

	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.RequestID)
	r.Use(middleware.JSONContentType)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status": "ok"}`))
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
			r.Post("/refresh", authHandler.Refresh)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(jwtManager))

			r.Route("/profile", func(r chi.Router) {
				r.With(middleware.RequireScope(models.ScopeProfileRead)).Get("/", profileHandler.GetProfile)
				r.With(middleware.RequireScope(models.ScopeProfileUpdate)).Put("/", profileHandler.UpdateProfile)
				r.With(middleware.RequireScope(models.ScopeProfileUpdate)).Post("/password", profileHandler.ChangePassword)
			})

			r.Route("/users", func(r chi.Router) {
				r.With(middleware.RequireScope(models.ScopeUsersRead)).Get("/", usersHandler.List)
				r.With(middleware.RequireScope(models.ScopeUsersRead)).Get("/{id}", usersHandler.Get)
				r.With(middleware.RequireScope(models.ScopeUsersCreate)).Post("/", usersHandler.Create)
				r.With(middleware.RequireScope(models.ScopeUsersUpdate)).Put("/{id}", usersHandler.Update)
				r.With(middleware.RequireScope(models.ScopeUsersDelete)).Delete("/{id}", usersHandler.Delete)
			})
		})
	})

	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := http.ListenAndServe(":"+cfg.ServerPort, r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func startTokenCleanup(userRepo *database.UserRepository) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		cutoff := time.Now().Add(-1 * time.Hour)
		deleted, err := userRepo.DeleteExpiredRefreshTokens(cutoff)
		if err != nil {
			log.Printf("Token cleanup error: %v", err)
			continue
		}
		if deleted > 0 {
			log.Printf("Token cleanup: deleted %d expired refresh tokens", deleted)
		}
	}
}

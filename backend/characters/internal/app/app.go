package app

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	httphandler "github.com/mablinov/characters/internal/controller/http"
	"github.com/mablinov/characters/internal/config"
	"github.com/mablinov/characters/internal/repository"
	"github.com/mablinov/characters/internal/usecase"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

func Run(ctx context.Context, cfg config.Config) error {
	// Connect to database
	db, err := sqlx.Connect("postgres", cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	// Run migrations
	goose.SetBaseFS(embedMigrations)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("failed to set dialect: %w", err)
	}
	
	// Use a separate version table for characters service
	goose.SetTableName("goose_db_version_characters")

	sqlDB, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("failed to open database for migrations: %w", err)
	}
	defer sqlDB.Close()

	if err := goose.Up(sqlDB, "migrations"); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	// Initialize repository
	repo := repository.NewCharacterRepository(db)

	// Initialize usecases
	createUsecase := usecase.NewCreateCharacterUsecase(repo)
	updateUsecase := usecase.NewUpdateCharacterUsecase(repo)
	deleteUsecase := usecase.NewDeleteCharacterUsecase(repo)
	getUsecase := usecase.NewGetCharacterUsecase(repo)
	listUsecase := usecase.NewListCharactersUsecase(repo)

	// Initialize HTTP handler
	handler := httphandler.NewHandler(
		createUsecase,
		updateUsecase,
		deleteUsecase,
		getUsecase,
		listUsecase,
	)

	// Setup router
	router := mux.NewRouter()
	
	// Enable CORS
	router.Use(corsMiddleware)
	
	handler.RegisterRoutes(router)

	// Start HTTP server
	srv := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	log.Printf("Starting characters service on port %s", cfg.HTTPPort)

	errChan := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	select {
	case <-ctx.Done():
		log.Println("Shutting down gracefully...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	case err := <-errChan:
		return err
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

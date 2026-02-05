package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/mytheresa/go-hiring-challenge/internal/adapter/db/postgres"
	cataloghttp "github.com/mytheresa/go-hiring-challenge/internal/adapter/http/catalog"
	categorieshttp "github.com/mytheresa/go-hiring-challenge/internal/adapter/http/categories"
	"github.com/mytheresa/go-hiring-challenge/internal/usecase/catalog"
	"github.com/mytheresa/go-hiring-challenge/internal/usecase/categories"
)

func RunServer() error {
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, close := postgres.New(
		cfg.PostgresUser,
		cfg.PostgresPassword,
		cfg.PostgresDB,
		cfg.PostgresHost,
		cfg.PostgresPort,
	)
	defer close()

	productsRepo := postgres.NewProductsRepository(db)
	categoriesRepo := postgres.NewCategoriesRepository(db)

	catalogService := catalog.NewService(productsRepo)
	categoriesService := categories.NewService(categoriesRepo)

	catalogHandler := cataloghttp.NewHandler(catalogService)
	categoriesHandler := categorieshttp.NewHandler(categoriesService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /catalog", catalogHandler.HandleGet)
	mux.HandleFunc("GET /catalog/{code}", catalogHandler.HandleGetByCode)
	mux.HandleFunc("GET /categories", categoriesHandler.HandleList)
	mux.HandleFunc("POST /categories", categoriesHandler.HandleCreate)

	srv := &http.Server{
		Addr:    fmt.Sprintf("0.0.0.0:%s", cfg.HTTPPort),
		Handler: mux,
	}

	go func() {
		log.Printf("Starting server on http://%s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("Server failed: %s", err)
		}
		log.Println("Server stopped gracefully")
	}()

	<-ctx.Done()
	log.Println("Shutting down server...")
	_ = srv.Shutdown(ctx)
	stop()
	return nil
}

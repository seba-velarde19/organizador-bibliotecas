package main

import (
	"biblioteca/database"
	"biblioteca/internal/config"
	"biblioteca/internal/handler"
	"biblioteca/internal/service"
	"biblioteca/internal/store"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if cfg.Seed {
		if err := database.SeedIfEmpty(db); err != nil {
			log.Fatal(err)
		}
	}

	bookStore := store.New(db)
	bookService := service.NewBookService(bookStore)
	bookHandler := handler.NewBookHandler(bookService)

	mux := http.NewServeMux()
	bookHandler.RegisterRoutes(mux)

	if cfg.FrontendDir != "" {
		if info, err := os.Stat(cfg.FrontendDir); err == nil && info.IsDir() {
			mux.Handle("GET /", http.FileServer(http.Dir(cfg.FrontendDir)))
			log.Printf("sirviendo front desde %s", cfg.FrontendDir)
		} else {
			log.Printf("front no encontrado en %s, solo se sirve la API", cfg.FrontendDir)
		}
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler.Recover(handler.Logging(handler.CORS(mux))),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("servidor escuchando en http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	log.Println("apagando servidor...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("error al apagar: %v", err)
	}
}

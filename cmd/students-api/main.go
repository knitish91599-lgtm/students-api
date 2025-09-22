package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/knitish91599-lgtm/students-api/internal/config"
	"github.com/knitish91599-lgtm/students-api/internal/http/handlers/student"
	"github.com/knitish91599-lgtm/students-api/internal/storage/sqlite"
)

func main() {
	fmt.Println("Welcome to students-api")

	//loading config
	cfg := config.MustLoad()

	//database setup
	storage, err := sqlite.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	slog.Info("storage initialized", slog.String("env", cfg.Env), slog.String("version", "1.0.0"))

	//setting up router
	//http is a in built http server
	router := http.NewServeMux()

	router.HandleFunc("POST /api/students", student.New(storage))

	//setting up the server

	slog.Info("Server has Started", slog.String("address", cfg.Addr))
	//	fmt.Printf("Server started %s", cfg.Addr)

	server := http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe() //starts the server

		if err != nil {
			log.Fatal("failed to start")
		}
	}()

	<-done

	slog.Info("Shutting the server down")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	//Graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		slog.Error("failed to shutdown the server", slog.String("error", err.Error()))
	}

	slog.Info("Server Shutdown Successful")

}

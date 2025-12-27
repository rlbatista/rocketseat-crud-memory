package main

import (
	"crud-memory/api"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		slog.Error("cant initialize system", "error", err)
		os.Exit(1)
	}
	fmt.Println("all systems offline")
}

func run() error {
	server := http.Server{
		ReadTimeout:  10 * time.Second,
		IdleTimeout:  time.Minute,
		WriteTimeout: 10 * time.Second,
		Addr:         ":8080",
		Handler:      api.NewHandler(),
	}
	if err := server.ListenAndServe(); err != nil {
		return err
	}
	return nil
}

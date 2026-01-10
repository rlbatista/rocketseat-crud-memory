package main

import (
	"context"
	"crud-memory/api"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dbUrl := "postgres://dbUser:S&nh@@localhost:7654/dbGoCrud"
	poolDB, err := pgxpool.New(context.Background(), dbUrl)
	if err != nil {
		fmt.Fprintf(os.Stderr, "can't connect on db %v\n", err)
		os.Exit(1)
	}
	defer poolDB.Close()
	if err := run(poolDB); err != nil {
		slog.Error("cant initialize system", "error", err)
		os.Exit(1)
	}
	fmt.Println("all systems offline")
}

func run(dbPool *pgxpool.Pool) error {
	server := http.Server{
		ReadTimeout:  10 * time.Second,
		IdleTimeout:  time.Minute,
		WriteTimeout: 10 * time.Second,
		Addr:         ":8080",
		Handler:      api.NewHandler(dbPool),
	}
	if err := server.ListenAndServe(); err != nil {
		return err
	}
	return nil
}

package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	httpAddressEnvVar = "HTTP_ADDR"
	dbURLEnvVar       = "DATABASE_URL"
)

const (
	idleTimeout       = time.Second * 60
	dbPingTimeout     = time.Second * 2
	readHeaderTimeout = time.Second * 2
	readTimeout       = time.Second * 5
	writeTimeout      = time.Second * 10
)

func healthzHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("server is healthy"))
}

func run(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	httpAddress := os.Getenv(httpAddressEnvVar)
	dbURL := os.Getenv(dbURLEnvVar)
	if httpAddress == "" {
		return fmt.Errorf("missing %s environment variable", httpAddressEnvVar)
	}
	if dbURL == "" {
		return fmt.Errorf("missing %s environment variable", dbURLEnvVar)
	}

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("failed to initialize pgxpool: %w", err)
	}
	defer pool.Close()

	pingDeadlineContext, pingCancelFunc := context.WithTimeout(ctx, dbPingTimeout)
	defer pingCancelFunc()

	err = pool.Ping(pingDeadlineContext)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	mux := http.NewServeMux()

	getSeatsHandler := newGetSeatsHandler(pool)
	mux.HandleFunc("GET /healthz", healthzHandler)
	mux.HandleFunc("GET /seats", getSeatsHandler)

	serveError := make(chan error, 1)
	server := http.Server{
		Addr:              httpAddress,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		Handler:           mux,
	}
	go func() {
		fmt.Printf("Starting server on: %s\n", httpAddress)
		serveError <- server.ListenAndServe()
	}()

	select {
	case err := <-serveError:
		return fmt.Errorf("serve error %w", err)
	case <-ctx.Done():
		fmt.Println("Shutting down...", httpAddress)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), writeTimeout)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}

func main() {
	err := run(context.Background())
	if err != nil {
		log.Fatalf("shutting down: %v", err)
	}
}

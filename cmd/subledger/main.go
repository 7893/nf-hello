package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"subledger/internal/api"
	"subledger/internal/store"
	"subledger/web"
)

func main() {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		dsn = strings.TrimSpace(os.Getenv("POSTGRES_URI"))
	}
	if dsn == "" {
		log.Fatal("DATABASE_URL or POSTGRES_URI is required")
	}

	adminPass := strings.TrimSpace(os.Getenv("ADMIN_PASS"))

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	st, err := store.Connect(sigCtx, dsn)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer st.Close()

	if err := st.InitSchema(sigCtx); err != nil {
		log.Fatalf("init db schema: %v", err)
	}
	log.Println("connected to PostgreSQL and ensured subscriptions & account_balances tables")

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           api.NewHandler(st, adminPass, web.Assets),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("SubLedger listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			log.Fatalf("http server error: %v", err)
		}
	case <-sigCtx.Done():
		log.Println("shutdown signal received, draining HTTP connections...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown error: %v", err)
		}
		log.Println("SubLedger stopped cleanly")
	}
}

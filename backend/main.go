package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sharevault/config"
	"sharevault/handlers"
	"sharevault/jobs"
	"sharevault/routes"
	"syscall"
	"time"
)

func main() {
	cfg, db := config.Load()
	pool, _ := db.DB()
	defer pool.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan struct{})
	go func() { defer close(done); jobs.Run(ctx, db) }()
	server := http.Server{Addr: ":8080", Handler: routes.New(handlers.API{Config: cfg, DB: db}), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 5 * time.Minute, WriteTimeout: 6 * time.Minute, IdleTimeout: 60 * time.Second}
	go func() {
		log.Print("ShareVault listening on :8080")
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	<-ctx.Done()
	timeout, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := server.Shutdown(timeout); err != nil {
		log.Print(err)
	}
	<-done
}

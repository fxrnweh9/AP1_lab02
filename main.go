package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"assignment2/internal/server"
	"assignment2/internal/store"
	"assignment2/internal/worker"
)

func main() {
	// Generic store
	st := store.NewStore[string, string]()

	srv := server.NewServer(st)
	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: srv.Handler(),
	}

	// Start background worker
	stopChan := make(chan struct{})
	go worker.StartWorker(stopChan, func() (int64, int) {
		return srv.Requests(), st.Len()
	})

	// Graceful shutdown
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		<-c
		log.Println("Shutting down server...")
		close(stopChan)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(ctx); err != nil {
			log.Fatal(err)
		}
	}()

	log.Println("Server started on :8080")
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

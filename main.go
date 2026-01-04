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

	"go-epl/server"
)

func main() {
	srv := server.NewServer()

	mux := http.NewServeMux()

	// /data handles GET and POST
	mux.HandleFunc("/data", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			srv.GetDataHandler(w, r)
		case http.MethodPost:
			srv.PostDataHandler(w, r)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})

	// /data/{key} for DELETE
	mux.HandleFunc("/data/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			srv.DeleteDataHandler(w, r)
			return
		}
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	})

	mux.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			srv.StatsHandler(w, r)
			return
		}
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	})

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	srv.StartBackgroundWorker()

	serverErrors := make(chan error, 1)
	go func() {
		fmt.Println("Server starting on :8080")
		serverErrors <- httpServer.ListenAndServe()
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		log.Fatalf("Error starting server: %v", err)
	case <-shutdown:
		fmt.Println("\nShutdown signal received")

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		srv.StopBackgroundWorker()

		if err := httpServer.Shutdown(ctx); err != nil {
			log.Printf("Graceful shutdown failed: %v\n", err)
			if err := httpServer.Close(); err != nil {
				log.Fatalf("Force shutdown failed: %v", err)
			}
		}
	}

	fmt.Println("Server stopped")
}

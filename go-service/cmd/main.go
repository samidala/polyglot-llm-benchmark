package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/user/polyglot-llm-benchmark/internal/api"
	"github.com/user/polyglot-llm-benchmark/internal/benchmark"
	"github.com/user/polyglot-llm-benchmark/internal/client"
	"github.com/user/polyglot-llm-benchmark/internal/metrics"
)

func main() {
	pythonURL := os.Getenv("PYTHON_LLM_URL")
	if pythonURL == "" {
		pythonURL = "http://localhost:8000"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	pyClient := client.NewPythonClient(pythonURL)
	store := metrics.NewStore()
	runner := benchmark.NewRunner(pyClient, store)
	handler := api.NewHandler(pyClient, store, runner)

	mux := http.NewServeMux()
	mux.HandleFunc("/generate", handler.Generate)
	mux.HandleFunc("/benchmark", handler.Benchmark)
	mux.HandleFunc("/metrics", handler.Metrics)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	// Initializing the server in a goroutine so that it won't block the graceful shutdown handling
	go func() {
		log.Printf("Starting Go Public API on port %s...", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server with a timeout of 5 seconds.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exiting")
}

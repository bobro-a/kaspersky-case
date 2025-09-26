package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"test-case/internal/app"
	"test-case/pkg/config"
)

func main() {
	cfg := config.NewConfigApp()
	a, err := app.New(cfg)
	wg := sync.WaitGroup{}
	wg.Add(1)
	if err != nil {
		log.Fatalf("Failed to create application: %v", err)
	}

	go func() {
		defer wg.Done()
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		log.Println("Shutting down the application...")
		a.Shutdown()
		log.Println("Application shutdown complete")
	}()

	log.Println("Server start...")
	if err := a.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("Failed to start application: %v", err)
	}
	wg.Wait()
}

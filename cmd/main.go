package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"test-case/internal/app"
	"test-case/pkg/model"
)

func main() {
	a, err := app.New()
	if err != nil {
		log.Fatalf("Failed to create application: %v", err)
	}

	handler := http.NewServeMux()
	handler.HandleFunc("/enqueue", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Write([]byte("Not POST request"))
			return
		}

		if a.WorkerPool.IsClose {
			w.Write([]byte("The application is finished, you can no longer send tasks!"))
			return
		}

		var t model.Task
		var body []byte
		r.Body.Read(body)
		json.Unmarshal(body, &t)
		a.WorkerPool.SubmitTask(t)
	})

	handler.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	a.Server.Handler = handler

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		log.Println("Shutting down the application...")
		a.Shutdown()
		log.Println("Application shutdown complete")
	}()

	if err := a.Start(); err != nil {
		log.Fatalf("Failed to start application: %v", err)
	}
	log.Println("Server start")
}

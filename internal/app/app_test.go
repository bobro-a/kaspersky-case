package app

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"test-case/pkg/config"
	"test-case/pkg/model"
	"testing"
)

const (
	countTask    = 120
	countWorkers = 1
	maxRetries   = 1
)

func NewTestApp(t *testing.T) *App {
	cfg := &config.ConfigApp{
		CountWorkers: countWorkers, // Нам нужен хотя бы один воркер
	}
	cfgWorker := config.NewConfigWorker()
	workerPool, err := model.NewWorkerPool(cfgWorker, cfg.CountWorkers)
	if err != nil {
		t.Fatalf("Failed to create worker pool: %v", err)
	}

	// Здесь мы создаем приложение со всеми его зависимостями.
	handler := http.NewServeMux()

	app := &App{
		Server:     &http.Server{Handler: handler},
		WorkerPool: workerPool,
	}

	handler.HandleFunc("/enqueue", app.handleEnqueue)
	handler.HandleFunc("/healthz", app.handleHealthz)

	// Настраиваем обработчик
	app.Server.Handler = handler
	return app
}

func TestHealthz(t *testing.T) {
	app := NewTestApp(t)

	ts := httptest.NewServer(app.Server.Handler)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatalf("Failed to send GET request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code %d, but got %d", http.StatusOK, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	expectedBody := "OK"
	if string(body) != expectedBody {
		t.Errorf("Expected body to be %q, but got %q", expectedBody, string(body))
	}
}

func TestAddTasks(t *testing.T) {
	app := NewTestApp(t)
	ts := httptest.NewServer(app.Server.Handler)

	go app.WorkerPool.Start()
	//time.Sleep(10 * time.Second)

	wg := sync.WaitGroup{}
	wg.Add(countTask)
	for i := 0; i < countTask; i++ {
		go func(id int) {
			defer wg.Done()
			jsonBody := fmt.Sprintf(`{"id":"%d", "max_retries":%d}`, id, maxRetries)
			reqBody := bytes.NewBufferString(jsonBody)

			resp, err := http.Post(ts.URL+"/enqueue", "application/json", reqBody)
			if err != nil {
				t.Fatalf("Failed to send request: %v", err)
			}
			resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				t.Fatalf("Request failed with status %s: %s", resp.Status, string(body))
			}
		}(i)
	}
	wg.Wait()
	t.Log("all tasks have been submitted.")
	app.WorkerPool.Stop()
	t.Log("All tasks have been processed.")
}

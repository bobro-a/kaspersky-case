package app

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"test-case/pkg/config"
	"test-case/pkg/model"
)

type App struct {
	cfg        *config.ConfigApp
	Server     *http.Server
	WorkerPool *model.WorkerPool
	IsClose    bool
}

func New(cfg *config.ConfigApp) (*App, error) {
	handler := http.NewServeMux()
	cfgWorker := config.NewConfigWorker()
	worker, err := model.NewWorkerPool(cfgWorker, cfg.CountWorkers)
	if err != nil {
		return &App{}, err
	}

	a := &App{Server: &http.Server{
		Addr: cfg.Port,
	},
		WorkerPool: worker,
		cfg:        cfg}

	handler.HandleFunc("/enqueue", a.handleEnqueue)

	handler.HandleFunc("/healthz", a.handleHealthz)

	a.Server.Handler = handler

	return a, nil
}

func (a *App) Start() error {
	go a.WorkerPool.Start()
	return a.Server.ListenAndServe()
}

func (a *App) Shutdown() {
	a.IsClose = true
	a.Server.Close()
	a.WorkerPool.Stop()
}

func (a *App) handleEnqueue(w http.ResponseWriter, r *http.Request) {
	log.Println("handleEnqueue")
	if r.Method != http.MethodPost {
		http.Error(w, "Not POST request", http.StatusMethodNotAllowed)
		return
	}

	if a.IsClose {
		w.Write([]byte("The application is finished, you can no longer send tasks!"))
		return
	}

	var t model.Task
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Fault read body request", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()
	err = json.Unmarshal(body, &t)
	if err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}
	a.WorkerPool.SubmitTask(t)
}

func (a *App) handleHealthz(w http.ResponseWriter, r *http.Request) {
	log.Println("handleHealthz")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

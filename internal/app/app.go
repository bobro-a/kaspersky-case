package app

import (
	"net/http"
	"os"
	"strconv"
	"test-case/pkg/model"
)

type App struct {
	Server     *http.Server
	WorkerPool *model.WorkerPool
}

func New() (*App, error) {
	handler := http.NewServeMux()
	counterWorker, err := strconv.Atoi(os.Getenv("COUNT_WORKERS"))
	if err != nil {
		return &App{}, err
	}
	worker, err := model.NewWorkerPool(counterWorker)
	if err != nil {
		return &App{}, err
	}

	return &App{Server: &http.Server{
		Addr:    ":" + os.Getenv("PORT"),
		Handler: handler,
	},
		WorkerPool: worker}, nil
}

func (a *App) Start() error {
	return a.Server.ListenAndServe()
}

func (a *App) Shutdown() {
	a.WorkerPool.Stop()
	a.Server.Close()
}

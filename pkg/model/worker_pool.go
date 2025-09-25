package model

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
	"sync"
	"time"
)

type WorkerPool struct {
	counter int
	tasks   chan Task
	IsClose bool
}

func NewWorkerPool(counter int) (*WorkerPool, error) {
	queueSize, err := strconv.Atoi(os.Getenv("QUEUE_SIZE"))
	if err != nil {
		return nil, fmt.Errorf("fault create worker pool: %w", err)
	}
	return &WorkerPool{counter: counter, tasks: make(chan Task, queueSize)}, nil
}

func (w *WorkerPool) Start() {
	minExecTime, _ := strconv.Atoi(os.Getenv("MIN_EXEC_TIME"))
	maxExecTime, _ := strconv.Atoi(os.Getenv("MAX_EXEC_TIME"))

	wg := sync.WaitGroup{}
	wg.Add(w.counter)
	for i := 0; i < w.counter; i++ {
		//worker
		go func() {
			defer wg.Done()
			for task := range w.tasks {
				task.State = Running
				randomTime := rand.Intn(maxExecTime - minExecTime + 1)
				time.Sleep(time.Duration(int64(minExecTime+randomTime)) * time.Millisecond)

				if rand.Float64() <= 0.2 && task.Retries < task.MaxRetries {
					task.Retries++

					backoffTime := time.Duration(math.Pow(2, float64(task.Retries))) * time.Second
					jitter := time.Duration(rand.Float64() * float64(backoffTime))
					sleepTime := backoffTime + jitter
					task.State = Queued

					go func() {
						time.Sleep(sleepTime)
						w.tasks <- task
					}()
					continue
				}
				if task.Retries >= task.MaxRetries {
					task.State = Failed
				} else {
					task.State = Done
				}
			}
		}()
	}
	wg.Wait()
}

func (w *WorkerPool) Stop() {
	close(w.tasks)
	w.IsClose = true
}

func (w *WorkerPool) SubmitTask(t Task) {
	t.State = Queued
	w.tasks <- t
}

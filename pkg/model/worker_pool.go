package model

import (
	"log"
	"math"
	"math/rand"
	"sync"
	"test-case/pkg/config"
	"time"
)

type WorkerPool struct {
	cfg     *config.ConfigWorker
	counter int64
	tasks   chan Task
	wg      sync.WaitGroup
	wgTask  sync.WaitGroup
}

func NewWorkerPool(cfg *config.ConfigWorker, counter int64) (*WorkerPool, error) {
	return &WorkerPool{counter: counter, tasks: make(chan Task, cfg.QueueSize), cfg: cfg}, nil
}

func (w *WorkerPool) Start() {
	log.Println("WorkerPool Start")
	w.wg.Add(int(w.counter))
	for i := int64(0); i < w.counter; i++ {
		//worker
		go func() {
			defer w.wg.Done()
			for task := range w.tasks {
				task.State = Running
				randomTime := rand.Intn(int(w.cfg.MaxExecTime - w.cfg.MinExecTime + 1))
				time.Sleep(time.Duration(w.cfg.MinExecTime+int64(randomTime)) * time.Millisecond)

				if rand.Float64() <= 0.2 && task.Retries < task.MaxRetries {
					task.Retries++

					backoffTime := time.Duration(math.Pow(2, float64(task.Retries))) * time.Second
					jitter := time.Duration(rand.Float64() * float64(backoffTime))
					sleepTime := backoffTime + jitter
					task.State = Queued

					log.Printf("Task ID:%s Queued!", task.ID)

					w.wg.Add(1)
					go func() {
						defer w.wg.Done()
						time.Sleep(sleepTime)
						w.tasks <- task
					}()
					continue
				}
				if task.Retries >= task.MaxRetries {
					task.State = Failed
					log.Printf("Task ID:%s Failed!", task.ID)
				} else {
					task.State = Done
					log.Printf("Task ID:%s Done!", task.ID)
				}
				w.wgTask.Done()
			}
		}()
	}
}

func (w *WorkerPool) Stop() {
	w.wgTask.Wait()
	close(w.tasks)
	w.wg.Wait()
}

func (w *WorkerPool) SubmitTask(t Task) {
	log.Println("Add to worker pool task: ", t.ID)
	t.State = Queued
	w.tasks <- t
	w.wgTask.Add(1)
}

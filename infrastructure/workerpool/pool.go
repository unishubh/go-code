package workerpool

import (
	"context"

	"go-code/models/job"
)

var (
	jobs        = make(chan job.Job, maxQueueSize)
	workerQueue chan chan job.Job
)

func Start() {
	workerQueue = make(chan chan job.Job, maxWorkers)
	for w := range maxWorkers {
		worker := NewWorker(w, workerQueue)
		worker.Start()
	}

	go func() {
		for {
			select {
			case job := <-jobs:
				go func() {
					worker := <-workerQueue
					worker <- job
				}()
			}
		}
	}()
}

func AddTask(ctx context.Context, work job.Job) {
	jobs <- work
	return
}

package workerpool

import (
	"fmt"

	"go-code/models/job"
)

type Worker struct {
	ID          int
	WorkerQueue chan chan job.Job
	WorkQueue   chan job.Job
	Quit        chan bool
}

func NewWorker(id int, workerQueue chan chan job.Job) Worker {
	worker := Worker{
		ID:          id,
		WorkerQueue: workerQueue,
		WorkQueue:   make(chan job.Job),
		Quit:        make(chan bool),
	}
	return worker
}

func (w *Worker) Start() {
	go func() {
		for {
			w.WorkerQueue <- w.WorkQueue
			select {
			case work := <-w.WorkQueue:
				fmt.Println("doing Work", w.ID, work)
			case <-w.Quit:
				fmt.Println("closing channel")
			}
		}
	}()
}

func (w *Worker) Stop() {
	go func() {
		w.Quit <- true
	}()
}

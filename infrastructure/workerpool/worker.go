package workerpool

import (
	"context"
	"fmt"

	"go-code/models/job"
)

type Handler interface {
	Handle(ctx context.Context, j job.Job)
}
type Worker struct {
	ID          int
	WorkerQueue chan chan job.Job
	WorkQueue   chan job.Job
	Quit        chan bool
	Handler     Handler
}

func NewWorker(id int, workerQueue chan chan job.Job, handler Handler) Worker {
	worker := Worker{
		ID:          id,
		WorkerQueue: workerQueue,
		WorkQueue:   make(chan job.Job),
		Quit:        make(chan bool),
		Handler:     handler,
	}
	return worker
}

func (w *Worker) Start() {
	go func() {
		for {
			fmt.Println("starting worker ", w.ID)
			w.WorkerQueue <- w.WorkQueue
			select {
			case work := <-w.WorkQueue:
				w.Handler.Handle(context.Background(), work)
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

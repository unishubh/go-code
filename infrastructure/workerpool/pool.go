package workerpool

import (
	"context"
	"fmt"
	"net/http"

	"go-code/exceptions"
	"go-code/models/job"
)

// var (
// 	jobs        = make(chan job.Job, maxQueueSize)
// 	workerQueue chan chan job.Job
// )

type Pool struct {
	Jobs         chan job.Job
	WorkerQueue  chan chan job.Job
	MaxQueueSize int
	MaxWorkers   int
	Handler      Handler
}

func NewPool(maxQueueSize int, maxWorkers int) Pool {
	return Pool{
		Jobs:         make(chan job.Job, maxQueueSize),
		WorkerQueue:  make(chan chan job.Job, maxWorkers),
		MaxQueueSize: maxQueueSize,
		MaxWorkers:   maxWorkers,
	}
}

func (p *Pool) Start(handler Handler) {
	// workerQueue = make(chan chan job.Job, maxWorkers)
	p.Handler = handler
	for w := range p.MaxWorkers {
		worker := NewWorker(w, p.WorkerQueue, p.Handler)
		worker.Start()
	}

	go func() {
		workerQueue := p.WorkerQueue
		for job := range p.Jobs {
			worker := <-workerQueue
			worker <- job
		}
	}()
}

func (p *Pool) AddTask(ctx context.Context, work job.Job) error {
	fmt.Println("adding task")
	select {
	case p.Jobs <- work:
		return nil
	default:
		return exceptions.GenerateNewServerError(exceptions.QueueCapacityReache, nil, "queue at capacity", http.StatusTooManyRequests)
	}
}

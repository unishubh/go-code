package workerpool

import (
	"context"
	"go-code/exceptions"
	"go-code/mocks"
	"go-code/models/job"
	"net/http"
	"strconv"
	"sync"
	"testing"
	"time"

	"go.uber.org/mock/gomock"
)

func TestStart(t *testing.T) {
	const numJobs = 5

	ctrl := gomock.NewController(t)
	mockHandler := mocks.NewMockHandler(ctrl)

	var (
		wg   sync.WaitGroup
		seen = make(map[string]bool)
		mu   sync.Mutex
	)

	wg.Add(numJobs)

	mockHandler.EXPECT().Handle(gomock.Any(), gomock.Any()).Times(numJobs).Do(func(ctx context.Context, j job.Job) {
		defer wg.Done()
		mu.Lock()
		seen[j.JobID] = true
		mu.Unlock()
	})

	pool := NewPool(numJobs, 2)
	pool.Start(mockHandler)

	for i := range numJobs {

		err := pool.AddTask(context.Background(), job.Job{JobID: strconv.Itoa(i)})
		if err != nil {
			t.Fatalf("failed to add task %d: %v", i, err)
		}

	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for worker pool to finish jobs")
	}
	mu.Lock()
	defer mu.Unlock()
	for i := range numJobs {

		if seen[strconv.Itoa(i)] != true {
			t.Fatalf("Job %d not seen", i)
		}
	}

}

func TestPoolBackPressure(t *testing.T) {

	const numJobs = 1

	ctrl := gomock.NewController(t)
	mockHandler := mocks.NewMockHandler(ctrl)

	var (
		seen = make(map[string]bool)

		unblock                = make(chan struct{})
		workerStarted          = make(chan struct{}, 1)
		tooManyRequestsErrSeen bool
	)

	mockHandler.EXPECT().Handle(gomock.Any(), gomock.Any()).MinTimes(numJobs).Do(func(ctx context.Context, j job.Job) {
		select {
		case workerStarted <- struct{}{}:
		default:
		}

		select {
		case <-unblock:
		}

		seen[j.JobID] = true

	})
	defer close(unblock)
	pool := NewPool(numJobs, 1)
	pool.Start(mockHandler)
	pool.AddTask(context.Background(), job.Job{JobID: strconv.Itoa(0)})
	<-workerStarted
	for i := range numJobs + 2 {

		err := pool.AddTask(context.Background(), job.Job{JobID: strconv.Itoa(i)})
		if err != nil && err.(exceptions.ServerError).HttpCode == http.StatusTooManyRequests {
			tooManyRequestsErrSeen = true
		}

	}

	if !tooManyRequestsErrSeen {
		t.Fatalf("backpressure not working")
	}
}

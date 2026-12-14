package workerpool

import (
	"go-code/models/job"
)

var jobs = make(chan job.Job, maxQueueSize)

func Start() {

}

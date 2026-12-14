package worker

type Worker struct {
	ID int
	workerQueue chan chan jobs
	workQueue chan jobs
}


func NewWorker (id int, workerQueue chan chan jobs)(
	worker := Worker{
		ID : id,
		workerQueue: workerQueue,
		

	}
)


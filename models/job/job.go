package job

type JobType struct {
	AssignChauffer iota
}

type Job struct {
	JobType JobType
	JobID string
	JobData string
}
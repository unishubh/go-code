package job

type JobType int

const (
	AssignChauffer JobType = iota
)

type Job struct {
	JobType JobType
	JobID   string
	JobData string
}

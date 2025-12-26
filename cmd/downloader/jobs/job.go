package jobs

type jobstatus = int

const (
	JOB_STATUS_ACTIVE jobstatus = iota
	JOB_STATUS_COMPLETE
	JOB_STATUS_FAILED
)

var (
	JobStatusNames []string = []string{
		JOB_STATUS_ACTIVE:   "active",
		JOB_STATUS_COMPLETE: "complete",
		JOB_STATUS_FAILED:   "failed",
	}
	JobStatusValues map[string]jobstatus = map[string]jobstatus{
		JobStatusNames[JOB_STATUS_ACTIVE]:   JOB_STATUS_ACTIVE,
		JobStatusNames[JOB_STATUS_COMPLETE]: JOB_STATUS_COMPLETE,
		JobStatusNames[JOB_STATUS_FAILED]:   JOB_STATUS_FAILED,
	}
)

// Job: base interface for jobs
type Job interface {
	Name() string
	Do() error
	GetId() string
}

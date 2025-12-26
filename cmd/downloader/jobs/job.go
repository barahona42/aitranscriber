package jobs

type jobstatus = int

const (
	JOB_STATUS_NULL jobstatus = iota
	JOB_STATUS_ACTIVE
	JOB_STATUS_COMPLETE
	JOB_STATUS_FAILED
)

var (
	JobStatusNames []string = []string{
		JOB_STATUS_NULL:     "",
		JOB_STATUS_ACTIVE:   "active",
		JOB_STATUS_COMPLETE: "complete",
		JOB_STATUS_FAILED:   "failed",
	}
	JobStatusValues map[string]jobstatus = map[string]jobstatus{
		JobStatusNames[JOB_STATUS_NULL]:     JOB_STATUS_NULL,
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

type Options struct {
	downloadyoutubejobdir string
}

func (o *Options) SetDownloadYoutubeJobDir(dir string) {
	o.downloadyoutubejobdir = dir
}

func JobOptions() *Options {
	return new(Options)
}

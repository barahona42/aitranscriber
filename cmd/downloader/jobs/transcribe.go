package jobs

import "github.com/google/uuid"

type transcribefilejob struct {
	JobId string
	File  string

	opts Options
}

func (j *transcribefilejob) Name() string {
	return "TranscribeJob"
}

func (j *transcribefilejob) GetId() string {
	return j.JobId
}

func (j *transcribefilejob) Do() error {
	return nil
}

func NewTranscribeFileJob(filename string) *transcribefilejob {
	j := new(transcribefilejob)
	j.JobId = uuid.NewString()
	return j
}

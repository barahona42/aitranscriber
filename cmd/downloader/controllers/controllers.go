package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/barahona42/aitranscriber/cmd/downloader/jobs"
)

var (
	jobsqueue      chan jobs.Job = make(chan jobs.Job)    // queue for jobs
	shutdownsignal chan struct{} = make(chan struct{}, 1) // catches shutdown signal
	globaljobdb    jobs.Database = nil                    // global database for jobs
	globaljobopts  *jobs.Options = jobs.JobOptions()      // global options for jobs
)

func Initialize(jobsdbfile, ytdldir string) error {
	globaljobopts.SetDownloadYoutubeJobDir(ytdldir)
	slog.With("ytdldir", ytdldir).Info("global job options configured")
	db, err := jobs.NewFileDB(context.Background(), jobsdbfile)
	if err != nil {
		return fmt.Errorf("jobs db: %w", err)
	}
	globaljobdb = db
	go func() {
		<-shutdownsignal
		slog.Info("received shutdown signal. closing channels")
		close(jobsqueue)
	}()
	go func() {
		slog.With("jobsdb", jobsdbfile).Info("opened jobs database")
		slog.Info("jobs listener active")
		wg := new(sync.WaitGroup)
		for j := range jobsqueue {
			wg.Go(func() {
				slog.
					With("job_id", j.GetId()).
					Info("starting job")
				tstart := time.Now().In(time.UTC)
				if err := globaljobdb.CreateJob(context.TODO(), j); err != nil {
					slog.With("error", err).Error("could not create job")
					return
				}
				// TODO: set the context at time of job creation
				if err := j.Do(); err != nil {
					if closeerr := globaljobdb.CloseJob(context.TODO(), j, jobs.JOB_STATUS_FAILED); closeerr != nil {
						slog.With("error", closeerr).Error("failed to close job")
					}
					slog.
						With("job_id", j.GetId()).
						With("error", err).
						Error("error handler returned an error")
				} else {
					if closeerr := globaljobdb.CloseJob(context.TODO(), j, jobs.JOB_STATUS_COMPLETE); closeerr != nil {
						slog.With("error", closeerr).Error("failed to close job")
					}
					slog.
						With("job_id", j.GetId()).
						With("duration", time.Since(tstart).Truncate(time.Second).String()).
						Info("finished job")
				}
			})
		}
	}()
	return nil
}

// TODO: protobufs
type REQ_CreateJob struct {
	Url   string `json:"url"`
	JobId string `json:"job_id"`
}
type RESP_CreateJob struct {
	JobId  string   `json:"job_id,omitempty"`  // for single job creation
	JobIds []string `json:"job_ids,omitempty"` // for multiple job creations
	Status string   `json:"status,omitempty"`  // for job status name
}

type ytdl struct{}

func (ytdl) Get() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		jobid := r.PathValue("id")
		if len(jobid) == 0 {
			http.Error(w, "Job ID is required", http.StatusBadRequest)
			return
		}
		status, err := globaljobdb.GetJobStatus(context.TODO(), jobid)
		if err != nil {
			slog.With("error", err).Error("get job status failed")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		if status == jobs.JOB_STATUS_NULL {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}
		data, err := json.Marshal(RESP_CreateJob{JobId: jobid, Status: jobs.JobStatusNames[status]})
		if err != nil {
			slog.With("error", err).Error("marshal data failed")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write(data); err != nil {
			slog.With("error", err).Error("failed to write response data")
		}
	}
}

func (ytdl) Post() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req REQ_CreateJob
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		j := jobs.NewDownloadYoutubeJob(req.Url, globaljobdb, globaljobopts)
		data, err := json.Marshal(RESP_CreateJob{JobId: j.GetId()})
		if err != nil {
			slog.With("error", err).Error("marshal data failed")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		if _, err := w.Write(data); err != nil {
			slog.With("error", err).Error("failed to write response data")
		}
		go func() { jobsqueue <- j }()
	}
}

type transcribe_jobfiles struct{}

func (transcribe_jobfiles) Post() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: this validation should be refactored. it's repeated code
		jobid := r.PathValue("id")
		if len(jobid) == 0 {
			http.Error(w, "Job ID is required", http.StatusBadRequest)
			return
		}
		status, err := globaljobdb.GetJobStatus(context.TODO(), jobid)
		if err != nil {
			slog.With("error", err).Error("get job status failed")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		switch status {
		case jobs.JOB_STATUS_NULL:
			http.Error(w, "Not found", http.StatusBadRequest)
			return
		case jobs.JOB_STATUS_ACTIVE, jobs.JOB_STATUS_FAILED:
			http.Error(w, fmt.Sprintf("bad request status: '%s'", jobs.JobStatusNames[status]), http.StatusBadRequest)
			return
		}
		/*
			the job we'll create is all that matters to the client. then, inside the transcribe
			job, we'll pull the files and all that. we should require that at most one file is
			transcribed - at least for billing safety since we'll use AWS.
		*/
		jobfiles, err := globaljobdb.GetJobFiles(context.TODO(), jobid)
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		if len(jobfiles) == 0 {
			http.Error(w, "No files found", http.StatusNotFound)
			return
		}
		jobids := make([]string, len(jobfiles))
		for i := range jobfiles {
			j := jobs.NewTranscribeFileJob(jobfiles[i])
			jobids[i] = j.GetId()
			go func() { jobsqueue <- j }()
		}
		data, err := json.Marshal(RESP_CreateJob{JobIds: jobids})
		if err != nil {
			slog.With("error", err).Error("marshal data failed")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		if _, err := w.Write(data); err != nil {
			slog.With("error", err).Error("failed to write response data")
		}
	}
}

type transcribe struct{}

func (transcribe) jobfiles() transcribe_jobfiles {
	return transcribe_jobfiles{}
}

func Register(m *http.ServeMux) {
	m.HandleFunc("GET /ytdl/{id}", ytdl{}.Get())
	m.HandleFunc("POST /ytdl", ytdl{}.Post())
	m.HandleFunc("POST /transcribe/jobfiles/{id}", transcribe{}.jobfiles().Post())
}

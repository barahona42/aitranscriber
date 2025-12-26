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
type Request_ytdl struct {
	Url string `json:"url"`
}
type Response_ytdl struct {
	JobId  string `json:"job_id"`
	Status string `json:"status,omitempty"`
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
		data, err := json.Marshal(Response_ytdl{jobid, jobs.JobStatusNames[status]})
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
		var req Request_ytdl
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		j := jobs.NewDownloadYoutubeJob(req.Url, globaljobopts)
		data, err := json.Marshal(Response_ytdl{JobId: j.GetId()})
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

func Register(m *http.ServeMux) {
	m.HandleFunc("GET /ytdl/{id}", ytdl{}.Get())
	m.HandleFunc("POST /ytdl", ytdl{}.Post())
}

func Handler_transcribe(w http.ResponseWriter, r *http.Request) {

}

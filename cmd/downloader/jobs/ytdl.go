package jobs

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path"
)

type DownloadYoutubeJob struct {
	URL   string `json:"url"`
	JobID string `json:"job_id"`
}

func (j *DownloadYoutubeJob) Name() string {
	return "DownloadYoutubeJob"
}

func (j *DownloadYoutubeJob) GetId() string {
	return j.JobID
}

func (j *DownloadYoutubeJob) Do() error {
	b := md5.Sum([]byte(j.URL))
	// TODO: write to tempdir and remove file after some time
	// TODO: configurable file format (mp3, wav)
	// TODO: job results
	outfile := path.Join(os.TempDir(), "downloader", fmt.Sprintf("%s.mp3", hex.EncodeToString(b[:])))
	cmd := exec.Command("yt-dlp",
		"--no-playlist",
		"-o",
		outfile,
		"-x",
		"--audio-format",
		"mp3",
		j.URL)
	slog.With("outfile", outfile).Info("downloading youtube url")
	o, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("cmd error: %w", err)
	}
	slog.With("output", o).Info("finished job")
	return nil
}

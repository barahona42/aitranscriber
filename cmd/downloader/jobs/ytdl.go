package jobs

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path"

	"github.com/google/uuid"
)

type dlytjob struct {
	Url     string
	JobId   string
	filesdb JobFileDatabase

	opts Options
}

func (j *dlytjob) Name() string {
	return "DownloadYoutubeJob"
}

func (j *dlytjob) GetId() string {
	return j.JobId
}

func (j *dlytjob) Do() error {
	b := md5.Sum([]byte(j.Url))
	// TODO: write to tempdir and remove file after some time
	// TODO: configurable file format (mp3, wav)
	// TODO: smarter cmd output evaluation
	// TODO: filename needs to be stored somewhere
	outfile := path.Join(j.opts.downloadyoutubejobdir, fmt.Sprintf("%s.mp3", hex.EncodeToString(b[:])))
	cmd := exec.Command("yt-dlp",
		"--no-playlist",
		"-o",
		outfile,
		"-x",
		"--audio-format",
		"mp3",
		j.Url)
	slog.With("outfile", outfile).Info("downloading youtube url")
	o, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("cmd error: %w", err)
	}
	// store the file info
	if err := j.filesdb.StoreJobFiles(context.TODO(), j.GetId(), outfile); err != nil {
		return fmt.Errorf("store files: %w", err)
	}
	slog.With("output", o).Info("finished job")
	return nil
}

func NewDownloadYoutubeJob(url string, filesdb JobFileDatabase, opts *Options) *dlytjob {
	j := new(dlytjob)
	j.Url = url
	j.JobId = uuid.NewString()
	j.filesdb = filesdb
	j.opts = *opts
	if len(j.opts.downloadyoutubejobdir) == 0 {
		j.opts.downloadyoutubejobdir = path.Join(os.TempDir(), "ytdl")
	}
	return j
}

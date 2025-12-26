package main

import (
	"context"
	"os"
)

type Configuration struct {
	ServerAddress string
	ServerPort    string
	YtdlDir       string
	JobsDbFile    string
}

func (c *Configuration) Initialize(_ context.Context) error {
	c.ServerAddress = os.Getenv("SERVER_ADDRESS")
	c.ServerPort = os.Getenv("SERVER_PORT")
	c.YtdlDir = os.Getenv("YTDL_DIR")
	c.JobsDbFile = os.Getenv("JOBSDB_FILE")
	return nil
}

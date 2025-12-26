/*
this is a naive implementation because spinning up a full database is
going to require more planning.
this file defines interfaces that will be needed by clients when using jobs
externally
*/
package jobs

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"log/slog"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func truncatedutc(o time.Time) time.Time {
	return o.In(time.UTC).Truncate(time.Second)
}

type Database interface {
	CreateJob(context.Context, Job) error           // creates and activates a job
	CloseJob(context.Context, Job, jobstatus) error // closes a given job by setting its status
	Close(context.Context) error                    // closes the database
}

// TODO: looks like we could use a conn check-out/return pattern to
// support concurrency. might be able to use this across various tables
type filedb struct {
	filename string
	db       *sql.DB
}

// getconn: creates/checks out a connection from the pool.
// conn must be closed after usage. a cancel method may be provided
// to close the connection without having to return it
func (db *filedb) getconn(ctx context.Context) (*sql.Conn, error) {
	conn, err := db.db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("open conn: %w", err)
	}
	return conn, nil
}

func (db *filedb) CreateJob(ctx context.Context, j Job) error {
	conn, err := db.getconn(ctx)
	if err != nil {
		return fmt.Errorf("get conn: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			slog.With("error", err).Error("conn close failed")
		}
	}()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("transaction: %w", err)
	}
	_, err = tx.ExecContext(
		ctx,
		filedb_query_insert_job,
		j.GetId(),
		j.Name(),
		JOB_STATUS_ACTIVE,
		truncatedutc(time.Now()),
		truncatedutc(time.Now()))
	if err != nil {
		// TODO: not sure if this is actually necessary
		slog.With("error", tx.Rollback()).Warn("rolled back txn")
		return fmt.Errorf("exec: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func (db *filedb) CloseJob(ctx context.Context, j Job, status jobstatus) error {
	conn, err := db.getconn(ctx)
	if err != nil {
		return fmt.Errorf("get conn: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			slog.With("error", err).Error("conn close failed")
		}
	}()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("transaction: %w", err)
	}
	_, err = tx.ExecContext(
		ctx,
		filedb_query_close_job,
		status,
		truncatedutc(time.Now()),
		j.GetId())
	if err != nil {
		// TODO: not sure if this is actually necessary
		slog.With("error", tx.Rollback()).Warn("rolled back txn")
		return fmt.Errorf("exec: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func (db *filedb) Close(_ context.Context) error {
	if db.db == nil {
		return nil
	}
	if err := db.db.Close(); err != nil {
		return fmt.Errorf("close: %w", err)
	}
	return nil
}

func NewFileDB(ctx context.Context, file string) (Database, error) {
	db, err := sql.Open("sqlite3", file)
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}
	if _, err := db.ExecContext(ctx, filedb_query_create_jobs_table); err != nil {
		return nil, fmt.Errorf("create jobs table: %w", err)
	}
	return &filedb{db: db}, nil
}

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
	"errors"
	"fmt"
	"log/slog"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func truncatedutc(o time.Time) time.Time {
	return o.In(time.UTC).Truncate(time.Second)
}

// Job management
type JobDatabase interface {
	CreateJob(context.Context, Job) error           // creates and activates a job
	CloseJob(context.Context, Job, jobstatus) error // closes a given job by setting its status
	GetJobStatus(context.Context, string) (jobstatus, error)
}

// Job File management
type JobFileDatabase interface {
	GetJobFiles(context.Context, string) ([]string, error)
	StoreJobFiles(context.Context, string, ...string) error
}
type Database interface {
	JobDatabase
	JobFileDatabase
	Close(context.Context) error // closes the database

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

func (db *filedb) exec(ctx context.Context, op func(*sql.Tx) error) error {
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
	return op(tx)
}

func (db *filedb) GetJobStatus(ctx context.Context, jobid string) (jobstatus, error) {
	conn, err := db.getconn(ctx)
	if err != nil {
		return JOB_STATUS_NULL, fmt.Errorf("get conn: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			slog.With("error", err).Error("conn close failed")
		}
	}()
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return JOB_STATUS_NULL, fmt.Errorf("transaction: %w", err)
	}
	var status jobstatus
	err = tx.
		QueryRowContext(ctx, filedb_query_get_job_status, jobid).
		Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return JOB_STATUS_NULL, nil
	} else if err != nil {
		return JOB_STATUS_NULL, fmt.Errorf("scan: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return JOB_STATUS_NULL, fmt.Errorf("commit: %w", err)
	}
	return status, nil
}

func (db *filedb) CreateJob(ctx context.Context, j Job) error {
	return db.exec(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, filedb_query_insert_job, j.GetId(), j.Name(), JOB_STATUS_ACTIVE, truncatedutc(time.Now()), time.Time{})
		if err != nil {
			slog.With("error", tx.Rollback()).Warn("rolled back txn")
			return fmt.Errorf("exec: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit: %w", err)
		}
		return nil
	})
}

func (db *filedb) CloseJob(ctx context.Context, j Job, status jobstatus) error {
	return db.exec(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(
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
	})
}

func (db *filedb) StoreJobFiles(ctx context.Context, jobid string, filenames ...string) error {
	return db.exec(ctx, func(tx *sql.Tx) error {
		var errs error
		for i := range filenames {
			// TODO: query
			_, err := tx.ExecContext(ctx, filedb_query_store_job_file, filenames[i], jobid, truncatedutc(time.Now()))
			errs = errors.Join(errs, err)
		}
		if errs != nil {
			// TODO: not sure if this is actually necessary
			slog.With("error", tx.Rollback()).Warn("rolled back txn")
			return fmt.Errorf("exec: %w", errs)
		}
		if err := tx.Commit(); err != nil {
			slog.With("error", tx.Rollback()).Warn("rolled back txn")
			return fmt.Errorf("commit: %w", err)
		}
		return nil
	})
}

func (db *filedb) GetJobFiles(ctx context.Context, jobid string) ([]string, error) {
	conn, err := db.getconn(ctx)
	if err != nil {
		return nil, fmt.Errorf("get conn: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			slog.With("error", err).Error("conn close failed")
		}
	}()
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, fmt.Errorf("transaction: %w", err)
	}
	rows, err := tx.QueryContext(ctx, filedb_query_get_job_file, jobid)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()
	var filenames []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		filenames = append(filenames, v)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}
	return filenames, nil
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
	// TODO: use txn for this stuff
	if _, err := db.ExecContext(ctx, filedb_query_create_jobs_table); err != nil {
		return nil, fmt.Errorf("create jobs table: %w", err)
	}
	if _, err := db.ExecContext(ctx, filedb_query_create_jobfiles_table); err != nil {
		return nil, fmt.Errorf("create jobfiles table: %w", err)
	}
	return &filedb{db: db}, nil
}

package jobs_test

import (
	"context"
	"fmt"
	"path"
	"testing"

	"github.com/barahona42/aitranscriber/cmd/downloader/jobs"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type testjob struct{ id string }

func (j testjob) Name() string {
	return "testjob"
}
func (j testjob) Do() error {
	return nil
}
func (j testjob) GetId() string {
	return j.id
}
func TestNewFileDB(t *testing.T) {
	db, err := jobs.NewFileDB(context.TODO(), path.Join("testdata", "filedb.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(context.TODO()); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("create job dupe id", func(t *testing.T) {
		j := testjob{uuid.NewString()}
		assert.NoError(t, db.CreateJob(context.TODO(), j))
		assert.Error(t, db.CreateJob(context.TODO(), j))
	})
	for i := range 10 {
		t.Run(fmt.Sprintf("CreateJob%2d", i), func(t *testing.T) {
			j := testjob{uuid.NewString()}
			if err := db.CreateJob(context.TODO(), j); err != nil {
				t.Fatal(err)
			}
			if err := db.CloseJob(context.TODO(), j, jobs.JOB_STATUS_ACTIVE); err != nil {
				t.Fatal(err)
			}
			s, err := db.GetJobStatus(context.TODO(), j.GetId())
			assert.NoError(t, err)
			assert.NotEqual(t, jobs.JOB_STATUS_NULL, s)
		})
	}
	t.Run("JobFileDatabase", func(t *testing.T) {
		j := testjob{uuid.NewString()}
		if err := db.StoreJobFiles(context.TODO(), j.GetId(), "mock0.txt", "mock1.txt"); err != nil {
			t.Fatal(err)
		}
		jobfiles, err := db.GetJobFiles(context.TODO(), j.GetId())
		assert.NoError(t, err)
		assert.Len(t, jobfiles, 2)
	})
}

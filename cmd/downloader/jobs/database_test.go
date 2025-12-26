package jobs_test

import (
	"aitranscriber/cmd/downloader/jobs"
	"context"
	"fmt"
	"os"
	"testing"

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
	fh, err := os.CreateTemp(os.TempDir(), "*testfile.sql")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("created file: %s", fh.Name())
	t.Cleanup(func() {
		if err := os.Remove(fh.Name()); err != nil {
			t.Logf("remove tempfile: %s", err)
		}
	})
	db, err := jobs.NewFileDB(context.TODO(), fh.Name())
	if err != nil {
		t.Fatal(err)
	}
	t.Run("create job dupe id", func(t *testing.T) {
		j := testjob{"mock0"}
		assert.NoError(t, db.CreateJob(context.TODO(), j))
		assert.Error(t, db.CreateJob(context.TODO(), j))
	})
	for i := range 10 {
		t.Run(fmt.Sprintf("CreateJob%2d", i), func(t *testing.T) {
			j := testjob{fmt.Sprintf("mock_%2d", i)}
			if err := db.CreateJob(context.TODO(), j); err != nil {
				t.Fatal(err)
			}
		})
	}
	if err := db.Close(context.TODO()); err != nil {
		t.Fatal(err)
	}
}

package active_storage

import (
	"testing"
)

func TestDisk(t *testing.T) {
	svc, err := Disk(t.TempDir() + "/newdir")
	if err != nil {
		t.Fatal(err)
	}
	testService(t, svc)
}

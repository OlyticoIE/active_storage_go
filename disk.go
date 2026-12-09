package active_storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type disk struct{ root *os.Root }

var _ Service = disk{}

// Disk is a [Service] that stores files on disk at the given root path.
func Disk(root string) (disk, error) {
	err := os.MkdirAll(root, 0o755)
	if err != nil {
		return disk{}, fmt.Errorf("active_storage_go.Disk: %w", err)
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return disk{}, fmt.Errorf("active_storage_go.Disk: %w", err)
	}
	return disk{r}, nil
}

func (d disk) Create(ctx context.Context, key, ct string, r io.Reader) error {
	p, err := d.path(key)
	if err != nil {
		return fmt.Errorf("disk.Create: %w", err)
	}
	fp, err := d.root.Create(p)
	if err != nil {
		return fmt.Errorf("disk.Create: %w", err)
	}
	defer fp.Close()

	_, err = io.Copy(fp, r)
	if err != nil {
		return fmt.Errorf("disk.Create: %w", err)
	}
	return nil
}

func (d disk) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	p, err := d.path(key)
	if err != nil {
		return nil, fmt.Errorf("disk.Open: %w", err)
	}
	r, err := d.root.Open(p)
	if err != nil {
		return nil, fmt.Errorf("disk.Open: %w", err)
	}
	return r, nil
}

func (d disk) path(key string) (string, error) {
	dir := filepath.Join(key[:2], key[2:4])
	err := d.root.MkdirAll(dir, 0o755)
	return filepath.Join(dir, key), err
}

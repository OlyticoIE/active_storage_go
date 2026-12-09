package active_storage

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"time"
)

// Blob is a row in the active_storage_blobs table.
type Blob struct {
	as          ActiveStorage
	ID          int64
	Key         string
	Filename    string
	ContentType sql.Null[string]
	Metadata    sql.Null[[]byte]
	ByteSize    int64
	Checksum    sql.Null[string]
	CreatedAt   time.Time
	ServiceName string
}

func (b Blob) String() string {
	return fmt.Sprintf("<Blob %d: %q, %q, %d bytes>", b.ID, b.Filename, b.ContentType.V, b.ByteSize)
}

func (b Blob) Open(ctx context.Context) (io.ReadCloser, error) {
	fp, err := b.as.svc.Open(ctx, b.Key)
	if err != nil {
		return nil, fmt.Errorf("active_storage_go.Blob.Open(%d): %w", b.ID, err)
	}
	return fp, nil
}

func (b Blob) ReadAll(ctx context.Context) ([]byte, error) {
	fp, err := b.as.svc.Open(ctx, b.Key)
	if err != nil {
		return nil, fmt.Errorf("active_storage_go.Blob.ReadAll(%d): %w", b.ID, err)
	}
	defer fp.Close()
	data, err := io.ReadAll(fp)
	if err != nil {
		return nil, fmt.Errorf("active_storage_go.Blob.ReadAll(%d): %w", b.ID, err)
	}
	return data, nil
}

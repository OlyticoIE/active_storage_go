package active_storage

import (
	"context"
	"crypto/md5"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"

	"go.olytico.com/active_storage_go/internal/zio"
)

type Model struct {
	as          ActiveStorage
	model, name string
	id          int64
}

// Link an existing blob as an attachment, or just return the ID if this
// attachment already exists.
func (m Model) Link(ctx context.Context, blobID BlobID) (AttachmentID, error) {
	// DO NOTHING prevents RETURNING from doing anything, so use a no-op DO UPDATE.
	rows, err := m.as.db.QueryContext(ctx, `
		insert into active_storage_attachments (name, record_type, record_id, blob_id, created_at)
		values ($1, $2, $3, $4, $5)
		on conflict (record_type, record_id, name, blob_id) do update set name = excluded.name
		returning id
	`, m.name, m.model, m.id, blobID, timeNow())
	if err != nil {
		return 0, fmt.Errorf("active_storage_go.Link: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		return 0, fmt.Errorf("active_storage_go.Link: %w", sql.ErrNoRows)
	}
	var id AttachmentID
	if err := rows.Scan(&id); err != nil {
		return 0, fmt.Errorf("active_storage_go.Link: %w", sql.ErrNoRows)
	}
	return id, nil
}

// Append an attachment to this model instance.
func (m Model) Append(ctx context.Context, filename string, r io.Reader) (AttachmentID, BlobID, error) {
	ct := mime.TypeByExtension(filepath.Ext(filename))
	if ct == "" {
		var peek []byte
		var err error
		peek, r, err = peek512(r)
		if err != nil {
			return 0, 0, fmt.Errorf("active_storage_go.Append: %w", err)
		}
		ct = http.DetectContentType(peek)
	}

	key := uniqueSecureToken()
	hr := zio.HashReader(r, md5.New())
	err := m.as.svc.Create(ctx, key, ct, hr)
	if err != nil {
		return 0, 0, fmt.Errorf("active_storage_go.Append: %w", err)
	}

	// Use one query using WITH so we avoid having to use transactions, which
	// would complify the db interface and usage (especially to deal with nested
	// transactions).
	//
	// Note that SQLite doesn't support this, as the CTE can only contain SELECT
	// and not INSERT.
	rows, err := m.as.db.QueryContext(ctx, `
		with ins as (
			insert into active_storage_blobs
			(key, filename, content_type, metadata, byte_size, checksum, service_name, created_at)
			values ($1, $2, $3, $4, $5, $6, $7, $8)
			returning $9, $10, $11::bigint, id, $8
		)
		insert into active_storage_attachments (name, record_type, record_id, blob_id, created_at) select * from ins
		returning id, blob_id
	`,
		key, filename, ct, `{"identified": true}`, hr.Len(), base64.StdEncoding.EncodeToString(hr.Hash()), m.as.svcName, timeNow(),
		m.name, m.model, m.id,
	)
	if err != nil {
		return 0, 0, fmt.Errorf("active_storage_go.Append: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		return 0, 0, fmt.Errorf("active_storage_go.Append: %w", sql.ErrNoRows)
	}
	var (
		id     AttachmentID
		blobID BlobID
	)
	if err := rows.Scan(&id, &blobID); err != nil {
		return 0, 0, fmt.Errorf("active_storage_go.Append: %w", sql.ErrNoRows)
	}
	return id, blobID, nil
}

// List attachments.
func (m Model) List(ctx context.Context) ([]Blob, error) {
	rows, err := m.as.db.QueryContext(ctx, `
		select id, key, filename, content_type, byte_size, checksum, created_at, service_name from active_storage_blobs where id in (
			select blob_id from active_storage_attachments
			where record_type = $1 and record_id = $2 and name = $3
		)
	`, m.model, m.id, m.name)
	if err != nil {
		return nil, fmt.Errorf("active_storage_go.List: %w", err)
	}
	defer rows.Close()

	blobs := make([]Blob, 0, 4)
	for rows.Next() {
		var b Blob
		err := rows.Scan(&b.ID, &b.Key, &b.Filename, &b.ContentType, &b.ByteSize, &b.Checksum, &b.CreatedAt, &b.ServiceName)
		if err != nil {
			return nil, fmt.Errorf("active_storage_go.List: %w", err)
		}
		b.as = m.as
		blobs = append(blobs, b)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("active_storage_go.List: %w", err)
	}
	return blobs, nil
}

func peek512(r io.Reader) ([]byte, io.Reader, error) {
	buf := make([]byte, 512)
	n, err := r.Read(buf)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, nil, err
	}
	buf = buf[:n]
	return buf, zio.PeekReader(r, buf), nil
}

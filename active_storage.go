// Package active_storage stores files, compatible with Rails' [active_storage].
//
// [active_storage]: https://guides.rubyonrails.org/active_storage_overview.html
package active_storage

import (
	"context"
	"crypto/rand"
	"database/sql"
	_ "embed"
	"io"
	"math/big"
	"strings"
	"time"
)

type (
	db interface {
		ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
		QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	}

	// Service to persist files.
	Service interface {
		Create(ctx context.Context, key, contentType string, r io.Reader) error
		Open(ctx context.Context, key string) (io.ReadCloser, error)
	}

	ActiveStorage struct {
		svc     Service
		svcName string
		db      db
	}

	BlobID       int64
	AttachmentID int64
)

var (
	uniqueSecureToken = func() string {
		var (
			sel = "0123456789abcdefghijklmnopqrstuvwxyz"
			b   = make([]byte, 28)
			m   = big.NewInt(int64(len(sel)))
		)
		for i := range b {
			n, _ := rand.Int(rand.Reader, m) // rand.Read() never errors.
			b[i] = sel[n.Int64()]
		}
		return string(b)
	}

	timeNow = func() time.Time {
		return time.Now().UTC()
	}
)

// New creates a new [ActiveStorage] instance.
//
// Service name should match Rails' config/storage.yml.
func New(svc Service, svcName string, db db) ActiveStorage {
	return ActiveStorage{svc, svcName, db}
}

// AttachTo returns a Model instance to attach files to.
//
// For example this:
//
//	class User < ActiveRecord::Base
//	  has_one_attached  :avatar
//	  has_many_attached :photos
//	end
//
// Would be:
//
//	avatar := as.AttachTo("Image", 42, "avatar")
//	photos := as.AttachTo("Image", 42, "photos")
func (as ActiveStorage) AttachTo(model string, id int64, name string) Model {
	return Model{as: as, model: model, name: name, id: id}
}

//go:embed schema.sql
var schema string

// Schema returns SQL to create the active_storage_blobs and
// active_storage_attachments tables.
//
// It uses "create temp table [..]" if temp is trie, which may be more useful
// for tests.
func Schema(temp bool) string {
	if temp {
		return strings.ReplaceAll(schema, "create table", "create temp table")
	}
	return schema
}

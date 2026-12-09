package active_storage

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/lib/pq" // TODO: don't depend on pq for tests
	"go.olytico.com/active_storage_go/internal/ztest"
)

func testService(t *testing.T, svc Service) {
	var (
		db  = createDB(t)
		as  = New(svc, "test", db)
		ctx = context.Background()
		att = as.AttachTo("Image", 42, "avatar")
	)
	fixedToken(t)
	fixedNow(t)

	{ // Nothing yet: make sure List() works.
		blobs, err := att.List(ctx)
		if err != nil || len(blobs) != 0 {
			t.Fatalf("\nerr: %v\nblobs: %v", err, blobs)
		}
	}

	{ // Append a file.
		if attID, blobID, err := att.Append(ctx, "file.txt", strings.NewReader(`hello, world!`)); err != nil || attID != 1 || blobID != 1 {
			t.Fatalf("err=%v; attID=%v; blobID=%v", err, attID, blobID)
		}
		have := dumpDB(t, db, `select * from active_storage_blobs`) + "\n\n" + dumpDB(t, db, `select * from active_storage_attachments`)
		want := fmt.Sprintf(`
			id            1
			key           1-unique-secure-token
			filename      file.txt
			content_type  text/plain; charset=utf-8
			metadata      {"identified": true}
			byte_size     13
			checksum      Otu60XkfuuPskIiUxJY4cA==
			created_at    2000-01-01 00:00:00 +0000 +0000
			service_name  %[1]s

			id            1
			name          avatar
			record_type   Image
			record_id     42
			blob_id       1
			created_at    2000-01-01 00:00:00 +0000 +0000
		`, "test")
		if d := ztest.Diff(have, want, ztest.DiffNormalizeWhitespace); d != "" {
			t.Fatal(d)
		}

		blobs, err := att.List(ctx)
		if err != nil || len(blobs) != 1 {
			t.Fatalf("\nerr: %v\nblobs: %v", err, blobs)
		}

		fp, err := blobs[0].Open(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer fp.Close()
		read, err := io.ReadAll(fp)
		if err != nil {
			t.Fatal(err)
		}
		fp.Close()
		if !bytes.Equal(read, []byte("hello, world!")) {
			t.Fatal(string(read))
		}
		want = `[<Blob 1: "file.txt", "text/plain; charset=utf-8", 13 bytes>]`
		if fmt.Sprintf("%v", blobs) != want {
			t.Fatalf("%v", blobs)
		}
	}

	{ // And Append another
		if attID, blobID, err := att.Append(ctx, "file.json", strings.NewReader(`{"foo": "bar"}`)); err != nil || attID != 2 || blobID != 2 {
			t.Fatalf("err=%v; attID=%v; blobID=%v", err, attID, blobID)
		}
		have := dumpDB(t, db, `select * from active_storage_blobs`) + "\n\n" + dumpDB(t, db, `select * from active_storage_attachments`)
		want := fmt.Sprintf(`
			id            1
			key           1-unique-secure-token
			filename      file.txt
			content_type  text/plain; charset=utf-8
			metadata      {"identified": true}
			byte_size     13
			checksum      Otu60XkfuuPskIiUxJY4cA==
			created_at    2000-01-01 00:00:00 +0000 +0000
			service_name  %[1]s
			id            2
			key           2-unique-secure-token
			filename      file.json
			content_type  application/json
			metadata      {"identified": true}
			byte_size     14
			checksum      lCMsW4/JJy9vc6HjbraPzw==
			created_at    2000-01-01 00:00:00 +0000 +0000
			service_name  %[1]s

			id            1
			name          avatar
			record_type   Image
			record_id     42
			blob_id       1
			created_at    2000-01-01 00:00:00 +0000 +0000
			id            2
			name          avatar
			record_type   Image
			record_id     42
			blob_id       2
			created_at    2000-01-01 00:00:00 +0000 +0000
		`, "test")
		if d := ztest.Diff(have, want, ztest.DiffNormalizeWhitespace); d != "" {
			t.Fatal(d)
		}

		blobs, err := att.List(ctx)
		if err != nil || len(blobs) != 2 {
			t.Fatalf("\nerr: %v\nblobs: %v", err, blobs)
		}
		read1, err := blobs[0].ReadAll(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(read1, []byte("hello, world!")) {
			t.Fatal(string(read1))
		}
		read2, err := blobs[1].ReadAll(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(read2, []byte(`{"foo": "bar"}`)) {
			t.Fatal(string(read2))
		}

		want = `[<Blob 1: "file.txt", "text/plain; charset=utf-8", 13 bytes> <Blob 2: "file.json", "application/json", 14 bytes>]`
		if fmt.Sprintf("%v", blobs) != want {
			t.Fatalf("%v", blobs)
		}
	}
}

func TestDetectPeek(t *testing.T) {
	svc, err := Disk(t.TempDir() + "/newdir")
	if err != nil {
		t.Fatal(err)
	}
	var (
		db  = createDB(t)
		as  = New(svc, "test", db)
		ctx = context.Background()
		att = as.AttachTo("Image", 42, "avatar")
	)

	if attID, blobID, err := att.Append(ctx, "file", strings.NewReader(`hello, world!`)); err != nil || attID != 1 || blobID != 1 {
		t.Fatalf("err=%v; attID=%v; blobID=%v", err, attID, blobID)
	}

	have := dumpDB(t, db, `select id, content_type from active_storage_blobs`)
	want := `
		id            1
		content_type  text/plain; charset=utf-8
	`
	if d := ztest.Diff(have, want, ztest.DiffNormalizeWhitespace); d != "" {
		t.Fatal(d)
	}
}

func fixedToken(t *testing.T) {
	old := uniqueSecureToken
	t.Cleanup(func() { uniqueSecureToken = old })
	var i int
	uniqueSecureToken = func() string { i++; return strconv.Itoa(i) + "-unique-secure-token" }
}

func fixedNow(t *testing.T) {
	old := timeNow
	t.Cleanup(func() { timeNow = old })
	timeNow = func() time.Time { return time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC) }
}

func dumpDB(t *testing.T, db *sql.DB, q string) string {
	rows, err := db.Query(q)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	cols, err := rows.ColumnTypes()
	if err != nil {
		t.Fatal(err)
	}

	row, ptr := make([]any, len(cols)), make([]any, len(cols))
	for i := range row {
		ptr[i] = &row[i]
	}

	b := new(strings.Builder)
	var i int
	for rows.Next() {
		if i > 0 {
			b.WriteByte('\n')
		}
		err := rows.Scan(ptr...)
		if err != nil {
			t.Fatal(err)
		}
		for j, r := range row {
			if j > 0 {
				b.WriteByte('\n')
			}
			fmt.Fprintf(b, "%-12s  %v", cols[j].Name(), r)
		}
		i++
	}
	if rows.Err() != nil {
		t.Fatal(rows.Err())
	}
	return b.String()
}

func init() {
	set := func(k, v string) {
		if _, ok := os.LookupEnv(k); !ok {
			os.Setenv(k, v)
		}
	}
	set("PGHOST", "localhost")
	set("PGPORT", "5432")
	set("PGDATABASE", "asgo")
	set("PGUSER", "asgo")
	set("PGPASSWORD", "asgo")
	set("PGSSLMODE", "disable")
}

func createDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("postgres", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	_, err = db.Exec(Schema(true))
	if err != nil {
		t.Fatalf("createDB: %s", err)
	}
	return db
}

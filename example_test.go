package active_storage_test

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	active_storage "go.olytico.com/active_storage_go"
)

func Example() {
	// Connect to database and create schema.
	db, err := sql.Open("postgres", "")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	_, err = db.Exec(active_storage.Schema(true))
	if err != nil {
		panic(err)
	}

	// Create ActiveStorage instance.
	var (
		dev     = true // dev or testing: use /tmp isntead of s3.
		svcname string // service name, should match Rails' config/storage.yml
		svc     active_storage.Service
	)
	if dev {
		svc, err = active_storage.Disk("/tmp/as_test")
		svcname = "disk"
	} else {
		svc, err = active_storage.S3("eu-west-1", "bucket", "endpoint")
		svcname = "aws"
	}
	if err != nil {
		panic(err)
	}
	as := active_storage.New(svc, svcname, db)

	// Define attachment, matches the ActiveRecord model:
	//
	//   class Import < ActiveRecord::Base
	//     has_many_attached :csv_files
	//   end
	files := as.AttachTo("Import", 42, "csv_files")

	// Add two files to Import 42.
	_, _, err = files.Append(context.Background(), "one.csv", strings.NewReader("col1,col2\nabc,def\n"))
	if err != nil {
		panic(err)
	}
	_, _, err = files.Append(context.Background(), "two.csv", strings.NewReader("col1,col2\nzxc,asd\n"))
	if err != nil {
		panic(err)
	}

	// Fetch/list files.
	list, err := files.List(context.Background())
	if err != nil {
		panic(err)
	}
	for _, b := range list {
		d, err := b.ReadAll(context.Background())
		if err != nil {
			panic(err)
		}
		fmt.Printf("%s → %q\n", b, string(d))
	}

	// Output:
	// <Blob 1: "one.csv", "text/csv; charset=utf-8", 18 bytes> → "col1,col2\nabc,def\n"
	// <Blob 2: "two.csv", "text/csv; charset=utf-8", 18 bytes> → "col1,col2\nzxc,asd\n"
}

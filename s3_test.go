package active_storage

import (
	"encoding/base64"
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestS3(t *testing.T) {
	writeObj := func(w http.ResponseWriter, s string) {
		h := crc32.NewIEEE()
		h.Write([]byte(s))
		w.Header().Set("X-Amz-Checksum-Crc32", base64.StdEncoding.EncodeToString(h.Sum(nil)))
		w.Header().Set("X-Amz-Checksum-Type", "FULL_OBJECT")
		w.Write([]byte(s))
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Bucket name is in the host, e.g. "sonyc.s3.eu-west-1.amazonaws.com".
		// We assume this is correct here.
		switch route := r.Method + " " + r.URL.String(); route {
		default:
			t.Errorf("unknown url: %q", route)

		// HeadBucket
		case "HEAD /":

		// PutObject
		case "PUT /1-unique-secure-token?x-id=PutObject", "PUT /2-unique-secure-token?x-id=PutObject":

		// NewObjectExistsWaiter
		case "HEAD /1-unique-secure-token", "HEAD /2-unique-secure-token":

		// GetObject
		case "GET /1-unique-secure-token?x-id=GetObject":
			writeObj(w, `hello, world!`)
		case "GET /2-unique-secure-token?x-id=GetObject":
			writeObj(w, `{"foo": "bar"}`)
		}
	}))
	t.Cleanup(srv.Close)

	// Prevent config.LoadDefaultConfig() from erroring out.
	t.Setenv("AWS_ACCESS_KEY_ID", "a")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "bos")

	svc, err := S3("eu-west-1", "sonyc", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	testService(t, svc)
}

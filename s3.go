// TODO: can use their API directly without s3 package bonanza.
//
// https://docs.aws.amazon.com/AmazonS3/latest/API/API_PutObject.html
// https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObject.html

package active_storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	s3pkg "github.com/aws/aws-sdk-go-v2/service/s3"
	smithyendpoints "github.com/aws/smithy-go/endpoints"
)

type s3 struct {
	c      *s3pkg.Client
	bucket string
}

var _ Service = s3{}

type s3endpoint struct{ url url.URL }

func (e s3endpoint) ResolveEndpoint(ctx context.Context, params s3pkg.EndpointParameters) (smithyendpoints.Endpoint, error) {
	return smithyendpoints.Endpoint{URI: e.url}, nil
}

// S3 stores files on Amazon S3 or a compatible service.
func S3(region, bucket, endpoint string) (s3, error) {
	cfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion(region))
	if err != nil {
		return s3{}, fmt.Errorf("active_storage_go.S3: %w", err)
	}

	var opts []func(*s3pkg.Options)
	if endpoint != "" {
		u, err := url.Parse(endpoint)
		if err != nil {
			return s3{}, fmt.Errorf("active_storage_go.S3: %w", err)
		}
		opts = append(opts, s3pkg.WithEndpointResolverV2(s3endpoint{*u}))
	}
	//cfg.HTTPClient = &http.Client{Transport: transport.Log(http.DefaultTransport, os.Stderr, transport.LogAll)}

	c := s3pkg.NewFromConfig(cfg, opts...)
	_, err = c.HeadBucket(context.Background(), &s3pkg.HeadBucketInput{
		Bucket: new(bucket),
	})
	if err != nil {
		return s3{}, fmt.Errorf("active_storage_go.S3: %w", err)
	}

	return s3{c, bucket}, nil
}

func (f s3) Create(ctx context.Context, key, ct string, r io.Reader) error {
	// We need to do this or the s3 package will just silently not read it and
	// create an empty object. See Request.SetStream() in
	// github.com/aws/smithy-go/transport/http/request.go: if Body doesn't
	// implement io.Seeker it tries to get the length from a Len() method (and
	// io.Seeker, again) and if that fails it just silently sets the Body to
	// nil.
	//
	// Manually setting Content-Length doesn't work either because Body is
	// already reset to nil. Sigh.
	dumbAPI, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("s3.Create: %w", err)
	}

	_, err = f.c.PutObject(ctx, &s3pkg.PutObjectInput{
		Bucket:      new(f.bucket),
		Key:         new(key),
		Body:        bytes.NewReader(dumbAPI),
		ContentType: new(ct),
	})
	if err != nil {
		return fmt.Errorf("s3.Create: %w", err)
	}
	err = s3pkg.NewObjectExistsWaiter(f.c).Wait(ctx, &s3pkg.HeadObjectInput{
		Bucket: new(f.bucket),
		Key:    new(key),
	}, time.Minute)
	if err != nil {
		return fmt.Errorf("s3.Create: %w", err)
	}
	return nil
}

func (f s3) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	fp, err := f.c.GetObject(ctx, &s3pkg.GetObjectInput{
		Bucket: new(f.bucket),
		Key:    new(key),
	})
	if err != nil {
		return nil, fmt.Errorf("s3.Open: %w", err)
	}
	return fp.Body, nil
}

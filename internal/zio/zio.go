// Copy from https://github.com/arp242/zstd/tree/main/zio

package zio

import (
	"hash"
	"io"
)

// PeekReader returns a reader that first returns data from peeked, before
// reading from the reader r.
//
// This is useful in cases where you want to "peek" a bit data from a reader
// that doesn't support seeking to determine if the compression or file format.
func PeekReader(r io.Reader, peeked []byte) io.ReadCloser {
	return &peekReader{r, peeked}
}

type peekReader struct {
	r      io.Reader
	peeked []byte
}

func (r *peekReader) Read(d []byte) (int, error) {
	if len(r.peeked) == 0 {
		return r.r.Read(d)
	}

	n := copy(d, r.peeked)
	r.peeked = r.peeked[n:]
	if len(r.peeked) > 0 {
		return n, nil
	}
	r.peeked = nil

	n2, err := r.r.Read(d[n:])
	return n + n2, err
}

// Close the underlying reader if it implements a Close method.
func (r *peekReader) Close() error {
	if c, ok := r.r.(io.Closer); ok {
		return c.Close()
	}
	return nil
}

type hashReader struct {
	r io.Reader
	h hash.Hash
	l int
}

// HashReader writes to the hash for all data it reads.
func HashReader(r io.Reader, h hash.Hash) *hashReader {
	return &hashReader{r, h, 0}
}

// Read the underlying reader and write to the hash.
func (r *hashReader) Read(b []byte) (int, error) {
	n, err := r.r.Read(b)
	r.h.Write(b[:n])
	r.l += n
	return n, err
}

// Close the underlying reader if it implements a Close method.
func (r *hashReader) Close() error {
	if c, ok := r.r.(io.Closer); ok {
		return c.Close()
	}
	return nil
}

// Hash sums the hash.
func (r *hashReader) Hash() []byte { return r.h.Sum(nil) }

// Len gets the total number of bytes read thus far.
func (r *hashReader) Len() int { return r.l }

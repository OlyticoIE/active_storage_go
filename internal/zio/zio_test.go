// Copy from https://github.com/arp242/zstd/tree/main/zio

package zio

import (
	"crypto/sha1"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
)

var (
	_ io.Reader = &peekReader{}
	_ io.Closer = &peekReader{}
	_ io.Closer = &testClose{}
)

type testReadCloser struct {
	io.Reader
	closed bool
}

func (t *testReadCloser) Close() error { t.closed = true; return nil }

type testClose struct {
	io.Reader
	didClose bool
}

func (tc *testClose) Close() error { tc.didClose = true; return nil }

func TestPeekReader(t *testing.T) {
	t.Run("read from both", func(t *testing.T) {
		r := PeekReader(strings.NewReader("hello"), []byte("abc"))
		buf := make([]byte, 10)
		n, err := r.Read(buf)
		if err != nil {
			t.Fatal(err)
		}
		if n != 8 {
			t.Error(n)
		}
		if h := string(buf); h != "abchello\x00\x00" {
			t.Errorf("%q", h)
		}

		buf = make([]byte, 10)
		n, err = r.Read(buf)
		if n != 0 {
			t.Error(n, string(buf))
		}
		if !errors.Is(err, io.EOF) {
			t.Fatal(err)
		}
	})

	t.Run("multiple reads from peeked", func(t *testing.T) {
		r := PeekReader(strings.NewReader("de"), []byte("abc"))
		for i := range 5 {
			buf := make([]byte, 1)
			n, err := r.Read(buf)
			if err != nil {
				t.Fatal(err)
			}
			if n != 1 {
				t.Error(n)
			}
			want := ""
			switch i {
			case 0:
				want = "a"
			case 1:
				want = "b"
			case 2:
				want = "c"
			case 3:
				want = "d"
			case 4:
				want = "e"
			}
			if h := string(buf); h != want {
				t.Error(h)
			}
		}

		buf := make([]byte, 10)
		n, err := r.Read(buf)
		if n != 0 {
			t.Error(n, string(buf))
		}
		if !errors.Is(err, io.EOF) {
			t.Fatal(err)
		}
	})

	t.Run("empty peeked", func(t *testing.T) {
		r := PeekReader(strings.NewReader("hello"), nil)
		buf := make([]byte, 10)
		n, err := r.Read(buf)
		if err != nil {
			t.Fatal(err)
		}
		if n != 5 {
			t.Error(n)
		}
		if h := string(buf[:n]); h != "hello" {
			t.Error(h)
		}
	})

	t.Run("close", func(t *testing.T) {
		tc := &testClose{Reader: strings.NewReader("hello")}
		r := PeekReader(tc, nil)
		err := r.Close()
		if err != nil {
			t.Fatal(err)
		}
		if !tc.didClose {
			t.Error("!tc.didClose")
		}
	})
}

func TestHashReader(t *testing.T) {
	closer := &testReadCloser{strings.NewReader("abab"), false}
	r := HashReader(closer, sha1.New())

	var have []string
	have = append(have, fmt.Sprintf("%x %d", r.Hash(), r.Len()))
	r.Read(make([]byte, 1))
	have = append(have, fmt.Sprintf("%x %d", r.Hash(), r.Len()))
	r.Read(make([]byte, 1))
	have = append(have, fmt.Sprintf("%x %d", r.Hash(), r.Len()))
	if r.Close(); !closer.closed {
		t.Fatal("not closed")
	}

	closer = &testReadCloser{strings.NewReader("abab"), false}
	r = HashReader(closer, sha256.New())
	have = append(have, fmt.Sprintf("%x %d", r.Hash(), r.Len()))
	r.Read(make([]byte, 1))
	have = append(have, fmt.Sprintf("%x %d", r.Hash(), r.Len()))
	r.Read(make([]byte, 1))
	have = append(have, fmt.Sprintf("%x %d", r.Hash(), r.Len()))
	if r.Close(); !closer.closed {
		t.Fatal("not closed")
	}

	want := []string{
		"da39a3ee5e6b4b0d3255bfef95601890afd80709 0",
		"86f7e437faa5a7fce15d1ddcb9eaeaea377667b8 1",
		"da23614e02469a0d7c7bd1bdab5c9c474b1904dc 2",
		"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 0",
		"ca978112ca1bbdcafac231b39a23dc4da786eff8147c4e72b9807785afee48bb 1",
		"fb8e20fc2e4c3f248c60c39bd652f3c1347298bb977b8b4d5903b85055620603 2",
	}
	if !reflect.DeepEqual(have, want) {
		t.Errorf("\nhave: %#v\nwant: %#v", have, want)
	}
}

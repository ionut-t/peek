package input

import (
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func TestCollectEndedInput(t *testing.T) {
	data, ended, err := collect(readChunks(strings.NewReader("a\nb\n")), time.Second)
	if err != nil || !ended || string(data) != "a\nb\n" {
		t.Fatalf("collect = %q, %v, %v; want all input, ended", data, ended, err)
	}
}

func TestCollectOpenInput(t *testing.T) {
	r, w := io.Pipe()
	defer func() { _ = r.Close() }()

	ch := readChunks(r)

	go func() { _, _ = w.Write([]byte("first\n")) }()

	data, ended, err := collect(ch, 100*time.Millisecond)
	if err != nil || ended || string(data) != "first\n" {
		t.Fatalf("collect = %q, %v, %v; want what arrived, not ended", data, ended, err)
	}
}

func TestCollectReadError(t *testing.T) {
	boom := errors.New("boom")

	_, ended, err := collect(readChunks(io.MultiReader(strings.NewReader("x"), errReader{boom})), time.Second)
	if !ended || !errors.Is(err, boom) {
		t.Fatalf("collect = %v, %v; want ended with %v", ended, err, boom)
	}
}

type errReader struct{ err error }

func (r errReader) Read([]byte) (int, error) { return 0, r.err }

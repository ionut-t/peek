package save

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWrite(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{name: "adds a final newline", content: "a\nb", want: "a\nb\n"},
		{name: "keeps an existing final newline", content: "a\nb\n", want: "a\nb\n"},
		{name: "empty buffer stays empty", content: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "out.txt")

			n, err := Write(path, tt.content)
			if err != nil {
				t.Fatalf("Write: %v", err)
			}

			if got := readFile(t, path); got != tt.want {
				t.Errorf("file = %q, want %q", got, tt.want)
			}

			if n != len(tt.want) {
				t.Errorf("n = %d, want %d", n, len(tt.want))
			}
		})
	}
}

func TestWriteNoFileName(t *testing.T) {
	if _, err := Write("", "x"); !errors.Is(err, ErrNoFileName) {
		t.Fatalf("err = %v, want %v", err, ErrNoFileName)
	}
}

func TestWriteExpandsHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if _, err := Write("~/out.txt", "x"); err != nil {
		t.Fatalf("Write: %v", err)
	}

	if got := readFile(t, filepath.Join(home, "out.txt")); got != "x\n" {
		t.Errorf("file = %q, want %q", got, "x\n")
	}
}

func TestWriteMissingDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "out.txt")

	if _, err := Write(path, "x"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("err = %v, want %v", err, os.ErrNotExist)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	return string(data)
}

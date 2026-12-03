package input

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPathRegularFile(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir()) // macOS: /var → /private/var
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "test.json")
	if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	got := Path(f)
	if got == "" {
		t.Skip("Path is not supported on this OS")
	}

	if got != path {
		t.Errorf("Path = %q, want %q", got, path)
	}
}

func TestPathNotAFile(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close(); _ = w.Close() }()

	if got := Path(r); got != "" {
		t.Errorf("pipe: Path = %q, want empty", got)
	}

	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = null.Close() }()

	if got := Path(null); got != "" {
		t.Errorf("%s: Path = %q, want empty", os.DevNull, got)
	}
}

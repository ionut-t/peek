// Package save writes the buffer for `:w`, the way Vim does.
package save

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// ErrNoFileName is returned for a bare `:w`: piped input has no file name.
var ErrNoFileName = errors.New("E32: No file name")

// WithFinalNewline ends non-empty content with a newline.
func WithFinalNewline(content string) string {
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}

	return content
}

// Write writes content to name, expanding a leading "~/", and
// returns the number of bytes written. Like Vim, the last line always
// ends with a newline.
func Write(name, content string) (int, error) {
	if name == "" {
		return 0, ErrNoFileName
	}

	path := name
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return 0, err
		}

		path = filepath.Join(home, path[2:])
	}

	content = WithFinalNewline(content)

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return 0, err
	}

	return len(content), nil
}

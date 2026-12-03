package input

import "os"

// IsRegular reports whether f is a regular file, not a pipe or a device.
func IsRegular(f *os.File) bool {
	info, err := f.Stat()

	return err == nil && info.Mode().IsRegular()
}

//go:build !darwin && !linux

package input

import "os"

// Path can't find the file behind a descriptor on this OS, so it always
// returns "" and language detection falls back to the content.
func Path(*os.File) string { return "" }

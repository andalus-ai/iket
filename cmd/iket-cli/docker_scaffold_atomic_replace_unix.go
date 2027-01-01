//go:build !windows

package main

import "os"

// replaceScaffoldFile uses the platform rename primitive. On Unix, rename
// atomically replaces an existing non-directory destination on the same
// filesystem.
func replaceScaffoldFile(source, destination string) error {
	return os.Rename(source, destination)
}

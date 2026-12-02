package main

import (
	"os"
	"path/filepath"
)

// outputMode is 0644, not CreateTemp's 0600: dpkg's own records are
// readable by every user, and a forwarder need not run as root to read them.
const outputMode = 0o644

// writeOutput writes data to stdout, or to the file at path when one is
// given.
func writeOutput(path string, data []byte) error {
	if path == "" {
		_, err := os.Stdout.Write(data)
		return err
	}
	return replaceFile(path, data)
}

// replaceFile replaces the file at path in one rename, so that a reader sees
// the previous run or this one, never a file half written. On failure the
// file is left as it was.
func replaceFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	// In the same directory, not os.TempDir: a rename is atomic only within
	// one filesystem. A leading dot: a file left by a killed run does not
	// match the *.jsonl a forwarder reads.
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	err = fillFile(tmp, data)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	return syncDir(dir)
}

func fillFile(f *os.File, data []byte) error {
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Chmod(outputMode); err != nil {
		return err
	}
	// Synced before the rename, not after: a crash in between could leave
	// the name pointing at an empty file.
	return f.Sync()
}

// syncDir makes the rename itself survive a crash.
func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

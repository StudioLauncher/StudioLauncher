// Package jsonfile reads and writes JSON documents atomically.
//
// State files are rewritten frequently (for example after every launch). A
// crash or power loss in the middle of a plain os.WriteFile would leave a
// truncated file and lose the user's profiles. Write therefore stores the
// document in a temporary file in the same directory, flushes it to disk and
// renames it over the target, which is atomic on NTFS and POSIX file systems.
package jsonfile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Read decodes the JSON document at path into v. A missing file is reported
// with an error that matches fs.ErrNotExist.
func Read(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}

// ReadOptional behaves like Read but treats a missing file as success and
// leaves v untouched.
func ReadOptional(path string, v any) error {
	err := Read(path, v)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// Write encodes v as indented JSON and replaces the file at path atomically.
func Write(path string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	return WriteBytes(path, buf.Bytes())
}

// WriteBytes replaces the file at path atomically with data.
func WriteBytes(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		cleanup()
		return err
	}
	return nil
}

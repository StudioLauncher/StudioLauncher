// Package backup creates and restores full backups of a StudioLauncher data
// folder: the regular user's launch profiles, OBS profiles, scene
// collections, assets, the launcher settings and, optionally, the
// downloaded OBS versions and plugins.
//
// # File layout
//
// A backup file consists of up to three parts:
//
//	[launcher executable] [payload] [trailer]
//
// The payload is a ZIP archive, optionally encrypted with a password in the
// age format (scrypt recipient). The trailer is a fixed 64 byte record at
// the very end of the file:
//
//	offset  size  content
//	0       8     magic "SLBACKUP"
//	8       4     trailer version (1), little endian
//	12      4     flags (bit 0: payload is encrypted)
//	16      8     payload offset from the start of the file
//	24      8     payload length
//	32      32    SHA-256 of the payload
//
// With a launcher executable in front the file is self-extracting: started
// as a program, the launcher finds the trailer in its own file and offers
// the restore. Operating systems ignore data appended to executables, so the
// file still runs. Without the executable (".slbackup") the payload starts
// at offset 0 and the file is restored through the import function of any
// launcher, including one on another operating system.
//
// The checksum in the trailer detects damaged or truncated files before
// anything is written; age additionally authenticates encrypted payloads.
package backup

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	trailerMagic   = "SLBACKUP"
	trailerVersion = 1
	trailerSize    = 64

	flagEncrypted = 1 << 0
)

// ErrNoBackup is returned for files without backup trailer.
var ErrNoBackup = errors.New("the file is not a StudioLauncher backup")

// ErrDamaged is returned when the payload does not match its checksum.
var ErrDamaged = errors.New("the backup file is damaged or incomplete")

// Info describes the container of a backup file.
type Info struct {
	Encrypted bool
	// Offset and Length locate the payload. Offset > 0 means that a
	// launcher executable precedes it (self-extracting backup).
	Offset int64
	Length int64
	Sum    [32]byte
}

// SelfExtracting reports whether a launcher executable precedes the payload.
func (i Info) SelfExtracting() bool { return i.Offset > 0 }

type trailer struct {
	Magic   [8]byte
	Version uint32
	Flags   uint32
	Offset  uint64
	Length  uint64
	Sum     [32]byte
}

func (t trailer) bytes() []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, t)
	return b.Bytes()
}

// Inspect reads the trailer of path.
func Inspect(path string) (Info, error) {
	f, err := os.Open(path)
	if err != nil {
		return Info{}, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return Info{}, err
	}
	return inspect(f, fi.Size())
}

func inspect(r io.ReaderAt, size int64) (Info, error) {
	if size < trailerSize {
		return Info{}, ErrNoBackup
	}
	buf := make([]byte, trailerSize)
	if _, err := r.ReadAt(buf, size-trailerSize); err != nil {
		return Info{}, err
	}
	var t trailer
	if err := binary.Read(bytes.NewReader(buf), binary.LittleEndian, &t); err != nil {
		return Info{}, err
	}
	if string(t.Magic[:]) != trailerMagic {
		return Info{}, ErrNoBackup
	}
	if t.Version != trailerVersion {
		return Info{}, fmt.Errorf("backup format %d is not supported by this version of StudioLauncher", t.Version)
	}
	end := uint64(size - trailerSize)
	if t.Offset > end || t.Length > end-t.Offset || t.Offset+t.Length != end {
		return Info{}, ErrDamaged
	}
	return Info{Encrypted: t.Flags&flagEncrypted != 0, Offset: int64(t.Offset), Length: int64(t.Length), Sum: t.Sum}, nil
}

// Verify checks the payload checksum.
func Verify(path string, info Info) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, io.NewSectionReader(f, info.Offset, info.Length)); err != nil {
		return err
	}
	if !bytes.Equal(h.Sum(nil), info.Sum[:]) {
		return ErrDamaged
	}
	return nil
}

// LauncherSize returns the length of the launcher executable at the start
// of path: the whole file for a plain executable, the part before the
// payload for a self-extracting backup.
func LauncherSize(path string) (int64, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	info, err := Inspect(path)
	switch {
	case errors.Is(err, ErrNoBackup):
		return fi.Size(), nil
	case err != nil:
		return 0, err
	case info.Offset == 0:
		return 0, errors.New("the file contains no program")
	}
	return info.Offset, nil
}

// ExtractLauncher writes the launcher executable contained in src (a
// self-extracting backup or a plain launcher) to dst.
func ExtractLauncher(src, dst string) error {
	n, err := LauncherSize(src)
	if err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755) //nolint:gosec // G302: the launcher must be executable
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, io.NewSectionReader(in, 0, n)); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	// Replacing a running executable fails on Windows; the caller then
	// keeps the existing file, which is the same program.
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

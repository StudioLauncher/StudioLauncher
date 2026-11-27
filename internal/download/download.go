// Package download fetches files over HTTP(S) with progress reporting and
// integrity verification.
//
// Files are written to "<dest>.part" first and only renamed to their final
// name after the SHA-256 digest has been verified. A crash or a cancelled
// download therefore never leaves a file behind that looks complete.
package download

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Progress receives the number of bytes written so far and the expected
// total. total is -1 when the server did not announce a length.
type Progress func(done, total int64)

// ErrChecksum is returned when the downloaded content does not match the
// expected digest.
type ErrChecksum struct {
	URL      string
	Expected string
	Actual   string
}

func (e *ErrChecksum) Error() string {
	return fmt.Sprintf("checksum mismatch for %s: expected sha256 %s, got %s", e.URL, e.Expected, e.Actual)
}

// Options controls a single download.
type Options struct {
	Client    *http.Client
	UserAgent string
	// SHA256 is the expected hex digest. If empty, the download is accepted
	// as is and the computed digest is returned for logging. Callers that
	// obtain files from third parties must always provide a digest.
	SHA256   string
	Progress Progress
}

// File downloads url to dest and returns the hex encoded SHA-256 digest of
// the content.
func File(ctx context.Context, url, dest string, opt Options) (string, error) {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	if opt.UserAgent != "" {
		req.Header.Set("User-Agent", opt.UserAgent)
	}
	hc := opt.Client
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download %s: HTTP %d", url, resp.StatusCode)
	}

	part := dest + ".part"
	f, err := os.Create(part)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	w := io.MultiWriter(f, h)
	pw := &progressWriter{total: resp.ContentLength, fn: opt.Progress}

	_, copyErr := io.Copy(w, io.TeeReader(resp.Body, pw))
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(part)
		return "", fmt.Errorf("download %s: %w", url, copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(part)
		return "", closeErr
	}

	sum := hex.EncodeToString(h.Sum(nil))
	if opt.SHA256 != "" && !strings.EqualFold(sum, opt.SHA256) {
		_ = os.Remove(part)
		return "", &ErrChecksum{URL: url, Expected: strings.ToLower(opt.SHA256), Actual: sum}
	}
	if err := os.Rename(part, dest); err != nil {
		_ = os.Remove(part)
		return "", err
	}
	return sum, nil
}

type progressWriter struct {
	done  int64
	total int64
	fn    Progress
}

func (p *progressWriter) Write(b []byte) (int, error) {
	p.done += int64(len(b))
	if p.fn != nil {
		p.fn(p.done, p.total)
	}
	return len(b), nil
}

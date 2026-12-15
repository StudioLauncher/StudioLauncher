// Package flatpakinfo parses the output of `flatpak info` and
// `flatpak remote-info`. The flatpak command must run in the C locale,
// because it translates the field names.
package flatpakinfo

import (
	"bufio"
	"bytes"
	"strings"
	"time"
)

// Block is one "Key: value" block of the output.
type Block map[string]string

// Parse splits the output of `flatpak remote-info --log` (or `flatpak
// info`) into the header block, which describes the current commit, and
// the entries of the history.
func Parse(out []byte) (head Block, history []Block) {
	head = Block{}
	cur := head
	inHistory := false
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if line == "History:" {
			inHistory = true
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if inHistory && k == "Commit" {
			cur = Block{}
			history = append(history, cur)
		}
		cur[k] = v
	}
	return head, history
}

// ParseDate parses the "Date" field; it returns the zero time for values
// it does not understand.
func ParseDate(s string) time.Time {
	for _, layout := range []string{"2006-01-02 15:04:05 -0700", "2006-01-02 15:04:05 +0000", time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

// Package assets finds and rewrites file references in OBS scene collections.
//
// OBS stores absolute paths for images, videos, fonts and other media in its
// scene collection JSON files. Such paths break as soon as a collection is
// used on another computer, under another user name, or from a USB stick
// with a different drive letter. The launcher therefore keeps media in a
// per-space assets directory and rewrites the path prefix whenever the
// location of that directory changes:
//
//   - before a launch, if the assets directory moved since the last launch,
//   - on export, where the local prefix is replaced by Token, and
//   - on import, where Token is replaced by the local assets directory.
//
// Documents are decoded generically (no OBS schema is assumed) and numbers
// are kept as json.Number so that values round-trip without precision loss.
package assets

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
)

// Token is the placeholder for the assets directory inside exported bundles.
const Token = "${STUDIOLAUNCHER_ASSETS}"

// Load decodes a scene collection file.
func Load(path string) (any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var doc any
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	return doc, nil
}

// Save encodes doc and replaces path atomically.
func Save(path string, doc any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "    ")
	if err := enc.Encode(doc); err != nil {
		return err
	}
	return jsonfile.WriteBytes(path, buf.Bytes())
}

// Transform calls fn for every string value in doc (map keys are left
// alone) and stores the returned value when fn reports a change. It returns
// the number of changed values.
func Transform(doc any, fn func(string) (string, bool)) int {
	changed := 0
	var walk func(v any) any
	walk = func(v any) any {
		switch t := v.(type) {
		case map[string]any:
			for k, child := range t {
				t[k] = walk(child)
			}
			return t
		case []any:
			for i, child := range t {
				t[i] = walk(child)
			}
			return t
		case string:
			if s, ok := fn(t); ok {
				changed++
				return s
			}
			return t
		default:
			return v
		}
	}
	walk(doc)
	return changed
}

var (
	winAbs  = regexp.MustCompile(`^[A-Za-z]:[\\/]`)
	uncPath = regexp.MustCompile(`^(\\\\|//)[^\\/]+[\\/]`)
)

// LooksLikePath reports whether s has the shape of an absolute file system
// path on Windows or a Unix-like system.
func LooksLikePath(s string) bool {
	if s == "" || len(s) > 4096 || strings.ContainsAny(s, "\n\r") {
		return false
	}
	if strings.Contains(s, "://") {
		return false
	}
	return winAbs.MatchString(s) || uncPath.MatchString(s) || (strings.HasPrefix(s, "/") && len(s) > 1)
}

func slash(p string) string { return strings.ReplaceAll(p, `\`, "/") }

// hasPrefix compares path prefixes on slash-normalised strings. Windows
// paths (drive letter or UNC) are compared case-insensitively. The prefix
// must end at a separator so that "/a/assets2" is not treated as being
// inside "/a/assets".
func hasPrefix(s, prefix string) (rest string, ok bool) {
	s, prefix = slash(s), strings.TrimRight(slash(prefix), "/")
	if prefix == "" || len(s) < len(prefix) {
		return "", false
	}
	head := s[:len(prefix)]
	caseInsensitive := winAbs.MatchString(prefix+"/") || uncPath.MatchString(prefix+"/")
	match := head == prefix || (caseInsensitive && strings.EqualFold(head, prefix))
	if !match {
		return "", false
	}
	rest = s[len(prefix):]
	if rest != "" && rest[0] != '/' {
		return "", false
	}
	return rest, true
}

// Rebase returns a transformation that replaces the directory prefix
// oldRoot with newRoot. Results always use forward slashes, which OBS
// accepts on every platform and writes itself on Windows.
func Rebase(oldRoot, newRoot string) func(string) (string, bool) {
	newRoot = strings.TrimRight(slash(newRoot), "/")
	return func(s string) (string, bool) {
		rest, ok := hasPrefix(s, oldRoot)
		if !ok {
			return s, false
		}
		out := newRoot + rest
		return out, out != s
	}
}

// References returns every distinct string in doc that looks like an
// absolute path, sorted.
func References(doc any) []string {
	set := map[string]bool{}
	Transform(doc, func(s string) (string, bool) {
		if LooksLikePath(s) {
			set[s] = true
		}
		return s, false
	})
	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// Within reports whether path p lies inside root.
func Within(p, root string) bool {
	_, ok := hasPrefix(p, root)
	return ok
}

// RebaseDir applies Rebase(oldRoot, newRoot) to every scene collection in
// scenesDir and returns the number of rewritten values.
func RebaseDir(scenesDir, oldRoot, newRoot string) (int, error) {
	return TransformDir(scenesDir, Rebase(oldRoot, newRoot))
}

// TransformDir applies fn to every scene collection in scenesDir (see
// Transform), saves the changed ones and returns the number of rewritten
// values.
func TransformDir(scenesDir string, fn func(string) (string, bool)) (int, error) {
	entries, err := os.ReadDir(scenesDir)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	total := 0
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".json") {
			continue
		}
		p := filepath.Join(scenesDir, e.Name())
		doc, err := Load(p)
		if err != nil {
			return total, err
		}
		if n := Transform(doc, fn); n > 0 {
			if err := Save(p, doc); err != nil {
				return total, err
			}
			total += n
		}
	}
	return total, nil
}

package plugin

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// logVersion matches the line OBS writes with its version at the start of
// a log, for example "OBS 31.1.2 (64-bit, windows)" or "OBS 30.2.3 (linux)".
var logVersion = regexp.MustCompile(`\bOBS (\d+\.\d+(?:\.\d+)?(?:-(?:beta|rc)\d*)?) \((?:64-bit, |32-bit, )?(?:windows|linux|mac)\)`)

// LogInfo is what StudioLauncher reads from an OBS log file.
type LogInfo struct {
	// Version is the OBS version that wrote the log, or "".
	Version string
	// Loaded are the module names (without extension) OBS listed as
	// loaded. Complete is false when the list was not found, for example
	// because OBS crashed during start.
	Loaded   map[string]bool
	Complete bool
}

// ReadLog parses an OBS log file. OBS ends its start-up output with
//
//	Loaded Modules:
//	  win-wasapi.dll
//	  move-transition.dll
//
// each line prefixed with a time stamp.
func ReadLog(path string) (LogInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return LogInfo{}, err
	}
	defer f.Close()
	info := LogInfo{Loaded: map[string]bool{}}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	inList := false
	for sc.Scan() {
		line := sc.Text()
		if info.Version == "" {
			if m := logVersion.FindStringSubmatch(line); m != nil {
				info.Version = m[1]
			}
		}
		// Strip the time stamp "hh:mm:ss.mmm: ".
		if i := strings.Index(line, ": "); i >= 0 && i <= 14 {
			line = line[i+2:]
		}
		switch {
		case strings.TrimSpace(line) == "Loaded Modules:":
			inList, info.Complete = true, true
			info.Loaded = map[string]bool{}
		case inList && strings.HasPrefix(line, "    ") && strings.TrimSpace(line) != "":
			name := strings.TrimSpace(line)
			info.Loaded[strings.TrimSuffix(name, filepath.Ext(name))] = true
		case inList:
			inList = false
		}
	}
	return info, sc.Err()
}

// NewestLog returns the newest OBS log file in dir modified at or after
// since, or "" if there is none.
func NewestLog(dir string, since time.Time) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	type cand struct {
		path string
		mod  time.Time
	}
	var c []cand
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".txt") {
			continue
		}
		fi, err := e.Info()
		if err != nil || fi.ModTime().Before(since) {
			continue
		}
		c = append(c, cand{filepath.Join(dir, e.Name()), fi.ModTime()})
	}
	if len(c) == 0 {
		return ""
	}
	sort.Slice(c, func(i, j int) bool { return c[i].mod.After(c[j].mod) })
	return c[0].path
}

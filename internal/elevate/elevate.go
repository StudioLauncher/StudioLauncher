// Package elevate starts OBS with administrator rights on Windows while the
// launcher itself keeps running with normal rights.
//
// OBS needs administrator rights on Windows to raise the GPU scheduling
// priority of its renderer; without them, a game or another application
// that saturates the GPU makes OBS drop frames. Windows starts a process
// with administrator rights only through the UAC prompt (ShellExecuteEx
// with the verb "runas"), and a process started that way does not inherit
// the environment of the caller. The launcher therefore starts its own
// executable elevated with --run-elevated and a description of the OBS
// command line; that helper sets the environment (plugin paths, module
// settings), starts OBS, waits for it and returns its exit code. The
// launcher waits for the helper.
//
// The description is passed on the command line, not in a file: the UAC
// prompt approves exactly this command line, and no other process can
// change it afterwards.
package elevate

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Flag is the command line flag of the elevated helper.
const Flag = "--run-elevated"

// ErrCancelled is returned when the user declined the UAC prompt.
var ErrCancelled = errors.New("the request for administrator rights was declined")

// request describes the command the helper runs. Env holds only the
// variables that differ from the launcher's own environment; Unset lists
// variables the command must not see.
type request struct {
	Path  string   `json:"path"`
	Args  []string `json:"args,omitempty"`
	Dir   string   `json:"dir,omitempty"`
	Env   []string `json:"env,omitempty"`
	Unset []string `json:"unset,omitempty"`
}

// Process is a started elevated process.
type Process interface {
	// Wait waits for the process to exit. A non-zero exit code is
	// reported as an error with an ExitCode method, like exec.ExitError.
	Wait() error
}

// ExitError reports the exit code of an elevated process.
type ExitError struct{ Code int }

func (e *ExitError) Error() string { return "exit status " + strconv.Itoa(e.Code) }

// ExitCode returns the exit code.
func (e *ExitError) ExitCode() int { return e.Code }

// encode turns cmd into the argument of the helper.
func encode(cmd *exec.Cmd) (string, error) {
	req := request{Path: cmd.Path, Dir: cmd.Dir}
	if len(cmd.Args) > 1 {
		req.Args = cmd.Args[1:]
	}
	if cmd.Env != nil {
		own := envMap(os.Environ())
		want := envMap(cmd.Env)
		for k, v := range want {
			if cur, ok := own[strings.ToUpper(k)]; !ok || cur.value != v.value {
				req.Env = append(req.Env, v.key+"="+v.value)
			}
		}
		for k, v := range own {
			if _, ok := want[k]; !ok {
				req.Unset = append(req.Unset, v.key)
			}
		}
	}
	data, err := json.Marshal(req)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

func decode(arg string) (request, error) {
	var req request
	data, err := base64.RawURLEncoding.DecodeString(arg)
	if err != nil {
		return req, err
	}
	if err := json.Unmarshal(data, &req); err != nil {
		return req, err
	}
	if req.Path == "" {
		return req, errors.New("no command")
	}
	return req, nil
}

type envVar struct{ key, value string }

// envMap indexes an environment by upper-case name; Windows treats names
// case-insensitively.
func envMap(env []string) map[string]envVar {
	out := map[string]envVar{}
	for _, kv := range env {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || k == "" {
			continue
		}
		out[strings.ToUpper(k)] = envVar{k, v}
	}
	return out
}

// environment applies the request to the helper's own environment.
func (r request) environment() []string {
	m := envMap(os.Environ())
	for _, k := range r.Unset {
		delete(m, strings.ToUpper(k))
	}
	for _, kv := range r.Env {
		if k, v, ok := strings.Cut(kv, "="); ok {
			m[strings.ToUpper(k)] = envVar{k, v}
		}
	}
	out := make([]string, 0, len(m))
	for _, v := range m {
		out = append(out, v.key+"="+v.value)
	}
	return out
}

// Run is the elevated helper: it runs the command described by arg and
// returns its exit code.
func Run(arg string) int {
	req, err := decode(arg)
	if err != nil {
		return 125
	}
	cmd := exec.Command(req.Path, req.Args...) //nolint:gosec // G204: the command line was approved in the UAC prompt
	cmd.Dir = req.Dir
	cmd.Env = req.environment()
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return exit.ExitCode()
		}
		return 126
	}
	return 0
}

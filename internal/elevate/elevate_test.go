package elevate

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestEncodeDecode(t *testing.T) {
	t.Setenv("SL_KEEP", "same")
	t.Setenv("SL_DROP", "x")
	cmd := exec.Command("/opt/obs/obs64", "--profile", "Mein Profil", "--collection", "Szene \"A\"")
	cmd.Dir = "/opt/obs"
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "SL_DROP=") {
			env = append(env, kv)
		}
	}
	cmd.Env = append(env, "OBS_PLUGINS_PATH=/run/plugins", "SL_KEEP=same")
	arg, err := encode(cmd, Tasks{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(arg, " \"=+/") {
		t.Errorf("argument needs quoting: %q", arg)
	}
	req, err := decode(arg)
	if err != nil {
		t.Fatal(err)
	}
	if req.Path != cmd.Path || req.Dir != "/opt/obs" || len(req.Args) != 4 || req.Args[3] != "Szene \"A\"" {
		t.Errorf("request = %+v", req)
	}
	if len(req.Env) != 1 || req.Env[0] != "OBS_PLUGINS_PATH=/run/plugins" {
		t.Errorf("env diff = %v", req.Env)
	}
	if len(req.Unset) != 1 || req.Unset[0] != "SL_DROP" {
		t.Errorf("unset = %v", req.Unset)
	}
	got := strings.Join(req.environment(), "\n")
	if strings.Contains(got, "SL_DROP=") || !strings.Contains(got, "OBS_PLUGINS_PATH=/run/plugins") || !strings.Contains(got, "SL_KEEP=same") {
		t.Errorf("environment = %s", got)
	}
	if _, err := decode("not base64!"); err == nil {
		t.Error("garbage accepted")
	}
}

func TestExitError(t *testing.T) {
	e := &ExitError{Code: -1073741819}
	if e.ExitCode() != -1073741819 || e.Error() != "exit status -1073741819" {
		t.Errorf("%v", e)
	}
}

func TestTasksOnly(t *testing.T) {
	arg, err := encode(nil, Tasks{RemoveVirtualCam: true})
	if err != nil {
		t.Fatal(err)
	}
	req, err := decode(arg)
	if err != nil || req.Path != "" || !req.Tasks.RemoveVirtualCam {
		t.Fatalf("got %+v, %v", req, err)
	}
	if _, err := decode(mustEncode(t, request{})); err == nil {
		t.Error("request without command and tasks accepted")
	}
}

func mustEncode(t *testing.T, r request) string {
	t.Helper()
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(data)
}

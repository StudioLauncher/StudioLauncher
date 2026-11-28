package assets

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

const sample = `{
  "name": "Show",
  "sources": [
    {"name": "Logo", "settings": {"file": "C:/Users/Anna/AppData/Local/StudioLauncher/spaces/default/assets/logo.png"}},
    {"name": "Intro", "settings": {"local_file": "D:/Media/intro.mp4", "volume": 0.123456789012345678}},
    {"name": "Slides", "settings": {"files": [{"value": "c:\\users\\anna\\appdata\\local\\studiolauncher\\spaces\\default\\assets\\s1.png"}]}},
    {"name": "Web", "settings": {"url": "https://example.org/x"}}
  ]
}`

func decode(t *testing.T, s string) any {
	t.Helper()
	var doc any
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	if err := dec.Decode(&doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestRebaseWindowsCaseInsensitive(t *testing.T) {
	doc := decode(t, sample)
	n := Transform(doc, Rebase(`C:\Users\Anna\AppData\Local\StudioLauncher\spaces\default\assets`, Token))
	if n != 2 {
		t.Fatalf("expected 2 rewrites, got %d", n)
	}
	refs := References(doc)
	want := []string{"D:/Media/intro.mp4"}
	if len(refs) != len(want) || refs[0] != want[0] {
		t.Fatalf("refs after tokenising = %v", refs)
	}
	out, _ := json.Marshal(doc)
	if !json.Valid(out) {
		t.Fatal("invalid JSON")
	}
	// Precision of numbers must survive the round trip.
	if !strings.Contains(string(out), "0.123456789012345678") {
		t.Errorf("number precision lost: %s", out)
	}
	// Token back to a Linux location.
	n = Transform(doc, Rebase(Token, "/home/anna/.local/share/StudioLauncher/spaces/guest-1/assets"))
	if n != 2 {
		t.Fatalf("expected 2 rewrites back, got %d", n)
	}
}

func TestPrefixBoundary(t *testing.T) {
	if _, ok := hasPrefix("/a/assets2/x.png", "/a/assets"); ok {
		t.Fatal("prefix must end at a separator")
	}
	if rest, ok := hasPrefix("/a/assets/x.png", "/a/assets/"); !ok || rest != "/x.png" {
		t.Fatalf("got %q %v", rest, ok)
	}
	if _, ok := hasPrefix("/A/assets/x.png", "/a/assets"); ok {
		t.Fatal("unix paths are case-sensitive")
	}
}

func TestLooksLikePath(t *testing.T) {
	yes := []string{"C:/x.png", `D:\v\a.mp4`, "/home/a/b.png", `\\server\share\f.png`}
	no := []string{"", "/", "https://x/y", "Scene 1", "relative/path.png", "C:file"}
	for _, s := range yes {
		if !LooksLikePath(s) {
			t.Errorf("%q should look like a path", s)
		}
	}
	for _, s := range no {
		if LooksLikePath(s) {
			t.Errorf("%q should not look like a path", s)
		}
	}
}

func TestWithin(t *testing.T) {
	root := filepath.FromSlash("/data/assets")
	if !Within("/data/assets/a/b.png", root) || Within("/data/other/b.png", root) {
		t.Fatal("Within mismatch")
	}
}

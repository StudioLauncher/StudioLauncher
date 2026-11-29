package obsconfig

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/StudioLauncher/StudioLauncher/internal/jsonfile"
)

// DuplicateProfile copies the OBS profile name to a new profile newName and
// returns it. The new profile gets its own folder; only the display name in
// basic.ini differs.
func (r Root) DuplicateProfile(name, newName string) (Profile, error) {
	src, ok := r.FindProfile(name)
	if !ok {
		return Profile{}, fmt.Errorf("OBS profile %q not found", name)
	}
	if _, exists := r.FindProfile(newName); exists {
		return Profile{}, fmt.Errorf("OBS profile %q already exists", newName)
	}
	dir := uniquePath(filepath.Join(r.ProfilesDir(), SanitizeFileName(newName)), "")
	if err := copyTree(src.Dir, dir); err != nil {
		return Profile{}, err
	}
	if err := SetProfileName(filepath.Join(dir, "basic.ini"), newName); err != nil {
		return Profile{}, err
	}
	return Profile{Name: newName, Dir: dir}, nil
}

// DuplicateSceneCollection copies the scene collection name to a new
// collection newName and returns it.
func (r Root) DuplicateSceneCollection(name, newName string) (SceneCollection, error) {
	src, ok := r.FindSceneCollection(name)
	if !ok {
		return SceneCollection{}, fmt.Errorf("scene collection %q not found", name)
	}
	if _, exists := r.FindSceneCollection(newName); exists {
		return SceneCollection{}, fmt.Errorf("scene collection %q already exists", newName)
	}
	data, err := os.ReadFile(src.File)
	if err != nil {
		return SceneCollection{}, err
	}
	// Numbers are kept as written (json.Number), so that large integers
	// such as source ids survive unchanged.
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var doc map[string]any
	if err := dec.Decode(&doc); err != nil {
		return SceneCollection{}, fmt.Errorf("read scene collection %q: %w", name, err)
	}
	doc["name"] = newName
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "    ")
	if err := enc.Encode(doc); err != nil {
		return SceneCollection{}, err
	}
	file := uniquePath(filepath.Join(r.ScenesDir(), SanitizeFileName(newName)), ".json")
	if err := jsonfile.WriteBytes(file, out.Bytes()); err != nil {
		return SceneCollection{}, err
	}
	return SceneCollection{Name: newName, File: file}, nil
}

// SetProfileName rewrites the Name entry in the [General] section of an
// OBS profile's basic.ini.
func SetProfileName(file, name string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	section := ""
	done := false
	for i, l := range lines {
		t := strings.TrimSpace(strings.TrimPrefix(l, "\ufeff"))
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
			section = t[1 : len(t)-1]
			continue
		}
		if section == "General" && strings.HasPrefix(t, "Name=") {
			lines[i] = "Name=" + name
			done = true
			break
		}
	}
	if !done {
		lines = append([]string{"[General]", "Name=" + name}, lines...)
	}
	return jsonfile.WriteBytes(file, []byte(strings.Join(lines, "\n")))
}

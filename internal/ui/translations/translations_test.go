// Package translations_test verifies that every user-facing string in the
// ui package has an entry in each translation file.
//
// The test parses the ui sources instead of importing the package, so it
// runs without the graphics stack (and therefore without CGO) in CI.
package translations_test

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// translators are the functions whose first argument is a translation
// key: T and Tf in package ui, notice in package launch (messages that the
// user interface translates).
var translators = map[string]bool{"T": true, "Tf": true, "notice": true}

func usedKeys(t *testing.T) map[string]string {
	t.Helper()
	fset := token.NewFileSet()
	files, err := filepath.Glob(filepath.Join("..", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	launchFiles, err := filepath.Glob(filepath.Join("..", "..", "launch", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, launchFiles...)
	keys := map[string]string{}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) < 2 {
				return true
			}
			id, ok := call.Fun.(*ast.Ident)
			if !ok || !translators[id.Name] {
				return true
			}
			lit, ok := call.Args[0].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				t.Errorf("%s: translation key must be a string literal", fset.Position(call.Pos()))
				return true
			}
			k, _ := strconv.Unquote(lit.Value)
			keys[k] = filepath.Base(name)
			return true
		})
	}
	return keys
}

// toolkitKeys are strings that Fyne itself translates with lang.L but for
// which its built-in translations lack an entry in some languages. They are
// provided by the application's translation files.
var toolkitKeys = []string{"(Select one)"}

func TestAllKeysTranslated(t *testing.T) {
	keys := usedKeys(t)
	for _, k := range toolkitKeys {
		keys[k] = "fyne"
	}
	if len(keys) < 50 {
		t.Fatalf("found only %d keys; parser setup is probably wrong", len(keys))
	}
	files, _ := filepath.Glob("*.json")
	if len(files) == 0 {
		t.Fatal("no translation files found")
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]string
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for k, src := range keys {
			if strings.TrimSpace(m[k]) == "" {
				t.Errorf("%s: missing translation for %q (used in %s)", f, k, src)
			}
		}
		for k := range m {
			if _, ok := keys[k]; !ok {
				t.Errorf("%s: unused key %q", f, k)
			}
		}
	}
}

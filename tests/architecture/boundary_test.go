package architecture_test

import (
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const modulePath = "github.com/gabrielfu/refire"

type violation struct {
	File      string `json:"file"`
	Line      int    `json:"line"`
	Imports   string `json:"imports"`
	FromLayer string `json:"from_layer"`
	ToLayer   string `json:"to_layer"`
}

func TestArchitectureBoundaries(t *testing.T) {
	root := moduleRoot(t)
	known := loadKnownViolations(t, root)
	knownSet := map[string]struct{}{}
	for _, v := range known {
		knownSet[v.File+":"+v.Imports] = struct{}{}
	}

	var found []violation
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "dist" || name == "tmp" || name == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(rel, "tests/") {
			return nil
		}
		found = append(found, scanFile(t, root, rel)...)
		return nil
	})
	if err != nil {
		t.Fatalf("walk source tree: %v", err)
	}

	var novel []violation
	for _, v := range found {
		if _, ok := knownSet[v.File+":"+v.Imports]; !ok {
			novel = append(novel, v)
		}
	}
	if len(novel) > 0 {
		var b strings.Builder
		b.WriteString("New architecture violations found:\n")
		for _, v := range novel {
			fmt.Fprintf(&b, "VIOLATION: %s:%d imports %s — %s cannot import %s. See docs/architecture/LAYERS.md\n",
				v.File, v.Line, v.Imports, v.FromLayer, v.ToLayer)
		}
		t.Fatal(b.String())
	}

	if len(found) > len(known) {
		t.Fatalf("Violation count increased: %d > baseline %d. Fix violations to reduce the count — never add new ones.",
			len(found), len(known))
	}
}

func scanFile(t *testing.T, root, rel string) []violation {
	t.Helper()
	fromLayer := layerForPath(rel)
	if fromLayer == "" {
		return nil
	}

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(root, rel), nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("parse %s: %v", rel, err)
	}

	var out []violation
	for _, imp := range f.Imports {
		target := strings.Trim(imp.Path.Value, `"`)
		toLayer := targetLayer(target)
		if toLayer == "" || toLayer == fromLayer {
			continue
		}
		if allowedImport(fromLayer, toLayer) {
			continue
		}
		pos := fset.Position(imp.Pos())
		out = append(out, violation{
			File:      rel,
			Line:      pos.Line,
			Imports:   target,
			FromLayer: fromLayer,
			ToLayer:   toLayer,
		})
	}
	return out
}

func layerForPath(rel string) string {
	switch {
	case rel == "main.go":
		return "main"
	case strings.HasPrefix(rel, "internal/"):
		return "internal"
	case strings.HasPrefix(rel, "tui/") || rel == "tui.go":
		return "tui"
	default:
		return ""
	}
}

func targetLayer(importPath string) string {
	switch {
	case importPath == modulePath:
		return "main"
	case importPath == modulePath+"/tui" || strings.HasPrefix(importPath, modulePath+"/tui/"):
		return "tui"
	case importPath == modulePath+"/internal" || strings.HasPrefix(importPath, modulePath+"/internal/"):
		return "internal"
	default:
		return ""
	}
}

func allowedImport(from, to string) bool {
	switch from {
	case "main":
		return to == "tui" || to == "internal"
	case "tui":
		return to == "internal" || to == "tui"
	case "internal":
		return false
	default:
		return false
	}
}

func loadKnownViolations(t *testing.T, root string) []violation {
	t.Helper()
	path := filepath.Join(root, "tests", "architecture", "known-violations.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read known violations: %v", err)
	}
	var known []violation
	if err := json.Unmarshal(data, &known); err != nil {
		t.Fatalf("parse known violations: %v", err)
	}
	return known
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getcwd: %v", err)
	}
	dir := wd
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found from test working directory")
		}
		dir = parent
	}
}

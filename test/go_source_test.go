package goutil_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-goutil"
)

// writeFiles writes each name => content pair below a fresh temp directory.
func writeFiles(t *testing.T, files map[string]string) dt.DirPath {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dt.DirPath(dir)
}

func TestDetectImportability(t *testing.T) {
	tests := []struct {
		name   string
		files  map[string]string
		want   goutil.Importability
		source goutil.ImportabilitySource
	}{
		{
			name:   "library package",
			files:  map[string]string{"lib.go": "package lib\n"},
			want:   goutil.Importable,
			source: goutil.SourceAST,
		},
		{
			name:   "only package main",
			files:  map[string]string{"main.go": "package main\n", "util.go": "package main\n"},
			want:   goutil.NonImportable,
			source: goutil.SourceAST,
		},
		{
			name:   "package main with an external test package",
			files:  map[string]string{"main.go": "package main\n", "main_test.go": "package main_test\n"},
			want:   goutil.NonImportable,
			source: goutil.SourceAST,
		},
		{
			name:   "no Go files falls back to importable",
			files:  map[string]string{"README.md": "# x\n"},
			want:   goutil.Importable,
			source: goutil.SourceNone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := goutil.DetectImportability(writeFiles(t, tt.files))
			if got.Result != tt.want || got.Source != tt.source {
				t.Errorf("DetectImportability() = %+v, want {Result:%v Source:%v}", got, tt.want, tt.source)
			}
		})
	}
}

func TestScanProductionImports(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"go.mod":        "module example.com/m\n",
		"a.go":          "package m\n\nimport \"example.com/prod\"\n",
		"a_test.go":     "package m\n\nimport \"example.com/testonly\"\n",
		"sub/b.go":      "package sub\n\nimport (\n\t\"fmt\"\n\t\"example.com/prod/sub\"\n)\n",
		"testdata/c.go": "package c\n\nimport \"example.com/fixture\"\n",
		"nested/go.mod": "module example.com/m/nested\n",
		"nested/n.go":   "package nested\n\nimport \"example.com/nestedonly\"\n",
	})

	pi, err := goutil.ScanProductionImports(dir)
	if err != nil {
		t.Fatalf("ScanProductionImports() error = %v", err)
	}
	for _, want := range []string{"example.com/prod", "example.com/prod/sub", "fmt"} {
		if _, ok := pi.Paths[want]; !ok {
			t.Errorf("Paths lacks %q: %v", want, pi.Paths)
		}
	}
	for _, unwanted := range []string{"example.com/testonly", "example.com/fixture", "example.com/nestedonly"} {
		if _, ok := pi.Paths[unwanted]; ok {
			t.Errorf("Paths has %q: %v", unwanted, pi.Paths)
		}
	}
	if !pi.RequiresModule("example.com/prod") {
		t.Error("RequiresModule(example.com/prod) = false")
	}
	if pi.RequiresModule("example.com/pro") {
		t.Error("RequiresModule(example.com/pro) = true for a prefix that is not a path element")
	}
}

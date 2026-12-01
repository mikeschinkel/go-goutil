package goutil_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-goutil"
)

// newModuleTree writes a go.mod into dir and into each of subdirs below it,
// in a plain temp directory that is not a git repository.
func newModuleTree(t *testing.T, subdirs ...string) dt.DirPath {
	t.Helper()
	dir := t.TempDir()
	for _, sub := range append([]string{"."}, subdirs...) {
		full := filepath.Join(dir, filepath.FromSlash(sub))
		if err := os.MkdirAll(full, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(full, "go.mod"), []byte("module example.com/m\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A plain file and a module-less directory, which must not be reported
	if err := os.MkdirAll(filepath.Join(dir, "pkg", "inner"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pkg", "x.go"), []byte("package pkg\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dt.DirPath(dir)
}

func relDirs(paths ...string) []dt.RelDirPath {
	out := make([]dt.RelDirPath, len(paths))
	for i, p := range paths {
		out[i] = dt.RelDirPath(filepath.FromSlash(p))
	}
	return out
}

func sorted(rds []dt.RelDirPath) []dt.RelDirPath {
	out := slices.Clone(rds)
	slices.Sort(out)
	return out
}

func TestFindNestedModules(t *testing.T) {
	tests := []struct {
		name    string
		subdirs []string
		args    *goutil.FindNestedModulesArgs
		want    []dt.RelDirPath
	}{
		{
			name: "no nested modules",
			want: nil,
		},
		{
			name:    "a nested module",
			subdirs: []string{"sub"},
			want:    relDirs("sub"),
		},
		{
			name:    "a module two levels down and one inside a nested module",
			subdirs: []string{"a/b", "sub", "sub/test"},
			want:    relDirs("a/b", "sub", "sub/test"),
		},
		{
			name:    "default skips dot-directories",
			subdirs: []string{"sub", ".endless/worktrees/e-1", ".endless/worktrees/e-1/sub"},
			want:    relDirs("sub"),
		},
		{
			name:    "default skips testdata",
			subdirs: []string{"sub", "testdata/mod", "sub/testdata"},
			want:    relDirs("sub"),
		},
		{
			name:    "custom Skip replaces the default rule",
			subdirs: []string{"sub", "vendor/x", ".hidden", "testdata"},
			args: &goutil.FindNestedModulesArgs{
				Skip: func(dir dt.RelDirPath) bool { return dir == "vendor" },
			},
			want: relDirs(".hidden", "sub", "testdata"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := newModuleTree(t, tt.subdirs...)
			got, err := goutil.FindNestedModules(dir, tt.args)
			if err != nil {
				t.Fatalf("FindNestedModules() error = %v", err)
			}
			if !slices.Equal(sorted(got), sorted(tt.want)) {
				t.Errorf("FindNestedModules() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFindNestedModulesSkipGetsRelativePaths(t *testing.T) {
	dir := newModuleTree(t, "a/b")
	var seen []dt.RelDirPath
	_, err := goutil.FindNestedModules(dir, &goutil.FindNestedModulesArgs{
		Skip: func(d dt.RelDirPath) bool {
			seen = append(seen, d)
			return false
		},
	})
	if err != nil {
		t.Fatalf("FindNestedModules() error = %v", err)
	}
	for _, want := range relDirs("a", "a/b", "pkg", "pkg/inner") {
		if !slices.Contains(seen, want) {
			t.Errorf("Skip never saw %q; saw %v", want, seen)
		}
	}
}

func TestFindNestedModulesMissingDir(t *testing.T) {
	dir := dt.DirPath(filepath.Join(t.TempDir(), "absent"))
	_, err := goutil.FindNestedModules(dir, nil)
	if !errors.Is(err, goutil.ErrNestedModuleWalk) {
		t.Fatalf("FindNestedModules() error = %v, want ErrNestedModuleWalk", err)
	}
}

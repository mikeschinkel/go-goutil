package goutil_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-goutil"
)

func lm(path goutil.ModulePath, requires ...goutil.ModulePath) goutil.LevelModule {
	return goutil.LevelModule{Path: path, Dir: dt.DirPath("/src/" + string(path)), Requires: requires}
}

// levelPaths reduces levels to their module paths, for comparison.
func levelPaths(levels [][]goutil.LevelModule) (out [][]goutil.ModulePath) {
	for _, level := range levels {
		var paths []goutil.ModulePath
		for _, m := range level {
			paths = append(paths, m.Path)
		}
		out = append(out, paths)
	}
	return out
}

func TestOrderModuleLevels(t *testing.T) {
	tests := []struct {
		name    string
		modules []goutil.LevelModule
		want    [][]goutil.ModulePath
	}{
		{
			name:    "empty set",
			modules: nil,
			want:    nil,
		},
		{
			name:    "single module",
			modules: []goutil.LevelModule{lm("example.com/a")},
			want:    [][]goutil.ModulePath{{"example.com/a"}},
		},
		{
			name: "chain",
			modules: []goutil.LevelModule{
				lm("example.com/c", "example.com/b"),
				lm("example.com/a"),
				lm("example.com/b", "example.com/a"),
			},
			want: [][]goutil.ModulePath{{"example.com/a"}, {"example.com/b"}, {"example.com/c"}},
		},
		{
			name: "diamond, with a shortcut that does not lower the top's level",
			modules: []goutil.LevelModule{
				lm("example.com/top", "example.com/left", "example.com/right", "example.com/base"),
				lm("example.com/right", "example.com/base"),
				lm("example.com/left", "example.com/base"),
				lm("example.com/base"),
			},
			want: [][]goutil.ModulePath{
				{"example.com/base"},
				{"example.com/left", "example.com/right"},
				{"example.com/top"},
			},
		},
		{
			name: "requires outside the set are ignored",
			modules: []goutil.LevelModule{
				lm("example.com/b", "example.com/a", "golang.org/x/mod", "github.com/other/x"),
				lm("example.com/a", "golang.org/x/tools"),
				lm("example.com/z", "golang.org/x/mod"),
			},
			want: [][]goutil.ModulePath{{"example.com/a", "example.com/z"}, {"example.com/b"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			levels, err := goutil.OrderModuleLevels(tt.modules)
			if err != nil {
				t.Fatalf("OrderModuleLevels() error = %v", err)
			}
			got := levelPaths(levels)
			if !slices.EqualFunc(got, tt.want, slices.Equal) {
				t.Errorf("OrderModuleLevels() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOrderModuleLevels_CarriesDir(t *testing.T) {
	levels, err := goutil.OrderModuleLevels([]goutil.LevelModule{lm("example.com/a")})
	if err != nil {
		t.Fatal(err)
	}
	if levels[0][0].Dir != "/src/example.com/a" {
		t.Errorf("Dir = %q, want /src/example.com/a", levels[0][0].Dir)
	}
}

func TestOrderModuleLevels_Cycle(t *testing.T) {
	levels, err := goutil.OrderModuleLevels([]goutil.LevelModule{
		lm("example.com/base"),
		lm("example.com/x", "example.com/base", "example.com/y"),
		lm("example.com/y", "example.com/z"),
		lm("example.com/z", "example.com/x"),
		// Requires the cycle without being in it, so it must not be named
		lm("example.com/after", "example.com/x"),
	})
	if !errors.Is(err, goutil.ErrModuleCycle) {
		t.Fatalf("OrderModuleLevels() error = %v, want ErrModuleCycle", err)
	}
	if levels != nil {
		t.Errorf("levels = %v, want nil on a cycle", levelPaths(levels))
	}
	msg := err.Error()
	if !strings.Contains(msg, "example.com/x -> example.com/y -> example.com/z -> example.com/x") {
		t.Errorf("error %q does not name the cycle x -> y -> z -> x", msg)
	}
	for _, notInCycle := range []string{"example.com/after", "example.com/base"} {
		if strings.Contains(msg, notInCycle) {
			t.Errorf("error %q names %s, which is not in the cycle", msg, notInCycle)
		}
	}
}

func TestOrderModuleLevels_DuplicatePath(t *testing.T) {
	_, err := goutil.OrderModuleLevels([]goutil.LevelModule{
		{Path: "example.com/a", Dir: "/one"},
		{Path: "example.com/a", Dir: "/two"},
	})
	if !errors.Is(err, goutil.ErrDuplicateModulePath) {
		t.Errorf("OrderModuleLevels() error = %v, want ErrDuplicateModulePath", err)
	}
}

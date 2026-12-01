package goutil_test

import (
	"errors"
	"os"
	"slices"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"golang.org/x/mod/modfile"

	"github.com/mikeschinkel/go-goutil"
)

func pv(path goutil.ModulePath, version string) goutil.PathVersion {
	return goutil.NewPathVersion(path, dt.Version(version))
}

func TestNewGoMod_RootOnlyGolden(t *testing.T) {
	want, err := os.ReadFile("testdata/gomod_root_only.golden")
	if err != nil {
		t.Fatal(err)
	}
	got := goutil.NewGoMod("example.com/root", goutil.GoModArgs{}).String()
	if got != string(want) {
		t.Errorf("String() =\n%s\nwant\n%s", got, want)
	}
}

func TestNewGoMod_RoundTrip(t *testing.T) {
	tests := []struct {
		name string
		args goutil.GoModArgs
	}{
		{
			name: "empty requires and replaces",
			args: goutil.GoModArgs{GoVersion: "1.25"},
		},
		{
			name: "requires, one indirect",
			args: goutil.GoModArgs{
				Requires: []goutil.Require{
					goutil.NewRequire(pv("example.com/b", "v1.2.3"), false),
					goutil.NewRequire(pv("example.com/c", "v0.1.0"), true),
				},
			},
		},
		{
			name: "replace to a local path",
			args: goutil.GoModArgs{
				Requires: []goutil.Require{
					goutil.NewRequire(pv("example.com/b", "v1.2.3"), false),
				},
				Replaces: []goutil.Replace{
					goutil.NewReplace(pv("example.com/b", ""), pv("../b", "")),
				},
			},
		},
		{
			name: "versioned replace to another module",
			args: goutil.GoModArgs{
				Requires: []goutil.Require{
					goutil.NewRequire(pv("example.com/c", "v0.1.0"), false),
				},
				Replaces: []goutil.Replace{
					goutil.NewReplace(pv("example.com/c", "v0.1.0"), pv("example.com/c2", "v0.2.0")),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := goutil.NewGoMod("example.com/a", tt.args).Bytes()
			if err != nil {
				t.Fatalf("Bytes() error = %v", err)
			}
			f, err := modfile.Parse("go.mod", b, nil)
			if err != nil {
				t.Fatalf("modfile.Parse() error = %v\n%s", err, b)
			}
			if f.Module.Mod.Path != "example.com/a" {
				t.Errorf("module = %q, want example.com/a", f.Module.Mod.Path)
			}
			wantGo := string(tt.args.GoVersion)
			if wantGo == "" {
				wantGo = string(goutil.DefaultGoModGoVersion)
			}
			if f.Go.Version != wantGo {
				t.Errorf("go = %q, want %q", f.Go.Version, wantGo)
			}

			var gotReqs []goutil.Require
			for _, r := range f.Require {
				gotReqs = append(gotReqs, goutil.NewRequire(pv(goutil.ModulePath(r.Mod.Path), r.Mod.Version), r.Indirect))
			}
			if !slices.Equal(gotReqs, tt.args.Requires) {
				t.Errorf("requires = %v, want %v", gotReqs, tt.args.Requires)
			}

			var gotReps []goutil.Replace
			for _, r := range f.Replace {
				gotReps = append(gotReps, goutil.NewReplace(
					pv(goutil.ModulePath(r.Old.Path), r.Old.Version),
					pv(goutil.ModulePath(r.New.Path), r.New.Version),
				))
			}
			if !slices.Equal(gotReps, tt.args.Replaces) {
				t.Errorf("replaces = %v, want %v", gotReps, tt.args.Replaces)
			}

			if got := goutil.NewGoMod("example.com/a", tt.args).String(); got != string(b) {
				t.Errorf("String() = %q, want Bytes() %q", got, b)
			}
		})
	}
}

func TestNewGoMod_InvalidGoVersion(t *testing.T) {
	_, err := goutil.NewGoMod("example.com/a", goutil.GoModArgs{GoVersion: "not-a-version"}).Bytes()
	if !errors.Is(err, goutil.ErrInvalidModule) {
		t.Errorf("Bytes() error = %v, want ErrInvalidModule", err)
	}
}

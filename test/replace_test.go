package goutil_test

import (
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-goutil"
)

func TestClassifyReplace(t *testing.T) {
	repoRoot := dt.DirPath("/home/user/repos/myrepo")
	modDir := dt.DirPath("/home/user/repos/myrepo/gommod")

	tests := []struct {
		name string
		rep  goutil.Replace
		want goutil.ReplaceKind
	}{
		{
			name: "intra-repo relative path",
			rep: goutil.NewReplace(
				goutil.NewPathVersion("example.com/foo", ""),
				goutil.NewPathVersion("../internal/foo", ""),
			),
			want: goutil.IntraRepoReplace,
		},
		{
			name: "external relative path",
			rep: goutil.NewReplace(
				goutil.NewPathVersion("example.com/bar", ""),
				goutil.NewPathVersion("../../other-repo/bar", ""),
			),
			want: goutil.ExternalReplace,
		},
		{
			name: "external absolute path",
			rep: goutil.NewReplace(
				goutil.NewPathVersion("example.com/baz", ""),
				goutil.NewPathVersion("/home/user/repos/other-repo/baz", ""),
			),
			want: goutil.ExternalReplace,
		},
		{
			name: "intra-repo absolute path",
			rep: goutil.NewReplace(
				goutil.NewPathVersion("example.com/qux", ""),
				goutil.NewPathVersion("/home/user/repos/myrepo/pkg/qux", ""),
			),
			want: goutil.IntraRepoReplace,
		},
		{
			name: "version-only replace (not local)",
			rep: goutil.NewReplace(
				goutil.NewPathVersion("example.com/old", "v1.0.0"),
				goutil.NewPathVersion("example.com/new", "v2.0.0"),
			),
			want: goutil.ExternalReplace,
		},
		{
			name: "empty new path",
			rep: goutil.NewReplace(
				goutil.NewPathVersion("example.com/x", ""),
				goutil.NewPathVersion("", ""),
			),
			want: goutil.ExternalReplace,
		},
		{
			name: "dot-slash intra-repo",
			rep: goutil.NewReplace(
				goutil.NewPathVersion("example.com/sub", ""),
				goutil.NewPathVersion("./subpkg", ""),
			),
			want: goutil.IntraRepoReplace,
		},
		{
			name: "replace resolves to repo root (child equals parent)",
			rep: goutil.NewReplace(
				goutil.NewPathVersion("example.com/root-dep", ""),
				goutil.NewPathVersion("../", ""),
			),
			want: goutil.IntraRepoReplace,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := goutil.ClassifyReplace(repoRoot, modDir, tt.rep)
			if got != tt.want {
				t.Errorf("goutil.ClassifyReplace() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestClassifyReplaces(t *testing.T) {
	repoRoot := dt.DirPath("/home/user/repos/myrepo")
	modDir := dt.DirPath("/home/user/repos/myrepo/gommod")

	replaces := []goutil.Replace{
		goutil.NewReplace(
			goutil.NewPathVersion("example.com/internal", ""),
			goutil.NewPathVersion("../internal", ""),
		),
		goutil.NewReplace(
			goutil.NewPathVersion("example.com/external", ""),
			goutil.NewPathVersion("../../other-repo/external", ""),
		),
		goutil.NewReplace(
			goutil.NewPathVersion("example.com/also-internal", ""),
			goutil.NewPathVersion("./subpkg", ""),
		),
	}

	intraRepo, external := goutil.ClassifyReplaces(repoRoot, modDir, replaces)

	if len(intraRepo) != 2 {
		t.Errorf("expected 2 intra-repo replaces, got %d", len(intraRepo))
	}
	if len(external) != 1 {
		t.Errorf("expected 1 external replace, got %d", len(external))
	}
}

// TestIsLocalPath covers goutil's unexported isLocalPath through
// ClassifyReplace: with the repo root and the module directory both at /,
// every local path resolves under the root and classifies as intra-repo,
// and every other path classifies as external.
func TestIsLocalPath(t *testing.T) {
	root := dt.DirPath("/")
	tests := []struct {
		path string
		want bool
	}{
		{"./foo", true},
		{"../foo", true},
		{"/abs/path", true},
		{"~/home/path", true},
		{".", true},
		{"..", true},
		{"example.com/mod", false},
		{"github.com/user/repo", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rep := goutil.NewReplace(
				goutil.NewPathVersion("example.com/foo", ""),
				goutil.NewPathVersion(goutil.ModulePath(tt.path), ""),
			)
			got := goutil.ClassifyReplace(root, root, rep) == goutil.IntraRepoReplace
			if got != tt.want {
				t.Errorf("isLocalPath(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

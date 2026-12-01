package goutil

import (
	"strings"

	"github.com/mikeschinkel/go-dt"
)

// FindNestedModulesArgs configures FindNestedModules.
type FindNestedModulesArgs struct {
	// Skip reports whether the walk should leave out a directory and
	// everything below it. dir is relative to the directory being searched.
	// A nil Skip uses DefaultSkipNestedModuleDir.
	Skip func(dir dt.RelDirPath) bool
}

// DefaultSkipNestedModuleDir skips dot-directories, such as .git and
// .endless (whose worktrees are full checkouts holding copies of every
// module), and testdata directories, which the go command also ignores.
func DefaultSkipNestedModuleDir(dir dt.RelDirPath) bool {
	name := string(dt.DirPath(dir).Base())
	return strings.HasPrefix(name, ".") || name == "testdata"
}

// FindNestedModules returns the directory of every go.mod below dir,
// relative to dir, at any depth, including modules nested inside other nested
// modules. dir's own go.mod is not included.
//
// It walks the filesystem and runs no git, so it finds untracked modules
// and works on a directory that is not a git repository. It does not honor
// .gitignore; a caller that wants git's view filters the result.
func FindNestedModules(dir dt.DirPath, args *FindNestedModulesArgs) (modules []dt.RelDirPath, err error) {
	var skip func(dt.RelDirPath) bool

	if args == nil {
		args = &FindNestedModulesArgs{}
	}
	skip = args.Skip
	if skip == nil {
		skip = DefaultSkipNestedModuleDir
	}

	for de, walkErr := range dt.WalkDir(dir) {
		var rel dt.RelDirPath
		if walkErr != nil {
			err = NewErr(ErrNestedModuleWalk, "dir", dir, "entry", de.Rel, walkErr)
			goto end
		}
		if de.Rel == "." {
			continue
		}
		if de.IsDir() {
			if skip(dt.RelDirPath(de.Rel)) {
				de.SkipDir()
			}
			continue
		}
		if de.Filename() != GoModFile {
			continue
		}
		rel = dt.RelDirPath(dt.RelFilepath(de.Rel).Dir())
		if rel == "." {
			continue
		}
		modules = append(modules, rel)
	}

end:
	return modules, err
}

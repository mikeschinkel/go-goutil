package goutil

import (
	"maps"
	"slices"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

// LevelModule is one module of a set that OrderModuleLevels groups.
type LevelModule struct {
	// Path is the module path from go.mod's module directive.
	Path ModulePath

	// Dir is the module's directory, carried through for the caller.
	Dir dt.DirPath

	// Requires holds the module paths go.mod requires. Those outside the
	// set are ignored.
	Requires []ModulePath
}

// OrderModuleLevels groups modules into dependency levels by their requires
// within the set. Level 0 holds the modules that require no other module in
// the set; any other module sits one level above the highest-level module in
// the set it requires, so every level depends only on levels below it.
// Modules within a level are sorted by module path.
//
// It returns an error wrapping ErrModuleCycle, naming the modules of one
// cycle, when requires within the set form a cycle, and one wrapping
// ErrDuplicateModulePath when two modules share a path.
func OrderModuleLevels(modules []LevelModule) (levels [][]LevelModule, err error) {
	var byPath map[ModulePath]LevelModule
	var remaining map[ModulePath]struct{}

	byPath = make(map[ModulePath]LevelModule, len(modules))
	remaining = make(map[ModulePath]struct{}, len(modules))
	for _, m := range modules {
		if _, dup := byPath[m.Path]; dup {
			err = NewErr(ErrDuplicateModulePath, "module_path", string(m.Path), "dir", m.Dir, "other_dir", byPath[m.Path].Dir)
			goto end
		}
		byPath[m.Path] = m
		remaining[m.Path] = struct{}{}
	}

	// Each pass takes every module whose in-set requires all sit in earlier
	// levels, which places it one level above the highest of them
	for len(remaining) > 0 {
		var level []LevelModule
		for mp := range remaining {
			if !requiresAnyOf(byPath[mp], remaining) {
				level = append(level, byPath[mp])
			}
		}
		if len(level) == 0 {
			err = NewErr(ErrModuleCycle, "modules", strings.Join(findCycle(byPath, remaining), " -> "))
			levels = nil
			goto end
		}
		slices.SortFunc(level, func(a, b LevelModule) int {
			return strings.Compare(string(a.Path), string(b.Path))
		})
		for _, m := range level {
			delete(remaining, m.Path)
		}
		levels = append(levels, level)
	}

end:
	return levels, err
}

// requiresAnyOf reports whether m requires a module in set.
func requiresAnyOf(m LevelModule, set map[ModulePath]struct{}) bool {
	for _, req := range m.Requires {
		if _, ok := set[req]; ok {
			return true
		}
	}
	return false
}

// findCycle returns the module paths of one cycle among remaining, each of
// which requires at least one other module in remaining, closing with the
// path it starts at. It starts from the lowest path and follows each
// module's lowest remaining require, so the result is deterministic.
func findCycle(byPath map[ModulePath]LevelModule, remaining map[ModulePath]struct{}) (cycle []string) {
	var path []ModulePath
	var seenAt map[ModulePath]int
	var current ModulePath

	current = slices.Min(slices.Collect(maps.Keys(remaining)))
	seenAt = make(map[ModulePath]int)
	for {
		if i, seen := seenAt[current]; seen {
			path = append(path[i:], current)
			break
		}
		seenAt[current] = len(path)
		path = append(path, current)
		current = lowestRequireIn(byPath[current], remaining)
	}
	cycle = make([]string, len(path))
	for i, mp := range path {
		cycle[i] = string(mp)
	}
	return cycle
}

// lowestRequireIn returns the lowest module path m requires within set.
// m must require at least one module in set.
func lowestRequireIn(m LevelModule, set map[ModulePath]struct{}) (lowest ModulePath) {
	var found bool
	for _, req := range m.Requires {
		if _, ok := set[req]; !ok {
			continue
		}
		if !found || req < lowest {
			lowest = req
			found = true
		}
	}
	return lowest
}

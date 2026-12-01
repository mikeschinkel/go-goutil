package goutil

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// parseGoFiles parses each .go file directly in dir that keep accepts, in
// directory order, and stops at the first error. It replaces
// parser.ParseDir, which Go 1.25 deprecated.
func parseGoFiles(fset *token.FileSet, dir string, keep func(name string) bool, mode parser.Mode) (files []*ast.File, err error) {
	var entries []os.DirEntry

	entries, err = os.ReadDir(dir)
	if err != nil {
		goto end
	}
	for _, entry := range entries {
		var file *ast.File
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || !keep(name) {
			continue
		}
		file, err = parser.ParseFile(fset, filepath.Join(dir, name), nil, mode)
		if err != nil {
			goto end
		}
		files = append(files, file)
	}

end:
	return files, err
}

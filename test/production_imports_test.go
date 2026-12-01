package goutil_test

import (
	"testing"

	"github.com/mikeschinkel/go-goutil"
)

// These cases come from gomion's gommod/goutils production_imports_test.go
// (E-2640), with go-fsfix's fixtures replaced by writeFiles.

func TestScanProductionImports_FindsOSSpecificImport(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"go.mod":         "module example.com/lib\n\ngo 1.25\n",
		"lib.go":         "package lib\n\nimport \"strings\"\n\nvar _ = strings.ToUpper\n",
		"lib_windows.go": "package lib\n\nimport \"golang.org/x/sys/windows\"\n\nvar _ = windows.Handle(0)\n",
		"lib_test.go":    "package lib\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {}\n",
		"gen.go":         "//go:build ignore\n\npackage main\n\nimport \"example.com/ignored\"\n",
	})

	pi, err := goutil.ScanProductionImports(dir)
	if err != nil {
		t.Fatalf("ScanProductionImports() error = %v", err)
	}

	for _, want := range []string{"strings", "golang.org/x/sys/windows"} {
		if _, ok := pi.Paths[want]; !ok {
			t.Errorf("ScanProductionImports() missing import %q; got %v", want, pi.Paths)
		}
	}
	for _, unwanted := range []string{"testing", "example.com/ignored"} {
		if _, ok := pi.Paths[unwanted]; ok {
			t.Errorf("ScanProductionImports() included import %q; got %v", unwanted, pi.Paths)
		}
	}
}

func TestDetectImportability_IgnoresExcludedFiles(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"go.mod":  "module example.com/tool\n\ngo 1.25\n",
		"main.go": "package main\n\nfunc main() {}\n",
		"gen.go":  "//go:build ignore\n\npackage gen\n",
	})

	got := goutil.DetectImportability(dir)
	if got.Result != goutil.NonImportable || got.Source != goutil.SourceAST {
		t.Errorf("DetectImportability() = %+v, want NonImportable from SourceAST", got)
	}
}

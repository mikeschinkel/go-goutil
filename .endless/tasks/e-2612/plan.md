A go.mod content builder: a value that holds what a go.mod says (module path, Go version, require and replace lines) and renders the file text, so a fixture writes `goutil.NewGoMod(path, goutil.GoModArgs{...}).String()` into a FileFixture instead of concatenating "module X\n\ngo 1.27\n" by hand.

**Shape** (Mike's New-with-Args pattern): `NewGoMod(modPath ModulePath, args GoModArgs) *GoMod` with `GoModArgs{GoVersion dt.Version; Requires []Require; Replaces []Replace}`, reusing goutil's existing Require, Replace and PathVersion types. Construction does no I/O. `(*GoMod).Bytes()` and `String()` build a modfile.File with AddModuleStmt, AddGoStmt, AddRequire and AddReplace and return modfile.Format's output, so the text is what the go tool itself writes. An empty GoVersion falls back to a constant the package exports, so fixtures that omit it agree on one go line.

**Tests** in go-goutil's test module: round trip (build, modfile.Parse, compare requires and replaces), a replace to a local path, an empty requires list, and a golden for the common root-only case.

**Consumers.** gomion's fixtures that hand-build go.mod text adopt it in gomion's own tasks; this task ships the builder only.



**Level ordering.** A function takes the modules of a set, each with its module path, directory and the module paths it requires (as read from go.mod), and returns them grouped into levels: level 0 requires no other module in the set, and any other module sits one level above the highest-level module in the set it requires. Requires outside the set do not count. A cycle returns an error naming the modules in it. Within a level, order by module path so the output is deterministic. gomion's release CLI (E-2347) calls it; gomion's `ModuleSet.OrderModules` is deleted there.

**Port gomion's later changes.** gomion changed gommod/goutils after E-2608 copied it (E-2640, 2026-11-16). Port them so gomion's E-2601 can delete its copy without losing them:
- `DetectImportability` and `ScanProductionImports` select files with go/build matching: importability against `build.Default`, so a file a constraint such as `ignore` excludes does not count; production imports against every GOOS/GOARCH pair `go tool dist list` reports, so an import found only in an OS- or arch-specific file is still collected. Take gomion's implementation as the reference and fold it into `parseGoFiles` or replace it.
- verify.go's temp-directory cleanup combines `os.RemoveAll`'s error into the returned error instead of discarding it.
- gomion's `production_imports_test.go` cases move into test/.

gomion's `ChooseVerifySettings` (E-2651) is not ported: it encodes gomion's flag-then-config precedence, and E-2601 moves it into gompkg.

Finish by diffing each go-goutil file against gomion's gommod/goutils, ignoring the package line, and confirming that every remaining difference is intended.

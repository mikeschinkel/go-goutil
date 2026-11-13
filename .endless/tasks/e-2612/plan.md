A go.mod content builder: a value that holds what a go.mod says (module path, Go version, require and replace lines) and renders the file text, so a fixture writes `goutil.NewGoMod(path, goutil.GoModArgs{...}).String()` into a FileFixture instead of concatenating "module X\n\ngo 1.27\n" by hand.

**Shape** (Mike's New-with-Args pattern): `NewGoMod(modPath ModulePath, args GoModArgs) *GoMod` with `GoModArgs{GoVersion dt.Version; Requires []Require; Replaces []Replace}`, reusing goutil's existing Require, Replace and PathVersion types. Construction does no I/O. `(*GoMod).Bytes()` and `String()` build a modfile.File with AddModuleStmt, AddGoStmt, AddRequire and AddReplace and return modfile.Format's output, so the text is what the go tool itself writes. An empty GoVersion falls back to a constant the package exports, so fixtures that omit it agree on one go line.

**Tests** in go-goutil's test module: round trip (build, modfile.Parse, compare requires and replaces), a replace to a local path, an empty requires list, and a golden for the common root-only case.

**Consumers.** gomion's fixtures that hand-build go.mod text adopt it in gomion's own tasks; this task ships the builder only.

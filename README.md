# go-goutil
Go package with functionality for working with Go source code

`goutil` answers questions about Go modules from Go code: what a module
requires and replaces, what changed in its API between two trees, whether it
still builds, vets, tests and lints, and which modules sit below a directory.

```go
import "github.com/mikeschinkel/go-goutil"
```

It started as gomion's `gommod/goutils` package and moved here so other tools
can use it without importing gomion.

## Status

Pre-1.0 and **subject to change**. Paths throughout use the domain types from
[go-dt](https://github.com/mikeschinkel/go-dt) (`dt.DirPath`, `dt.Filepath`,
`dt.RelDirPath`).

## Functions by area

### Modules and go.mod

- `Module`, `NewModule(goModPath)` and `Module.Load()` parse a go.mod through
  `golang.org/x/mod/modfile` into its path, `Require`s and `Replace`s.
  `RequiredModulePaths`, `HasReplaceDirectives`, `ProductionImports` and
  `IsProductionRequire` answer questions about a loaded module.
- `ModulePath` names a module. `ParseModulePath` validates one through x/mod's
  `module.CheckPath`; `IsRoot` and `LooksPublishable` classify it.
- `FindNestedModules(dir, args)` walks the filesystem for every go.mod below
  `dir` and returns their directories relative to it. It runs no git. By
  default it skips dot-directories and `testdata`; `FindNestedModulesArgs.Skip`
  replaces that rule.
- `OrderModuleLevels(modules)` groups a set of `LevelModule`s (path,
  directory and requires) into dependency levels: level 0 requires no other
  module in the set, and any other module sits one level above the highest
  module in the set it requires. Requires outside the set do not count, and a
  cycle is an `ErrModuleCycle` error naming its modules.
- `NewGoMod(modPath, GoModArgs{...})` holds a go.mod's module path, go
  version, requires and replaces, and `Bytes`/`String` render the text as
  x/mod's modfile formats it. An empty `GoVersion` uses
  `DefaultGoModGoVersion`. It does no I/O, which suits test fixtures.
- `ClassifyReplace` and `ClassifyReplaces` sort replace directives into
  intra-repo and external ones; `Module.IntraRepoReplaces` and
  `Module.ExternalReplaces` apply them to a loaded module.
- `RaiseGoDirective` raises a go.mod's `go` directive.
- `DetectImportability` reports whether a module is importable or a command,
  from the package clauses of the files `build.Default` would build, and then
  its directory name.
- `ScanProductionImports` lists the imports of a module's non-test files that
  build on any GOOS/GOARCH pair the toolchain supports, stopping at nested
  modules.
- `ModuleInfo`, `ModuleDirMap` and `ModuleMapByModulePath` hold modules found
  across a repository.

### API changes between two trees

- `APIDiffDirs` and `APIDiff` compare the exported API of two copies of a
  module through `golang.org/x/exp/apidiff`, as an `APIDiffReport`.
- `AnalyzeAPICompatibility`, `AnalyzeASTDiff` and `AnalyzeTestSignals` share
  the `AnalysisResult` shape for comparing a baseline tree with a staged one.
  All three are skeletons today that report `FindingUnknown`.
- Each analysis reports a `FindingType`; `UnifyFindings` merges several into
  the most severe one.

### Versions

- `SuggestNextVersions` proposes the next compatible and breaking tags after a
  semver tag.

### Verification

- `Verify`, `VerifyModule` and `VerifyModuleWithTools` run `go mod tidy`,
  `go vet`, `go test`, golangci-lint and gopls over one or more modules,
  `tidy` first and the rest in parallel, reporting one `ToolResult` each.
- `RunTidy`, `RunVet`, `RunGoTest`, `RunLint` and `RunGopls` run a single
  tool. Each uses `DefaultTimeout` when `ToolRunnerArgs` gives none.
- `ParseTidyChanges` reads what `go mod tidy` changed from its output.

### Errors

Errors carry sentinels and metadata through the package's copy of
[doterr](https://github.com/mikeschinkel/go-doterr). Match them with
`errors.Is` against the `Err*` sentinels in `errors.go`.

## Testing

Tests live in the `test/` module, which tests the exported API:

```sh
just work   # once: write a go.work over the root and test modules
just test
just lint
```

## License

MIT. See [LICENSE](LICENSE).

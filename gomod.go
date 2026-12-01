package goutil

import (
	"github.com/mikeschinkel/go-dt"
	"golang.org/x/mod/modfile"
)

// DefaultGoModGoVersion is the go directive NewGoMod writes when
// GoModArgs.GoVersion is empty, so go.mod files built without one agree.
const DefaultGoModGoVersion dt.Version = "1.27.0"

// GoModArgs configures NewGoMod.
type GoModArgs struct {
	// GoVersion is the go directive's version, such as "1.27.0". Empty
	// uses DefaultGoModGoVersion.
	GoVersion dt.Version

	// Requires become require directives, in order. Indirect marks one
	// with an "// indirect" comment.
	Requires []Require

	// Replaces become replace directives, in order. An empty Old.Version
	// replaces every version; an empty New.Version makes New.Path a
	// directory, such as "../sibling".
	Replaces []Replace
}

// GoMod holds what a go.mod file says and renders its text. It reads and
// writes no files; a caller writes Bytes or String where it wants them.
type GoMod struct {
	modulePath ModulePath
	args       GoModArgs
}

// NewGoMod returns a GoMod for modPath. It does no I/O.
func NewGoMod(modPath ModulePath, args GoModArgs) *GoMod {
	if args.GoVersion == "" {
		args.GoVersion = DefaultGoModGoVersion
	}
	return &GoMod{
		modulePath: modPath,
		args:       args,
	}
}

// Bytes returns the go.mod text, formatted by x/mod's modfile as the go
// command writes it. It fails when a version or path is one modfile refuses.
func (gm *GoMod) Bytes() (b []byte, err error) {
	var f = &modfile.File{}

	err = f.AddModuleStmt(string(gm.modulePath))
	if err != nil {
		goto end
	}
	err = f.AddGoStmt(string(gm.args.GoVersion))
	if err != nil {
		goto end
	}
	for _, req := range gm.args.Requires {
		f.AddNewRequire(string(req.Path), string(req.Version), req.Indirect)
	}
	for _, rep := range gm.args.Replaces {
		err = f.AddReplace(string(rep.Old.Path), string(rep.Old.Version), string(rep.New.Path), string(rep.New.Version))
		if err != nil {
			goto end
		}
	}
	f.Cleanup()
	b, err = f.Format()

end:
	if err != nil {
		err = NewErr(ErrInvalidModule, "module_path", string(gm.modulePath), err)
	}
	return b, err
}

// String returns the go.mod text as Bytes does, and panics when Bytes
// fails, which takes a version or path modfile refuses. It suits fixtures
// whose content is fixed in the source.
func (gm *GoMod) String() string {
	b, err := gm.Bytes()
	if err != nil {
		panic(err)
	}
	return string(b)
}

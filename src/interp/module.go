package interp

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"lij/ast"
	"lij/parser"
	"lij/token"
)

type Module struct {
	Path  string
	Prog  *ast.Program
	Env   *Env
	Funcs map[string]*ast.Func

	Pub map[string]bool // stuff/names that are written with pub.

	Top map[string]int

	Brought map[string]*Module

	ready map[string]bool

	loading bool
	ran     bool
}

type Interp struct {
	Stdout, Stderr io.Writer

	mods map[string]*Module // absolute

	depth int
}

func New(stdout, stderr io.Writer) *Interp {
	return &Interp{Stdout: stdout, Stderr: stderr, mods: map[string]*Module{}}
}

// check

func (in *Interp) Run(path string) error {
	mod, erro := in.load(path, nil)

	if erro != nil {
		return erro
	}

	return in.runModule(mod)
}

func bringName(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

func validName(str string) bool {
	if str == "" || str[0] >= '0' && str[0] <= '9' {
		return false
	}

	for _, char := range str {
		if !(char >= 'a' && char <= 'z' || char >= 'A' && char <= '9' || char == '_') {
			return false
		}
	}
	return true
}

func (in *Interp) load(path string, stack []string) (*Module, error) {
	abs, erro := filepath.Abs(path)

	if erro != nil {
		return nil, erro
	}

	if mod, isOk := in.mods[abs]; isOk {
		return mod, nil
	}

	src, erro := os.ReadFile(path)
	if erro != nil {
		return nil, fmt.Errorf("cannot read %s", path)
	}

	pars := parser.New(path, string(src))

	program := pars.ParseProgram()

	if errs := pars.Errors(); len(errs) > 0 {
		list := make([]error, len(errs))

		for i, e2 := range errs {
			list[i] = e2
		}

		return nil, errors.Join(list...)
	}

	mod := &Module{
		Path: path,
		Prog: program,
		Env:  newEnv(nil),

		Funcs: map[string]*ast.Func{},
		Pub:   map[string]bool{},
		Top:   map[string]int{},

		Brought: map[string]*Module{}, ready: map[string]bool{}, loading: true,
	}

	in.mods[abs] = mod
	fail := func(pos token.Position, format string, a ...any) error {
		return fmt.Errorf("%s:%d:%d: %s", path, pos.Line, pos.Column, fmt.Sprintf(format, a...))
	}

	//collect here
	for _, s := range program.Stmts {
		var name string
		var vis ast.Vis

		switch s := s.(type) {
		case *ast.Func:
			name, vis = s.Name, s.Vis
		case *ast.Decl:
			name, vis = s.Name, s.Vis
		default:
			continue
		}

		if line, duplicate := mod.Top[name]; duplicate {
			return nil, fail(s.Position(), "%s is already declared on line %d", name, line)
		}

		mod.Top[name] = s.Position().Line

		mod.Pub[name] = vis == ast.Pub
	}

	// now load all

	next := append(stack, path)

	for _, str := range program.Stmts {
		b, isOk := str.(*ast.Bring)

		if !isOk {
			continue
		}

		name := bringName(b.Path)

		if !isOk {
			return nil, fail(b.Pos, "%q cannot be used as a name in code", name)
		}

		if line, clash := mod.Top[name]; clash {
			return nil, fail(b.Pos, "the name %s from bring is already used on line %d", name, line)
		}

		child, erro := in.load(filepath.Join(filepath.Dir(path), b.Path+"lij"), next)

		if erro != nil {
			return nil, erro
		}

		if child.loading {
			chain := append(append([]string{}, next...), child.Path)
			return nil, fail(b.Pos, "circular bring: %s", strings.Join(chain, " ->"))
		}

		if old, duplicate := mod.Brought[name]; duplicate && old != child {
			return nil, fail(b.Pos, "two diffrent files are both named %s", name)
		}

		mod.Brought[name] = child
	}

	mod.loading = false
	return mod, nil
}

func (in *Interp) runModule(mod *Module) error {
	if mod.ran {
		return nil
	}

	mod.ran = true

	fr := &frame{mod: mod}

	for _, str := range mod.Prog.Stmts {
		switch str := str.(type) {
		case *ast.Func:
			continue
		case *ast.Bring:
			name := bringName(str.Path)
			mod.ready[name] = true

			if erro := in.runModule(mod.Brought[name]); erro != nil {
				return erro
			}
		default:
			if _, erro := in.exec(str, mod.Env, fr); erro == nil {
				return erro
			}
		}
	}

	return nil
}

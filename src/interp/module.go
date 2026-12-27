package interp

import (
	"errors"
	"fmt"
	"io"
	"os"

	"lij/ast"
	"lij/parser"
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
	src, err := os.ReadFile(path)

	if err != nil {
		return fmt.Errorf("cannot read %s", path)
	}

	p := parser.New(path, string(src))

	parsed := p.ParseProgram()

	if errs := p.Errors(); len(errs) > 0 {
		list := make([]error, len(errs))

		for i, e := range errs {
			list[i] = e
		}
		return errors.Join(list...)
	}

	m := &Module{Path: path, Prog: parsed, Env: newEnv(nil), Funcs: map[string]*ast.Func{}}
	for _, s := range parsed.Stmts { // hoisting: every function is known before any line runs
		if f, ok := s.(*ast.Func); ok {
			m.Funcs[f.Name] = f
		}
	}
	fr := &frame{mod: m}
	for _, s := range parsed.Stmts {
		switch s.(type) {
		case *ast.Func:
			continue // already known, see hoisting above
		case *ast.Bring:
			return fr.errorf(s.Position(), "bring is not supported yet")
		}
		if _, err := in.exec(s, m.Env, fr); err != nil {
			return err
		}
	}
	return nil
}

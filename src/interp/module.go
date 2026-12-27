package interp

import (
	"io"
	"strings"

	"lij/ast"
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
	return
}

func (in *Interp) runModule(mod *Module) error {
	return
}

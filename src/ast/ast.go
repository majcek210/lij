package ast

import (
	"fmt"
	"lij/token"
	"strings"
)

type Node interface{ Position() token.Position }

type Stmt interface {
	Node
	stmt()
}

type Expr interface {
	Node
	String() string
}

type P struct{ Pos token.Position }

func (p P) Position() token.Position { return p.Pos }

type TypeRef struct {
	Base     string
	Nullable bool
}

func (t TypeRef) String() string {
	if t.Nullable {
		return t.Base + " || null"
	}
	return t.Base
}

type Param struct {
	Type TypeRef
	Name string
}

type Vis int

const (
	Loc Vis = iota
	Pub
)

type Program struct{ Stmts []Stmt }

type (
	Bring struct {
		P
		Path string
	}
	Decl struct {
		P
		Vis   Vis
		Type  TypeRef
		Name  string
		Value Expr
	}
	Assign struct {
		P
		Name  string
		Value Expr
	}
	Func struct {
		P
		Vis    Vis
		Name   string
		Params []Param
		Ret    *TypeRef
		Body   *Block
	}
	Out struct {
		P
		Value Expr
	}
	Branch struct {
		Cond Expr
		Body *Block
	}
	If struct {
		P
		Branches []Branch
	}
	Loop struct {
		P
		Init Stmt
		Cond Expr
		Post Stmt
		Body *Block
	}
	Break    struct{ P }
	Continue struct{ P }
	ExprStmt struct {
		P
		Call *Call
	}
	Block struct {
		P
		Stmts []Stmt
	}
)

func (*Bring) stmt()    {}
func (*Decl) stmt()     {}
func (*Assign) stmt()   {}
func (*Func) stmt()     {}
func (*Out) stmt()      {}
func (*If) stmt()       {}
func (*Loop) stmt()     {}
func (*Break) stmt()    {}
func (*Continue) stmt() {}
func (*ExprStmt) stmt() {}
func (*Block) stmt()    {}

type (
	IntLit struct {
		P
		Value int64
	}
	FloatLit struct {
		P
		Value float64
	}
	StringLit struct {
		P
		Value string
	}
	CharLit struct {
		P
		Value rune
	}
	BoolLit struct {
		P
		Value bool
	}
	NullLit struct {
		P
	}
	Ident struct {
		P
		Name string
	}

	Member struct {
		P
		File, Name string
	}
	Prefix struct {
		P
		Op    string
		Right Expr
	}
	Infix struct {
		P
		Op          string
		Left, Right Expr
	}
	Call struct {
		P
		Callee Expr
		Args   []Expr
	}
)

func (e *IntLit) String() string    { return fmt.Sprint(e.Value) }
func (e *FloatLit) String() string  { return fmt.Sprint(e.Value) }
func (e *StringLit) String() string { return fmt.Sprintf("%q", e.Value) }
func (e *CharLit) String() string   { return fmt.Sprintf("%q", e.Value) }
func (e *BoolLit) String() string   { return fmt.Sprint(e.Value) }
func (e *NullLit) String() string   { return "null" }
func (e *Ident) String() string     { return e.Name }
func (e *Member) String() string    { return e.File + "." + e.Name }
func (e *Prefix) String() string    { return "(" + e.Op + e.Right.String() + ")" }
func (e *Infix) String() string {
	return "(" + e.Left.String() + " " + e.Op + " " + e.Right.String() + ")"
}

func (e *Call) String() string {
	args := make([]string, len(e.Args))
	for i, a := range e.Args {
		args[i] = a.String()
	}
	return e.Callee.String() + "(" + strings.Join(args, ", ") + ")"
}

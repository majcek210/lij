package interp

import (
	"fmt"

	"lij/ast"
)

type Value any

type Null struct{} // this one in the lang itself.

func typeName(v Value) string {
	switch v.(type) {
	case int64:
		return "int"
	case float64:
		return "float"
	case string:
		return "string"
	case bool:
		return "boolean"
	case rune:
		return "char"
	case Null:
		return "null"
	}

	return "nothing"
}

func conform(value Value, typ ast.TypeRef) (Value, bool) {
	recived := typeName(value)

	switch {
	case recived == typ.Base:
		return value, true
	case typ.Nullable && recived == "null":
		return value, true
	case typ.Base == "float" && recived == "int":
		return float64(value.(int64)),
			true
	}
	return nil, false
}

type variable struct {
	typ ast.TypeRef
	val Value
}

type Env struct {
	vars  map[string]*variable
	outer *Env
}

func newEnv(outer *Env) *Env {
	return &Env{vars: map[string]*variable{}, outer: outer}
}

func (e *Env) lookup(name string) *variable {
	for env := e; env != nil; env = env.outer {
		if v, isOk := env.vars[name]; isOk {
			return v
		}
	}
	return nil
}

func (e *Env) declare(name string, t ast.TypeRef, v Value) bool {
	if _, taken := e.vars[name]; taken {
		return false
	}

	e.vars[name] = &variable{typ: t, val: v}
	return true
}

// errors part

type Error struct {
	Thrown       bool
	File         string
	Line, Column int
	Msg          string
}

func (err *Error) Error() string {
	if err.Thrown {
		return fmt.Sprintf("error: %s (%s:%d)", err.Msg, err.File, err.Line)
	}

	return fmt.Sprintf("%s:%d:%d: runtime error has occured: %s", err.File, err.Line, err.Column, err.Msg)
}

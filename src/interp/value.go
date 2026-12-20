package interp

import (
	"fmt"

	"lij/ast"
)

type Value any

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
	}
	return "nothing"
}

func conform(v Value, t ast.TypeRef) (Value, bool) {
	return v, typeName(v) == t.Base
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
	File         string
	Line, Column int
	Msg          string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s:%d:%d: runtime error has occured: %s", e.File, e.Line, e.Column, e.Msg)
}

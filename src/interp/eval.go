package interp

import (
	"fmt"

	"lij/ast"
	"lij/token"
)

// constants
const maxNested = 5000

// state of 1 running function
type frame struct {
	mod    *Module
	fn     *ast.Func
	result Value
}

func (fr *frame) errorf(pos token.Position, format string, a ...any) error {
	return &Error{File: fr.mod.Path, Line: pos.Line, Column: pos.Column, Msg: fmt.Sprintf(format, a...)}
}

type flow int

const (
	flowNext flow = iota
	flowBreak
	flowContinue
	flowOut
)

//statements

func (in *Interp) execStmts(stms []ast.Stmt, env *Env, fr *frame) (flow, error) {
	for _, s := range stms {
		f, err := in.exec(s, env, fr)

		if err != nil || f != flowNext {
			return f, err
		}
	}
	return flowNext, nil
}

func (in *Interp) execBlock(block *ast.Block, env *Env, fr *frame) (flow, error) {
	return in.execStmts(block.Stmts, newEnv(env), fr)
}

func (in *Interp) exec(s ast.Stmt, env *Env, fr *frame) (flow, error) {
	switch s := s.(type) {
	case *ast.Decl:
		v, err := in.eval(s.Value, env, fr)

		if err != nil {
			return flowNext, err
		}

		cv, ok := conform(v, s.Type)

		if !ok {
			return flowNext, fr.errorf(s.Pos, "cannot store a %s in %s %s", typeName(v), s.Type, s.Name)
		}
		if !env.declare(s.Name, s.Type, cv) {
			return flowNext, fr.errorf(s.Pos, "%s is already declared in this scope", s.Name)
		}

	case *ast.Assign:
		return flowNext, in.assign(s, env, fr)
	case *ast.ExprStmt:
		_, err := in.call(s.Call, env, fr)
		return flowNext, err
	case *ast.If:
		for _, br := range s.Branches {
			if br.Cond != nil {
				ok, err := in.condition(br.Cond, env, fr)

				if err != nil {
					return flowNext, err
				}

				if !ok {
					continue
				}
			}
			return in.execBlock(br.Body, env, fr)
		}

	case *ast.Loop:
		return in.loop(s, env, fr)
	case *ast.Break:
		return flowBreak, nil
	case *ast.Continue:
		return flowContinue, nil
	case *ast.Out:
		return flowOut, in.out(s, env, fr)
	default:
		return flowNext, fr.errorf(s.Position(), "cannot run this statement")
	}
	return flowNext, nil

}

func (in *Interp) assign(s *ast.Assign, env *Env, fr *frame) error {
	v, err := in.eval(s.Value, env, fr)

	if err != nil {
		return err
	}

	target := env.lookup(s.Name)

	if target == nil {
		if line, later := fr.mod.Top[s.Name]; later {
			return fr.errorf(s.Pos, "%s is declared on line %d, but it has not run yet", s.Name, line)
		}
		return fr.errorf(s.Pos, "cannot assign to %s, it was never declared", s.Name)
	}

	cv, ok := conform(v, target.typ)

	if !ok {
		return fr.errorf(s.Pos, "cannot store a %s in %s, which is %s", typeName(v), s.Name, target.typ)
	}

	target.val = cv
	return nil
}

func (in *Interp) out(s *ast.Out, env *Env, fr *frame) error {
	ret := fr.fn.Ret

	if ret == nil {
		if s.Value != nil {
			return fr.errorf(s.Pos, "%s has nost >> part, so out cannot carry a value", fr.fn.Name)
		}
		return nil

	}
	if s.Value == nil {
		return fr.errorf(s.Pos, "%s must return %s, write: out: out value", fr.fn.Name, ret)
	}

	v, err := in.eval(s.Value, env, fr)

	if err != nil {
		return err
	}

	cv, isOk := conform(v, *ret)

	if !isOk {
		return fr.errorf(s.Pos, "%s must return %s, but this is an %s", fr.fn.Name, ret, typeName(v))
	}

	fr.result = cv
	return nil
}

// condition

func (in *Interp) condition(e ast.Expr, env *Env, fr *frame) (bool, error) {
	v, err := in.eval(e, env, fr)

	if err != nil {
		return false, err
	}

	b, isOk := v.(bool)

	if !isOk {
		return false, fr.errorf(e.Position(), "a condition must be a boolean, but %s was specified.", typeName(v))
	}
	return b, nil
}

// loop

func (in *Interp) loop(s *ast.Loop, env *Env, fr *frame) (flow, error) {
	scope := newEnv(env)

	if s.Init != nil {
		if _, err := in.exec(s.Init, scope, fr); err != nil {
			return flowNext, err
		}
	}

	for {
		isOk, err := in.condition(s.Cond, scope, fr)

		if err != nil {
			return flowNext, err
		}

		if !isOk {
			return flowNext, nil
		}

		f, err := in.execBlock(s.Body, scope, fr)

		if err != nil {
			return flowNext, err
		}

		if f == flowBreak {
			return flowNext, nil
		}

		if f == flowOut {
			return flowOut, nil
		}

		if s.Post != nil {
			if _, err := in.exec(s.Post, scope, fr); err != nil {
				return flowNext, err
			}
		}
	}
}

//expressions

func (in *Interp) eval(e ast.Expr, env *Env, fr *frame) (Value, error) {
	switch e := e.(type) {
	case *ast.IntLit:
		return e.Value, nil
	case *ast.FloatLit:
		return e.Value, nil
	case *ast.StringLit:
		return e.Value, nil
	case *ast.CharLit:
		return e.Value, nil
	case *ast.BoolLit:
		return e.Value, nil
	case *ast.NullLit:
		return Null{}, nil
	case *ast.Ident:
		return in.ident(e, env, fr)
	case *ast.Member:
		return in.member(e, fr)
	case *ast.Prefix:
		return in.prefix(e, env, fr)
	case *ast.Infix:
		return in.infix(e, env, fr)
	case *ast.Call:
		v, err := in.call(e, env, fr)
		if err == nil && v == nil {
			return nil, fr.errorf(e.Pos, "%s returns no value, so it cannot be used here", e.Callee)
		}
		return v, err
	}
	return nil, fr.errorf(e.Position(), "cannot evaluate this")
}

func (in *Interp) ident(e *ast.Ident, env *Env, fr *frame) (Value, error) {
	if v := env.lookup(e.Name); v != nil {
		return v.val, nil
	}

	if _, isFunc := fr.mod.Funcs[e.Name]; isFunc {
		return nil, fr.errorf(e.Pos, "%s is a function, call it with ()", e.Name)
	}

	if line, ok := fr.mod.Top[e.Name]; ok {
		return nil, fr.errorf(e.Pos, "%s us used before its declaration on line %d has to run", e.Name, line)
	}

	if _, isOkayCauseImNot := fr.mod.Brought[e.Name]; isOkayCauseImNot {
		return nil, fr.errorf(e.Pos, "%s is a file, use the %s instead", e.Name, e.Name)
	}

	return nil, fr.errorf(e.Pos, "%s was never declared", e.Name)
}

// the find funct here that will find the files that name said it points to
func (in *Interp) other(name string, pos token.Position, fr *frame) (*Module, error) {
	modu, isOk := fr.mod.Brought[name]
	if !isOk {
		return nil, fr.errorf(pos, "there is no file that is called %s, add bring \"...%s\" at the top", name, name)
	}

	if !fr.mod.ready[name] {
		return nil, fr.errorf(pos, "%s was used before its bring line has to run.", name)
	}

	return modu, nil
}

// we sheck if it exis in m and is put pub.
func (in *Interp) pubName(m *Module, file, name string, pos token.Position, fr *frame) error {
	if _, exists := m.Top[name]; !exists {
		return fr.errorf(pos, "%s has no %s", file, name)
	}

	if !m.Pub[name] {
		return fr.errorf(pos, "%s.%s is loc, only pub(public) names can be used from another file", name, file)
	}

	return nil
}

func (in *Interp) member(e *ast.Member, fr *frame) (Value, error) {
	mod, erro := in.other(e.File, e.Pos, fr)

	if erro != nil {
		return nil, erro
	}

	if erro := in.pubName(mod, e.File, e.Name, e.Pos, fr); erro != nil {
		return nil, erro
	}

	if val, isOk := mod.Env.vars[e.Name]; isOk {
		return val.val, nil
	}

	return nil, fr.errorf(e.Pos, "%s.%s is a function, call it with ()", e.File, e.Name)
}

func (in *Interp) call(c *ast.Call, env *Env, fr *frame) (Value, error) {
	var args []Value
	for _, a := range c.Args {
		v, err := in.eval(a, env, fr)
		if err != nil {
			return nil, err
		}
		args = append(args, v)
	}

	var fn *ast.Func
	var home *Module //the file func belong to

	switch callee := c.Callee.(type) {

	case *ast.Ident:
		if b, ok := builtins[callee.Name]; ok {
			return b(in, fr, c.Pos, args)
		}
		fn, home = fr.mod.Funcs[callee.Name], fr.mod

		if fn == nil {
			return nil, fr.errorf(c.Pos, "there is no function called %s", callee.Name)
		}
	case *ast.Member:
		mod, erro := in.other(callee.File, c.Pos, fr)

		if erro != nil {
			return nil, erro
		}

		if erro := in.pubName(mod, callee.File, callee.Name, c.Pos, fr); erro != nil {
			return nil, erro
		}

		fn, home = mod.Funcs[callee.Name], mod

		if fn == nil {
			return nil, fr.errorf(c.Pos, "%s.%s is not a function.", callee.File, callee.Name)
		}
	}

	if len(args) != len(fn.Params) {
		return nil, fr.errorf(c.Pos, "%s takes %d arguments, but got %d", fn.Name, len(fn.Params), len(args))
	}

	scope := newEnv(home.Env)
	for i, p := range fn.Params {

		v, ok := conform(args[i], p.Type)
		if !ok {
			return nil, fr.errorf(c.Args[i].Position(), "argument %d of %s must be %s, but this is a %s",
				i+1, fn.Name, p.Type, typeName(args[i]))
		}
		if !scope.declare(p.Name, p.Type, v) {
			return nil, fr.errorf(fn.Pos, "%s has two parameters called %s", fn.Name, p.Name)
		}
	}

	in.depth++
	defer func() {
		in.depth--
	}()

	if in.depth > maxNested {
		return nil, fr.errorf(c.Pos, "too many nested calls (is %s calling itself forever?)", fn.Name)
	}

	inner := &frame{mod: home, fn: fn}

	f, err := in.execStmts(fn.Body.Stmts, scope, inner)
	if err != nil {
		return nil, err
	}
	if fn.Ret != nil && f != flowOut {
		return nil, fr.errorf(c.Pos, "%s reached its end without out, but it must return %s", fn.Name, fn.Ret)
	}
	return inner.result, nil
}

func (in *Interp) prefix(e *ast.Prefix, env *Env, fr *frame) (Value, error) {
	v, err := in.eval(e.Right, env, fr)

	if err != nil {
		return nil, err
	}

	switch x := v.(type) {
	case bool:
		if e.Op == "!" {
			return !x, nil
		}
	case int64:
		if e.Op == "-" {
			return -x, nil
		}

	case float64:
		if e.Op == "-" {
			return -x, nil
		}
	}

	return nil, fr.errorf(e.Pos, "cannot use %s on a %s", e.Op, typeName(v))
}

func (in *Interp) infix(e *ast.Infix, env *Env, fr *frame) (Value, error) {
	left, err := in.eval(e.Left, env, fr)
	if err != nil {
		return nil, err
	}
	// && and || only evaluate the right side when the left side does not decide.
	if e.Op == "&&" || e.Op == "||" {
		l, ok := left.(bool)
		if !ok {
			return nil, fr.errorf(e.Pos, "%s needs booleans, but the left side is a %s", e.Op, typeName(left))
		}
		if (e.Op == "&&" && !l) || (e.Op == "||" && l) {
			return l, nil
		}
		right, err := in.eval(e.Right, env, fr)
		if err != nil {
			return nil, err
		}
		r, ok := right.(bool)
		if !ok {
			return nil, fr.errorf(e.Pos, "%s needs booleans, but the right side is a %s", e.Op, typeName(right))
		}
		return r, nil
	}
	right, err := in.eval(e.Right, env, fr)
	if err != nil {
		return nil, err
	}
	switch e.Op {
	case "==", "!=":
		eq, ok := equal(left, right)
		if !ok {
			return nil, fr.errorf(e.Pos, "cannot compare a %s with a %s", typeName(left), typeName(right))
		}
		return eq == (e.Op == "=="), nil
	}
	if ls, ok := left.(string); ok {
		if rs, ok := right.(string); ok && e.Op == "+" {
			return ls + rs, nil
		}
	}
	return in.arith(e, left, right, fr)
}

func (in *Interp) arith(e *ast.Infix, left, right Value, fr *frame) (Value, error) {
	li, lInt := left.(int64)
	ri, rInt := right.(int64)
	if lInt && rInt {
		switch e.Op {
		case "+":
			return li + ri, nil
		case "-":
			return li - ri, nil
		case "*":
			return li * ri, nil
		case "/", "%":
			if ri == 0 {
				return nil, fr.errorf(e.Pos, "division by zero")
			}
			if e.Op == "/" {
				return li / ri, nil
			}
			return li % ri, nil
		case "<":
			return li < ri, nil
		case ">":
			return li > ri, nil
		case "<=":
			return li <= ri, nil
		case ">=":
			return li >= ri, nil
		}
	}
	lf, lok := convertToFloat(left)
	rf, rok := convertToFloat(right)
	if lok && rok && e.Op != "%" {
		switch e.Op {
		case "+":
			return lf + rf, nil
		case "-":
			return lf - rf, nil
		case "*":
			return lf * rf, nil
		case "/":
			if rf == 0 {
				return nil, fr.errorf(e.Pos, "division by zero")
			}
			return lf / rf, nil
		case "<":
			return lf < rf, nil
		case ">":
			return lf > rf, nil
		case "<=":
			return lf <= rf, nil
		case ">=":
			return lf >= rf, nil
		}
	}
	if e.Op == "%" && (lok || rok) {
		return nil, fr.errorf(e.Pos, "%% works on ints only, not %s and %s", typeName(left), typeName(right))
	}
	hint := ""
	if e.Op == "+" {
		hint = ", use str() to join a string with something else"
	}
	return nil, fr.errorf(e.Pos, "cannot use %s on a %s and a %s%s", e.Op, typeName(left), typeName(right), hint)
}

func convertToFloat(val Value) (float64, bool) {
	switch x := val.(type) {
	case int64:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}

func equal(left, right Value) (eq, ok bool) {

	_, ln := left.(Null)
	_, rn := right.(Null)

	if ln || rn {
		return ln || rn, true
	}

	lf, lok := convertToFloat(left)
	rf, rok := convertToFloat(right)

	if lok && rok {
		li, lInt := left.(int64)
		ri, rInt := right.(int64)
		if lInt && rInt {
			return li == ri, true
		}
		return lf == rf, true
	}

	if typeName(left) != typeName(right) {
		return false, false
	}

	return left == right, true
}

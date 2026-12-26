package parser

import (
	"fmt"

	"strconv"

	"lij/ast"
	"lij/lexer"
	"lij/token"
)

const (
	LOWEST = iota
	OR
	AND
	EQUALS
	COMPARE
	SUM
	PRODUCT
	PREFIX
	CALL
)

var precedences = map[token.Type]int{
	token.OR: OR, token.AND: AND,
	token.EQ: EQUALS, token.NEQ: EQUALS,
	token.LT: COMPARE, token.GT: COMPARE, token.LTE: COMPARE, token.GTE: COMPARE,
	token.PLUS: SUM, token.MINUS: SUM,
	token.STAR: PRODUCT, token.SLASH: PRODUCT, token.PERCENT: PRODUCT,
	token.LPAREN: CALL,
}

type Error struct {
	File string
	token.Position
	Msg string
}

func (e Error) Error() string { return fmt.Sprintf("%s:%d:%d: %s", e.File, e.Line, e.Column, e.Msg) }

type Parser struct {
	file      string
	lex       *lexer.Lexer
	cur, next token.Token
	errs      []Error
	inFunc    bool
	loopDepth int
}

func New(file, src string) *Parser {
	p := &Parser{
		file: file,
		lex:  lexer.NewLexer(src),
	}
	p.advance()
	p.advance()
	return p
}

func (p *Parser) Errors() []Error { return p.errs }

func (p *Parser) advance() {
	p.cur = p.next
	p.next = p.lex.NextToken()
}

func (p *Parser) fail(pos token.Position, format string, args ...any) {
	p.errs = append(p.errs, Error{p.file, pos, fmt.Sprintf(format, args...)})
}

func describe(t token.Token) string {
	switch t.Type {
	case token.NEWLINE:
		return "the end of the line"
	case token.EOF:
		return "the end of the file"
	case token.ILLEGAL:
		return t.Literal
	}
	return fmt.Sprintf("%q", t.Literal)
}

func (p *Parser) expect(t token.Type, what string) bool {
	if p.cur.Type == t {
		p.advance()
		return true
	}
	if p.cur.Type == token.ILLEGAL {
		p.fail(p.cur.Position, "%s", p.cur.Literal)
	} else {
		p.fail(p.cur.Position, "expected %s, found %s", what, describe(p.cur))
	}
	return false
}

func (p *Parser) skipLine() {
	for p.cur.Type != token.NEWLINE && p.cur.Type != token.EOF {
		p.advance()
	}
}

func (p *Parser) skipNewlines() {
	for p.cur.Type == token.NEWLINE {
		p.advance()
	}
}

func (p *Parser) ParseProgram() *ast.Program {
	prog := &ast.Program{}
	for {
		p.skipNewlines()
		if p.cur.Type == token.EOF {
			return prog
		}
		if s := p.statement(true); s != nil {
			prog.Stmts = append(prog.Stmts, s)
		}
	}
}

func (p *Parser) statement(top bool) ast.Stmt {
	before := len(p.errs)
	s := p.statementBody(top)

	if len(p.errs) > before {
		p.skipLine()
		return nil
	}
	if p.cur.Type != token.NEWLINE && p.cur.Type != token.EOF {
		p.fail(p.cur.Position, "expected the end of the line, found %s", describe(p.cur))
		p.skipLine()
		return nil
	}
	return s
}

func (p *Parser) statementBody(top bool) ast.Stmt {
	pos := p.cur.Position
	switch p.cur.Type {
	case token.BRING:
		if !top {
			p.fail(pos, "bring can only be written at the top level of a file")
			return nil
		}
		p.advance()
		if p.cur.Type != token.STRING {
			p.fail(p.cur.Position, "expected a path that should be in quotes after bring, found %s", describe(p.cur))
			return nil
		}
		path := p.cur.Literal
		p.advance()
		return &ast.Bring{P: ast.P{Pos: pos}, Path: path}
	case token.PUB, token.LOC:
		if !top {
			p.fail(pos, "pub and loc are only supposed to be written at top level. Inside {} just write the type")
			return nil
		}

		vis := ast.Loc
		if p.cur.Type == token.PUB {
			vis = ast.Pub
		}
		p.advance()
		switch {

		case p.cur.Type == token.FUNCTION:
			return p.function(vis, pos) // <- make this function
		case p.isTypeStart():
			return p.declaration(vis)
		}
		p.fail(p.cur.Position, "expected a type or a function after pub/loc, but found %s", describe(p.cur))
		return nil

	case token.FUNCTION:
		if !top {
			p.fail(pos, "functions can only be defined at the top level of a file")
			return nil
		}
		return p.function(ast.Loc, pos)
	case token.OUT:
		return p.out()
	case token.IF:
		return p.ifStatement()
	case token.LOOP:
		return p.loop()
	case token.BREAK, token.CONTINUE:
		if p.loopDepth == 0 {
			p.fail(pos, "%s can be only used inside a loop", p.cur.Literal)
			return nil
		}
		isBreak := p.cur.Type == token.BREAK
		p.advance()
		if isBreak {
			return &ast.Break{P: ast.P{Pos: pos}}
		}
		return &ast.Continue{P: ast.P{Pos: pos}}
	case token.ELSE:
		p.fail(pos, "else without a matching if (write } else { on one line)")
		return nil
	}
	if p.isTypeStart() {
		return p.declaration(ast.Loc)
	}
	if p.cur.Type == token.IDENT && p.next.Type == token.ARROW {
		return p.assignment()
	}
	e := p.expression(LOWEST)
	if e == nil {
		return nil
	}

	if p.cur.Type == token.ILLEGAL {
		p.fail(p.cur.Position, "%s", p.cur.Literal)
		return nil
	}
	call, ok := e.(*ast.Call)
	if !ok {
		p.fail(pos, "this line does nothing, only a call or an assigment can stand alone.")
		return nil
	}
	return &ast.ExprStmt{P: ast.P{Pos: pos}, Call: call}
}

func (p *Parser) typeRef() (ast.TypeRef, bool) {
	var t ast.TypeRef

	if !p.isTypeStart() {
		p.fail(p.cur.Position, "expected a type (int,string, boolean,float,char), found %s", describe(p.cur))
		return t, false
	}
	t.Base = p.cur.Literal
	p.advance()
	if p.cur.Type == token.OR {
		p.advance()
		if p.cur.Type != token.NULL {
			p.fail(p.cur.Position, "only the form \"type || null\" is allowed, found %s after ||", describe(p.cur))
			return t, false
		}
		if t.Base == "null" {
			p.fail(p.cur.Position, "How should null || null even make sense")
			return t, false
		}
		p.advance()
		t.Nullable = true
	}
	return t, true
}

func (p *Parser) declaration(vis ast.Vis) ast.Stmt {
	pos := p.cur.Position

	typ, ok := p.typeRef()
	if !ok {
		return nil
	}
	name, ok := p.name()
	if !ok {
		return nil
	}

	if p.cur.Type != token.ARROW {
		p.fail(p.cur.Position, "a declaration needs a value, write: %s  %s -> value", typ, name)
		return nil
	}

	p.advance()
	val := p.expression(LOWEST)
	if val == nil {
		return nil
	}
	return &ast.Decl{P: ast.P{Pos: pos}, Vis: vis, Type: typ, Name: name, Value: val}
}

func (p *Parser) assignment() ast.Stmt {
	pos := p.cur.Position
	name := p.cur.Literal

	p.advance()
	p.advance()

	value := p.expression(LOWEST)
	if value == nil {
		return nil
	}

	return &ast.Assign{P: ast.P{Pos: pos}, Name: name, Value: value}
}

func (p *Parser) function(vis ast.Vis, pos token.Position) ast.Stmt {
	p.advance()

	name, isOk := p.name()

	if !isOk || !p.expect(token.LPAREN, `"(`) {
		return nil
	}

	fn := &ast.Func{P: ast.P{Pos: pos}, Vis: vis, Name: name}
	for p.cur.Type != token.RPAREN {
		typ, isOk := p.typeRef()

		if !isOk {
			return nil
		}

		pname, isOk := p.name()
		if !isOk {
			return nil
		}

		fn.Params = append(fn.Params, ast.Param{Type: typ, Name: pname})

		if p.cur.Type == token.COMMA {
			p.advance()
		} else if p.cur.Type != token.RPAREN {
			p.fail(p.cur.Position, `expected "," or ")", found %s`, describe(p.cur))
			return nil
		}
	}
	p.advance()
	if p.cur.Type == token.RETURNS {
		p.advance()
		if !p.expect(token.LPAREN, `"(" after >>`) {
			return nil
		}

		typ, isOk := p.typeRef()
		if !isOk {
			return nil
		}

		if _, isOk := p.name(); !isOk {
			return nil
		}

		if !p.expect(token.RPAREN, `")"`) {
			return nil
		}

		fn.Ret = &typ
	}

	savedFunct, savedLoop := p.inFunc, p.loopDepth

	p.inFunc, p.loopDepth = true, 0

	fn.Body = p.block()

	p.inFunc, p.loopDepth = savedFunct, savedLoop

	if fn.Body == nil {
		return nil
	}

	return fn
}

func (p *Parser) out() ast.Stmt {

	position := p.cur.Position
	if !p.inFunc {
		p.fail(position, "out can only be used inside a function")
		return nil
	}
	p.advance()
	ot := &ast.Out{P: ast.P{Pos: position}}

	if p.cur.Type != token.NEWLINE && p.cur.Type != token.EOF {
		ot.Value = p.expression(LOWEST)
		if ot.Value == nil {
			return nil
		}
	}
	return ot
}

func (p *Parser) condition() ast.Expr {
	if !p.expect(token.LPAREN, `"(" before the condition`) {
		return nil
	}

	e := p.expression(LOWEST)

	if e == nil || !p.expect(token.RPAREN, `")" after the condition`) {
		return nil
	}

	return e
}

func (p *Parser) ifStatement() ast.Stmt {
	n := &ast.If{P: ast.P{Pos: p.cur.Position}}
	p.advance()

	condition := p.condition()
	if condition == nil {
		return nil
	}

	body := p.block()

	if body == nil {
		return nil
	}

	n.Branches = append(n.Branches, ast.Branch{Cond: condition, Body: body})

	for p.cur.Type == token.ELSE {
		p.advance()
		if p.cur.Type == token.LPAREN {
			cond := p.condition()
			if cond == nil {
				return nil
			}

			body := p.block()

			if body == nil {
				return nil
			}

			n.Branches = append(n.Branches, ast.Branch{Cond: cond, Body: body})

			continue
		}

		body := p.block()

		if body == nil {
			return nil
		}

		n.Branches = append(n.Branches, ast.Branch{Body: body})

		if p.cur.Type == token.ELSE {
			p.fail(p.cur.Position, "else without () has to be the last one in the chain")
			return nil
		}
		break
	}
	return n
}

func (p *Parser) loop() ast.Stmt {
	n := &ast.Loop{P: ast.P{Pos: p.cur.Position}}

	p.advance()

	if !p.expect(token.LPAREN, `"(" after loop`) {
		return nil
	}

	var first ast.Stmt

	switch {
	case p.isTypeStart():
		first = p.declaration(ast.Loc)

		if first == nil {
			return nil
		}
	case p.cur.Type == token.IDENT && p.next.Type == token.ARROW:
		first = p.assignment()
		if first == nil {
			return nil
		}
	default:
		pos := p.cur.Position

		n.Cond = p.expression(LOWEST)
		if n.Cond == nil {
			return nil
		}

		if p.cur.Type == token.COMMA {
			p.fail(pos, "the first part of the loop(a, b, c) must be a declaration or an assignemtn")
			return nil
		}
	}

	if first != nil {
		n.Init = first

		if !p.expect(token.COMMA, `"," after the loop index`) {
			return nil
		}

		n.Cond = p.expression(LOWEST)
		if n.Cond == nil {
			return nil
		}

		if !p.expect(token.COMMA, `"," after the loop condition`) {
			return nil
		}

		if !(p.cur.Type == token.IDENT && p.next.Type == token.ARROW) {
			p.fail(p.cur.Position, "the last part of loop(a, b, c) must be an assigment like i -> i + 1")
			return nil
		}

		n.Post = p.assignment()
		if n.Post == nil {
			return nil
		}
	}

	if !p.expect(token.RPAREN, `")" after the loop header`) {
		return nil
	}

	p.loopDepth++
	n.Body = p.block()
	p.loopDepth--

	if n.Body == nil {
		return nil
	}

	return n
}

func (p *Parser) block() *ast.Block {
	blck := &ast.Block{P: ast.P{Pos: p.cur.Position}}

	if !p.expect(token.LBRACE, `"{"`) {
		return nil
	}

	for {
		p.skipNewlines()

		if p.cur.Type == token.RBRACE {
			p.advance()
			return blck
		}

		if p.cur.Type == token.EOF {
			p.fail(p.cur.Position, `expected "}" before the end of the file`)
			return nil
		}

		if s := p.statement(false); s != nil {
			blck.Stmts = append(blck.Stmts, s)
		}
	}

}

func (p *Parser) expression(prec int) ast.Expr {
	left := p.prefix()

	if left == nil {
		return nil
	}

	for {
		next, isOk := precedences[p.cur.Type]

		if !isOk || prec >= next {
			return left
		}

		if p.cur.Type == token.LPAREN {
			left = p.call(left)
		} else {
			left = p.infix(left, next)
		}

		if left == nil {
			return nil
		}
	}
}

func (p *Parser) prefix() ast.Expr {
	t := p.cur
	pos := ast.P{Pos: t.Position}

	switch t.Type {
	case token.IDENT:
		p.advance()
		if p.cur.Type == token.DOT {
			p.advance()
			if p.cur.Type != token.IDENT {
				p.fail(p.cur.Position, "expected a name after the dot, found %s", describe(p.cur))
				return nil
			}
			m := &ast.Member{P: pos, File: t.Literal, Name: p.cur.Literal}
			p.advance()
			return m
		}
		return &ast.Ident{P: pos, Name: t.Literal}

	case token.INT:
		v, err := strconv.ParseInt(t.Literal, 10, 64)

		if err != nil {
			p.fail(t.Position, "the number %s does not fit in 64 bits", t.Literal)
			return nil
		}
		p.advance()
		return &ast.IntLit{P: pos, Value: v}
	case token.FLOAT:
		v, _ := strconv.ParseFloat(t.Literal, 64)
		p.advance()
		return &ast.FloatLit{P: pos, Value: v}
	case token.STRING:
		p.advance()
		return &ast.StringLit{P: pos, Value: t.Literal}
	case token.CHAR:
		p.advance()
		r := []rune(t.Literal)[0]
		return &ast.CharLit{P: pos, Value: r}
	case token.TRUE, token.FALSE:
		p.advance()
		return &ast.BoolLit{P: pos, Value: t.Type == token.TRUE}
	case token.NULL:
		p.advance()
		return &ast.NullLit{P: pos}
	case token.BANG, token.MINUS:
		p.advance()
		right := p.expression(PREFIX)

		if right == nil {
			return nil
		}
		return &ast.Prefix{P: pos, Op: t.Literal, Right: right}
	case token.LPAREN:
		p.advance()
		e := p.expression(LOWEST)

		if e == nil || !p.expect(token.RPAREN, `")`) {
			return nil
		}
		return e
	case token.ILLEGAL:
		p.fail(t.Position, "%s", t.Literal)
		return nil
	}

	p.fail(t.Position, "expected a value, found %s", describe(t))
	return nil
}

func (p *Parser) infix(left ast.Expr, prec int) ast.Expr {
	t := p.cur

	p.advance()

	right := p.expression(prec)

	if right == nil {
		return nil
	}

	return &ast.Infix{P: ast.P{Pos: t.Position}, Op: t.Literal, Left: left, Right: right}
}

func (p *Parser) call(callee ast.Expr) ast.Expr {
	switch callee.(type) {
	case *ast.Ident, *ast.Member:
	default:
		p.fail(p.cur.Position, "only a function name can be called")
		return nil
	}

	c := &ast.Call{P: ast.P{Pos: callee.Position()}, Callee: callee}

	p.advance()

	for p.cur.Type != token.RPAREN {
		arg := p.expression(LOWEST)

		if arg == nil {
			return nil
		}

		c.Args = append(c.Args, arg)

		if p.cur.Type == token.COMMA {
			p.advance()
		} else if p.cur.Type != token.RPAREN {
			p.fail(p.cur.Position, `expected "," or ")", found %s`, describe(p.cur))
			return nil
		}
	}
	p.advance()
	return c
}
func (p *Parser) name() (string, bool) {
	if p.cur.Type != token.IDENT {
		p.fail(p.cur.Position, "expected a name, but found %s", describe(p.cur))
		return "", false
	}

	if token.SystemNames[p.cur.Literal] {
		p.fail(p.cur.Position, "%s  is a built-in name/method and cannot be redefined", p.cur.Literal)
		return "", false
	}

	n := p.cur.Literal
	p.advance()
	return n, true
}

func (p *Parser) isTypeStart() bool {
	return p.cur.Type == token.TYPE || (p.cur.Type == token.NULL && p.next.Type != token.NEWLINE)
}

//implement expression

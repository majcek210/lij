package lexer

import (
	"unicode/utf8"

	"lij/token"
)

// file for text to > tokens

type Lexer struct {
	src          string
	position     int
	line, column int
	last         token.Type
	parens       int // so we count how many open are left
}

// new constructor
func NewLexer(src string) *Lexer {
	return &Lexer{
		src:    src,
		line:   1,
		column: 1,
		last:   token.NEWLINE,
	}
}

func continues(tokn token.Type) bool {
	switch tokn {
	case token.NEWLINE, token.ARROW, token.RETURNS, token.COMMA, token.LPAREN, token.LBRACE, token.PLUS, token.MINUS, token.STAR, token.SLASH, token.PERCENT, token.BANG, token.EQ, token.NEQ, token.LT, token.GT, token.LTE, token.GTE, token.AND, token.OR:
		return true
	}
	return false
}

func (l *Lexer) advance() byte {
	char := l.src[l.position]
	l.position++
	if char == '\n' {
		l.line++
		l.column = 1
	} else {
		l.column++
	}
	return char
}

func (l *Lexer) peek(n int) byte {
	if l.position+n >= len(l.src) {
		return 0
	}
	return l.src[l.position+n]
}

func (l *Lexer) make(tokn token.Type, literal string, position token.Position) token.Token {
	l.last = tokn
	return token.Token{
		Type:     tokn,
		Literal:  literal,
		Position: position,
	}
}

func (l *Lexer) NextToken() token.Token {
	for {

		for l.position < len(l.src) {
			char := l.peek(0)

			if char == ' ' || char == '\t' || char == '\r' {
				l.advance()
			} else if char == '#' && l.peek(1) == '#' {
				for l.position < len(l.src) && l.peek(0) != '\n' {
					l.advance()
				}
			} else {
				break
			}
		}
		p := token.Position{Line: l.line, Column: l.column}

		if l.position >= len(l.src) {
			if l.last != token.NEWLINE && (!continues(l.last) || l.parens > 0) {
				return l.make(token.NEWLINE, "\\n", p)
			}
			return l.make(token.EOF, "", p)
		}
		char := l.peek(0)

		if char == '\n' {
			l.advance()
			if continues(l.last) || l.parens > 0 {
				continue // no new line
			}
			return l.make(token.NEWLINE, "\\n", p)
		}
		return l.lexOne(char, p)
	}
}

func (l *Lexer) two(second byte, yes, no token.Type, position token.Position) token.Token {
	first := l.advance()

	if second != 0 && l.peek(0) == second {
		l.advance()
		return l.make(yes, string(first)+string(second), position)
	}
	return l.make(no, string(first), position)
}

func (l *Lexer) lexOne(char byte, position token.Position) token.Token {
	switch {
	case isLetter(char):
		start := l.position
		for isLetter(l.peek(0)) || isDigit(l.peek(0)) {
			l.advance()
		}
		word := l.src[start:l.position]
		return l.make(token.Lookup(word), word, position)
	case isDigit(char):
		start := l.position
		for isDigit(l.peek(0)) {
			l.advance()
		}

		if l.peek(0) == '.' && isDigit(l.peek(1)) {
			l.advance()
			for isDigit(l.peek(0)) {
				l.advance()
			}
			return l.make(token.FLOAT, l.src[start:l.position], position)
		}
		return l.make(token.INT, l.src[start:l.position], position)
	case char == '"':
		return l.quoted('"', token.STRING, position)
	case char == '\'':
		return l.quoted('\'', token.CHAR, position)
	}
	switch char {
	case '-':
		return l.two('>', token.ARROW, token.MINUS, position)
	case '>':
		l.advance()
		switch l.peek(0) {
		case '>':
			l.advance()
			return l.make(token.RETURNS, ">>", position)
		case '=':
			l.advance()
			return l.make(token.GTE, ">=", position)
		}
		return l.make(token.GT, ">", position)

	case '<':
		return l.two('=', token.LTE, token.LT, position)
	case '!':
		return l.two('=', token.NEQ, token.BANG, position)
	case '=':
		if l.peek(1) == '=' {
			return l.two('=', token.EQ, token.EQ, position)
		}
		l.advance()
		return l.make(token.ILLEGAL, "use -> to assign and == to compare", position)
	case '&':
		if l.peek(1) == '&' {
			return l.two('&', token.AND, token.AND, position)
		}
		l.advance()
		return l.make(token.ILLEGAL, "a single & is not an operator, did you mean &&", position)
	case '|':
		if l.peek(1) == '|' {
			return l.two('|', token.OR, token.OR, position)
		}
		l.advance()
		return l.make(token.ILLEGAL, "a single | is not an operator, did you mean ||?", position)
	case '+':
		l.advance()
		return l.make(token.PLUS, "+", position)
	case '*':
		l.advance()
		return l.make(token.STAR, "*", position)
	case '/':
		l.advance()
		return l.make(token.SLASH, "/", position)
	case '%':
		l.advance()
		return l.make(token.PERCENT, "%", position)
	case '(':
		l.advance()
		l.parens++
		return l.make(token.LPAREN, "(", position)
	case ')':
		l.advance()
		if l.parens > 0 {
			l.parens--
		}
		return l.make(token.RPAREN, ")", position)
	case '{':
		l.advance()
		return l.make(token.LBRACE, "{", position)
	case '}':
		l.advance()
		return l.make(token.RBRACE, "}", position)
	case ',':
		l.advance()
		return l.make(token.COMMA, ",", position)
	case '.':
		l.advance()
		return l.make(token.DOT, ".", position)
	}

	_, size := utf8.DecodeRuneInString(l.src[l.position:])
	for i := 0; i < size; i++ {
		l.advance()
	}

	return l.make(token.ILLEGAL, "unexpected character", position)

}

func (l *Lexer) quoted(quote byte, kind token.Type, p token.Position) token.Token {
	l.advance() // opening quote
	var out []byte
	for {
		if l.position >= len(l.src) || l.peek(0) == '\n' {
			return l.make(token.ILLEGAL, "unterminated "+string(kind), p)
		}
		c := l.advance()
		if c == quote {
			break
		}
		if c == '\\' {
			if l.position >= len(l.src) {
				return l.make(token.ILLEGAL, "unterminated "+string(kind), p)
			}
			switch e := l.advance(); e {
			case 'n':
				out = append(out, '\n')
			case 't':
				out = append(out, '\t')
			case '"', '\'', '\\':
				out = append(out, e)
			default:
				return l.make(token.ILLEGAL, "unknown escape \\"+string(e), p)
			}
			continue
		}
		out = append(out, c)
	}
	if kind == token.CHAR && utf8.RuneCount(out) != 1 {
		return l.make(token.ILLEGAL, "a char must hold exactly one character", p)
	}
	return l.make(kind, string(out), p)
}

func isLetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_'
}
func isDigit(c byte) bool { return c >= '0' && c <= '9' }

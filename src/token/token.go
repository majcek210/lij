package token

type Type string

const (
	ILLEGAL Type = "ILLEGAL"
	EOF     Type = "EOF"
	NEWLINE Type = "NEWLINE"

	IDENT  Type = "IDENT"
	INT    Type = "INT"
	FLOAT  Type = "FLOAT"
	STRING Type = "STRING"
	CHAR   Type = "CHAR"

	ARROW   Type = "->"
	RETURNS Type = ">>"

	PLUS    Type = "+"
	MINUS   Type = "-"
	STAR    Type = "*"
	SLASH   Type = "/"
	PERCENT Type = "%"
	BANG    Type = "!"
	EQ      Type = "=="
	NEQ     Type = "!="
	LT      Type = "<"
	GT      Type = ">"
	LTE     Type = "<="
	GTE     Type = ">="
	AND     Type = "&&"
	OR      Type = "||"

	LPAREN Type = "("
	RPAREN Type = ")"

	LBRACE Type = "{"
	RBRACE Type = "}"
	COMMA  Type = ","
	DOT    Type = "."

	// stuff we use in the lang
	BRING    Type = "bring"
	PUB      Type = "pub"
	LOC      Type = "loc"
	FUNCTION Type = "function"
	OUT      Type = "out"
	IF       Type = "if"
	ELSE     Type = "else"
	LOOP     Type = "loop"
	BREAK    Type = "break"
	CONTINUE Type = "continue"
	TRUE     Type = "true"
	FALSE    Type = "false"
	NULL     Type = "null"
	TYPE     Type = "type"
)

type Position struct {
	Line, Column int
}

type Token struct {
	Type
	Literal string
	Position
}

var keywords = map[string]Type{
	"bring": BRING, "pub": PUB, "loc": LOC, "function": FUNCTION,
	"out": OUT, "if": IF, "else": ELSE, "loop": LOOP,
	"break": BREAK, "continue": CONTINUE,
	"true": TRUE, "false": FALSE, "null": NULL,
	"int": TYPE, "string": TYPE, "boolean": TYPE, "float": TYPE, "char": TYPE,
}

func Lookup(word string) Type {
	if t, ok := keywords[word]; ok {
		return t
	}
	return IDENT
}

var SystemNames = map[string]bool{
	"print": true, "println": true, "warn": true, "error": true, "str": true,
}

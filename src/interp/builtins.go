package interp

import (
	"fmt"
	"strconv"
	"strings"

	"lij/token"
)

type builtin func(in *Interp, frame *frame, position token.Position, args []Value) (Value, error)

var builtins map[string]builtin

func init() {
	builtins = map[string]builtin{
		"print":   printFn(false),
		"println": printFn(true),
		"warn":    warn,
		"error":   throw,

		"str": str,
	}
}

func oneString(name string, frame *frame, position token.Position, args []Value) (string, error) {
	if len(args) != 1 {
		return "", frame.errorf(position, "%s takes 1 value, but got %d", name, len(args))
	}

	str, isOk := args[0].(string)

	if !isOk {
		return "", frame.errorf(position, "%s takes a string, but this is a %s (use str() to convert it)", name, typeName(args[0]))
	}

	return str, nil
}

func printFn(newline bool) builtin {
	name := "print"
	if newline {
		name = "println"
	}
	return func(in *Interp, fr *frame, position token.Position, args []Value) (Value, error) {
		str, erro := oneString(name, fr, position, args)

		if erro != nil {
			return nil, erro
		}

		if newline {
			str += "\n"
		}
		fmt.Fprint(in.Stdout, str)
		return nil, nil
	}
}

func str(in *Interp, fr *frame, position token.Position, args []Value) (Value, error) {
	if len(args) != 1 {
		return nil, fr.errorf(position, "str takes 1 value but got %d", len(args))
	}

	switch v := args[0].(type) {
	case int64:
		return strconv.FormatInt(v, 10), nil
	case float64:
		stri := strconv.FormatFloat(v, 'f', -1, 64)

		if !strings.Contains(stri, ".") {
			stri += ".0"
		}
		return stri, nil
	case bool:
		return strconv.FormatBool(v), nil
	case rune:
		return string(v), nil
	case string:
		return v, nil
	case Null:
		return "null", nil
	}
	return nil, fr.errorf(position, "str cannot convert %s", typeName(args[0]))
}

func warn(in *Interp, fr *frame, pos token.Position, args []Value) (Value, error) {
	str, erro := oneString("warn", fr, pos, args)

	if erro != nil {
		return nil, erro
	}

	fmt.Fprintf(in.Stderr, "warn: %s (%s:%d)\n", str, fr.mod.Path, pos.Line)
	return nil, nil
}

func throw(in *Interp, frame *frame, pos token.Position, args []Value) (Value, error) {
	str, erro := oneString("error", frame, pos, args)

	if erro != nil {
		return nil, erro
	}

	return nil, &Error{Thrown: true, File: frame.mod.Path, Line: pos.Line, Column: pos.Column, Msg: str}
}

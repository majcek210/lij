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
		"str":     str,
	}
}

func printFn(newline bool) builtin {
	name := "print"
	if newline {
		name = "println"
	}
	return func(in *Interp, fr *frame, position token.Position, args []Value) (Value, error) {
		if len(args) != 1 {
			return nil, fr.errorf(position, "%s takes 1 value, but got %d", name, len(args))
		}
		s, ok := args[0].(string)
		if !ok {
			return nil, fr.errorf(position, "%s takes a string, but this is a %s (use str() to convert it)", name, typeName(args[0]))
		}
		if newline {
			s += "\n"
		}
		fmt.Fprint(in.Stdout, s)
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
	case string:
		return v, nil
	}
	return nil, fr.errorf(position, "str cannot convert %s", typeName(args[0]))
}

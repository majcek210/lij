package main

import (
	"fmt"

	"lij/interp"
	"os"
)

const usage = `usage:
  lij run file.lij     run the file`

func main() {
	if len(os.Args) != 3 || os.Args[1] != "run" {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	in := interp.New(os.Stdout, os.Stderr)
	if err := in.Run(os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

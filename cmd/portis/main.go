package main

import (
	"fmt"
	"io"
	"os"
)

const helpText = `Portis command-line tools

Usage:
  portis --help    Show this help
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || (len(args) == 1 && isHelp(args[0])) {
		if _, err := io.WriteString(stdout, helpText); err != nil {
			fmt.Fprintln(stderr, "portis: could not write help")
			return 1
		}
		return 0
	}

	fmt.Fprintln(stderr, "portis: unexpected arguments; see portis --help")
	return 2
}

func isHelp(arg string) bool {
	return arg == "--help" || arg == "-h" || arg == "help"
}

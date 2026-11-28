//go:build !windows

package main

import (
	"fmt"
	"io"
)

func runClient(_ []string, _ io.Reader, _, stderr io.Writer) int {
	fmt.Fprintln(stderr, "portis: this command requires Portis Desktop on Windows")
	return 1
}

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ai-doubao/Portis-Go/internal/request"
)

const helpText = `Portis command-line tools

Usage:
  portis --help               Show this help
  portis preview [request]    Print the host alias and command as JSON

Without a request argument, preview reads one UTF-8 request from stdin.
Preview does not look up hosts, open SSH, or run commands.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 || (len(args) == 1 && isHelp(args[0])) {
		if _, err := io.WriteString(stdout, helpText); err != nil {
			fmt.Fprintln(stderr, "portis: could not write help")
			return 1
		}
		return 0
	}
	if args[0] == "preview" && len(args) <= 2 {
		return preview(args[1:], stdin, stdout, stderr)
	}

	fmt.Fprintln(stderr, "portis: unexpected arguments; see portis --help")
	return 2
}

func preview(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	var line string
	if len(args) == 1 {
		line = args[0]
	} else {
		// Allow a trailing CRLF plus a sentinel byte to detect oversized input.
		data, err := io.ReadAll(io.LimitReader(stdin, request.MaxBytes+3))
		if err != nil {
			fmt.Fprintln(stderr, "portis: could not read the request")
			return 1
		}
		line = string(data)
		if withoutLF, ok := strings.CutSuffix(line, "\n"); ok {
			line = strings.TrimSuffix(withoutLF, "\r")
		}
	}

	parsed, err := request.Parse(line)
	if err != nil {
		fmt.Fprintln(stderr, "portis:", err)
		return 2
	}
	if err := json.NewEncoder(stdout).Encode(parsed); err != nil {
		fmt.Fprintln(stderr, "portis: could not write the preview")
		return 1
	}
	return 0
}

func isHelp(arg string) bool {
	return arg == "--help" || arg == "-h" || arg == "help"
}

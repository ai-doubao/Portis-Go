package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ai-doubao/Portis-Go/internal/request"
)

var version = "dev"

const helpText = `Portis command-line tools

Usage:
  portis --help               Show this help
  portis --version            Print the version
  portis preview [request]    Read a request without sending it
  portis setup [profile]      Save a pairing key from Portis Desktop
  portis request [request]    Ask Portis Desktop to approve and run a request
  portis mcp [profile]        Serve Portis tools over MCP stdio

Omit the request argument to read one UTF-8 request from stdin.
Setup and MCP use the default profile when no profile is given.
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
	if len(args) == 1 && args[0] == "--version" {
		if _, err := fmt.Fprintln(stdout, version); err != nil {
			fmt.Fprintln(stderr, "portis: could not write the version")
			return 1
		}
		return 0
	}
	if len(args) <= 2 {
		switch args[0] {
		case "preview":
			return preview(args[1:], stdin, stdout, stderr)
		case "setup", "request", "mcp":
			return runClient(args, stdin, stdout, stderr)
		}
	}

	fmt.Fprintln(stderr, "portis: unexpected arguments; see portis --help")
	return 2
}

func requestLine(args []string, stdin io.Reader) (string, error) {
	if len(args) == 1 {
		return args[0], nil
	}
	// Allow a trailing CRLF plus a sentinel byte to detect oversized input.
	data, err := io.ReadAll(io.LimitReader(stdin, request.MaxBytes+3))
	if err != nil {
		return "", err
	}
	line := string(data)
	if withoutLF, ok := strings.CutSuffix(line, "\n"); ok {
		line = strings.TrimSuffix(withoutLF, "\r")
	}
	return line, nil
}

func preview(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	line, err := requestLine(args, stdin)
	if err != nil {
		fmt.Fprintln(stderr, "portis: could not read the request")
		return 1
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

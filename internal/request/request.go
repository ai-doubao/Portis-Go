// Package request reads one Portis tool request without resolving a host or running a command.
package request

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const prefix = "[remote ssh]["

// MaxBytes is the limit on a request before any transport line ending.
const MaxBytes = 16 * 1024

// Request holds the alias as entered and the command as opaque text.
type Request struct {
	Host    string `json:"host"`
	Command string `json:"command"`
}

// Parse reads [remote ssh][alias] command. Inside an alias, \] and \\ encode
// literal closing brackets and backslashes. Only the first space after the
// closing bracket is syntax; every subsequent byte belongs to the command.
func Parse(line string) (Request, error) {
	if len(line) > MaxBytes {
		return Request{}, fmt.Errorf("request exceeds %d bytes", MaxBytes)
	}
	if !utf8.ValidString(line) {
		return Request{}, errors.New("request must be valid UTF-8")
	}
	if strings.IndexFunc(line, invalidLineRune) >= 0 {
		return Request{}, errors.New("expected one line without directional markers or control characters other than tabs")
	}
	rest, ok := strings.CutPrefix(line, prefix)
	if !ok {
		return Request{}, errors.New("request must start with [remote ssh][")
	}

	var host strings.Builder
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case ']':
			name := host.String()
			if strings.TrimSpace(name) == "" || strings.IndexFunc(name, unicode.IsControl) >= 0 {
				return Request{}, errors.New("expected a nonblank host alias without control characters")
			}
			command, ok := strings.CutPrefix(rest[i+1:], " ")
			if !ok || strings.TrimSpace(command) == "" {
				return Request{}, errors.New("expected a space and a nonblank command after the alias")
			}
			return Request{Host: name, Command: command}, nil
		case '\\':
			i++
			if i == len(rest) || (rest[i] != ']' && rest[i] != '\\') {
				return Request{}, errors.New(`use \] or \\ for a literal closing bracket or backslash in the alias`)
			}
		}
		host.WriteByte(rest[i])
	}
	return Request{}, errors.New("missing closing bracket after the host alias")
}

func invalidLineRune(r rune) bool {
	return (r != '\t' && unicode.IsControl(r)) || unicode.Is(unicode.Bidi_Control, r) || r == '\u2028' || r == '\u2029'
}

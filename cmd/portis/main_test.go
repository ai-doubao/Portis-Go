package main

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/ai-doubao/Portis-Go/internal/request"
)

func TestRunHelp(t *testing.T) {
	for _, args := range [][]string{nil, {"--help"}, {"-h"}, {"help"}} {
		var stdout, stderr bytes.Buffer
		if code := run(args, strings.NewReader(""), &stdout, &stderr); code != 0 {
			t.Errorf("run(%q) = %d, want 0", args, code)
		}
		if !strings.Contains(stdout.String(), "portis preview") || stderr.Len() != 0 {
			t.Errorf("run(%q): stdout = %q, stderr = %q", args, &stdout, &stderr)
		}
	}
}

func TestRunUnexpectedArguments(t *testing.T) {
	for _, args := range [][]string{{"not-a-command"}, {"--help", "extra"}, {"preview", "first", "extra"}} {
		var stdout, stderr bytes.Buffer
		if code := run(args, strings.NewReader(""), &stdout, &stderr); code != 2 {
			t.Errorf("run(%q) = %d, want 2", args, code)
		}
		if stdout.Len() != 0 || !strings.Contains(stderr.String(), "portis --help") {
			t.Errorf("run(%q): stdout = %q, stderr = %q", args, &stdout, &stderr)
		}
	}
}

func TestRunHelpWithBrokenStdout(t *testing.T) {
	var stderr bytes.Buffer
	if code := run(nil, strings.NewReader(""), brokenWriter{}, &stderr); code != 1 {
		t.Fatalf("run returned %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "could not write help") {
		t.Errorf("stderr = %q, want a help write error", &stderr)
	}
}

func TestRunPreview(t *testing.T) {
	const line = `[remote ssh][研发 / Dev #01] printf '%s\n' "$PWD"  `
	const command = `printf '%s\n' "$PWD"  `
	for _, tc := range []struct {
		name  string
		args  []string
		input string
	}{
		{"argument", []string{"preview", line}, "unused input"},
		{"stdin without newline", []string{"preview"}, line},
		{"stdin LF", []string{"preview"}, line + "\n"},
		{"stdin CRLF", []string{"preview"}, line + "\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tc.args, strings.NewReader(tc.input), &stdout, &stderr); code != 0 || stderr.Len() != 0 {
				t.Fatalf("exit=%d, stderr=%q", code, &stderr)
			}
			var got map[string]string
			if err := json.Unmarshal(stdout.Bytes(), &got); err != nil || len(got) != 2 || got["host"] != "研发 / Dev #01" || got["command"] != command {
				t.Errorf("preview = %s, error = %v", &stdout, err)
			}
		})
	}
}

func TestRunPreviewInputLimits(t *testing.T) {
	const prefix = "[remote ssh][dev01] "
	atLimit := prefix + strings.Repeat("x", request.MaxBytes-len(prefix))
	for _, tc := range []struct {
		name, input string
		want        int
	}{
		{"max with CRLF", atLimit + "\r\n", 0},
		{"too long with CRLF", atLimit + "x\r\n", 2},
		{"extra line", prefix + "pwd\n" + prefix + "pwd\n", 2},
		{"empty", "", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := run([]string{"preview"}, strings.NewReader(tc.input), &stdout, &stderr); got != tc.want {
				t.Fatalf("exit=%d, want %d; stderr=%q", got, tc.want, &stderr)
			}
			if tc.want != 0 && (stdout.Len() != 0 || stderr.Len() == 0) {
				t.Error("invalid input must report an error on stderr without previewing on stdout")
			}
		})
	}
}

func TestRunPreviewIO(t *testing.T) {
	var stderr bytes.Buffer
	if code := run([]string{"preview"}, brokenReader{}, io.Discard, &stderr); code != 1 || !strings.Contains(stderr.String(), "could not read") {
		t.Errorf("read error: exit=%d, stderr=%q", code, &stderr)
	}
	stderr.Reset()
	if code := run([]string{"preview", "[remote ssh][dev01] pwd"}, strings.NewReader(""), brokenWriter{}, &stderr); code != 1 || !strings.Contains(stderr.String(), "could not write") {
		t.Errorf("write error: exit=%d, stderr=%q", code, &stderr)
	}
}

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, io.ErrClosedPipe }

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

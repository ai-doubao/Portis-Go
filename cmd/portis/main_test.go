package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestRunHelp(t *testing.T) {
	for _, args := range [][]string{nil, {"--help"}, {"-h"}, {"help"}} {
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != 0 {
			t.Errorf("run(%q) = %d, want 0", args, code)
		}
		if !strings.Contains(stdout.String(), "portis --help") || stderr.Len() != 0 {
			t.Errorf("run(%q): stdout = %q, stderr = %q", args, &stdout, &stderr)
		}
	}
}

func TestRunUnexpectedArguments(t *testing.T) {
	for _, args := range [][]string{{"not-a-command"}, {"--help", "extra"}} {
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != 2 {
			t.Errorf("run(%q) = %d, want 2", args, code)
		}
		if stdout.Len() != 0 || !strings.Contains(stderr.String(), "portis --help") {
			t.Errorf("run(%q): stdout = %q, stderr = %q", args, &stdout, &stderr)
		}
	}
}

func TestRunHelpWithBrokenStdout(t *testing.T) {
	var stderr bytes.Buffer
	if code := run(nil, brokenWriter{}, &stderr); code != 1 {
		t.Fatalf("run returned %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "could not write help") {
		t.Errorf("stderr = %q, want a help write error", &stderr)
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

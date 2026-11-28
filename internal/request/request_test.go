package request

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	cases := []struct {
		line string
		want Request
	}{
		{"[remote ssh][dev01] pwd", Request{Host: "dev01", Command: "pwd"}},
		{`[remote ssh][研发 / Dev #01]  printf '%s\n' "$PWD"  `, Request{Host: "研发 / Dev #01", Command: ` printf '%s\n' "$PWD"  `}},
		{`[remote ssh][lab[west\]\\edge] pwd`, Request{Host: `lab[west]\edge`, Command: "pwd"}},
		{"[remote ssh][ dev ] printf\t%s hello", Request{Host: " dev ", Command: "printf\t%s hello"}},
	}
	for _, tc := range cases {
		got, err := Parse(tc.line)
		if err != nil || got != tc.want {
			t.Errorf("Parse(%q) = %+v, %v; want %+v", tc.line, got, err, tc.want)
		}
	}
}

func TestParseRejectsInvalidInput(t *testing.T) {
	cases := map[string]string{
		"not a tool request": "pwd",
		"wrong prefix":       "[Remote SSH][dev01] pwd",
		"leading text":       " [remote ssh][dev01] pwd",
		"blank alias":        "[remote ssh][ ] pwd",
		"tab in alias":       "[remote ssh][dev\t01] pwd",
		"missing close":      "[remote ssh][dev01 pwd",
		"invalid escape":     `[remote ssh][dev\q] pwd`,
		"unfinished escape":  `[remote ssh][dev\`,
		"missing separator":  "[remote ssh][dev01]pwd",
		"empty command":      "[remote ssh][dev01] ",
		"blank command":      "[remote ssh][dev01] \t ",
		"second line":        "[remote ssh][dev01] pwd\nuname",
		"line separator":     "[remote ssh][dev01] pwd\u2028uname",
		"direction marker":   "[remote ssh][dev01] pwd\u202E",
		"carriage return":    "[remote ssh][dev01] pwd\r",
		"NUL":                "[remote ssh][dev01] pwd\x00",
		"invalid UTF-8":      "[remote ssh][\xff] pwd",
	}
	for name, line := range cases {
		t.Run(name, func(t *testing.T) {
			if got, err := Parse(line); err == nil || got != (Request{}) {
				t.Errorf("Parse(%q) = %+v, %v; want an empty request and an error", line, got, err)
			}
		})
	}
}

func TestParseByteLimit(t *testing.T) {
	start := "[remote ssh][研发] "
	line := start + strings.Repeat("x", MaxBytes-len(start))
	if _, err := Parse(line); err != nil {
		t.Fatalf("request at the limit: %v", err)
	}
	if _, err := Parse(line + "x"); err == nil {
		t.Fatal("accepted a request beyond the byte limit")
	}
}

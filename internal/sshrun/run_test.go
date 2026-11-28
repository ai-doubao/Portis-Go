package sshrun

import (
	"bytes"
	"reflect"
	"testing"
)

func TestArgumentsKeepRemoteCommandTogether(t *testing.T) {
	target := Target{Address: "::1", User: "dev", Port: 2200}
	command := `printf '%s\n' "$PWD"  `
	got := (Client{}).arguments(target, command)
	want := []string{"-l", "dev", "-p", "2200", "--", "::1", command}
	if !reflect.DeepEqual(got[len(got)-len(want):], want) {
		t.Errorf("got %q, want suffix %q", got, want)
	}
	if got[0] != "-F" || got[1] != "NUL" {
		t.Error("OpenSSH must skip configuration files")
	}
}

func TestTargetRejectsOptionsAndInvalidPorts(t *testing.T) {
	for _, target := range []Target{
		{Address: "-F", User: "dev", Port: 22},
		{Address: "host -oBatchMode=no", User: "dev", Port: 22},
		{Address: "localhost", User: "-root", Port: 22},
		{Address: "localhost", User: "dev", Port: 0},
		{Address: "localhost", User: "dev", Port: 65536},
		{Address: "localhost", User: "dev", Port: 22, IdentityFile: "key"},
	} {
		if err := target.Validate(); err == nil {
			t.Errorf("accepted invalid target %+v", target)
		}
	}
	for _, addr := range []string{"dev.example.com", "127.0.0.1", "2001:db8::1"} {
		if err := (Target{Address: addr, User: "dev", Port: 22}).Validate(); err != nil {
			t.Errorf("rejected %q: %v", addr, err)
		}
	}
}

func TestOutputLimit(t *testing.T) {
	var got output
	data := bytes.Repeat([]byte("x"), outputLimit)
	if n, err := got.Write(data); n != len(data) || err != nil || got.truncated {
		t.Fatalf("exact limit: n=%d err=%v truncated=%v", n, err, got.truncated)
	}
	if n, err := got.Write([]byte("tail")); n != 4 || err != nil || !got.truncated || got.text() != string(data) {
		t.Fatalf("overflow: n=%d err=%v truncated=%v len=%d", n, err, got.truncated, len(got.text()))
	}
}

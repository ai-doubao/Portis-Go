//go:build !windows

package sshrun

import (
	"errors"
	"os/exec"
)

func New() (Client, error) {
	return Client{}, errors.New("Portis remote execution requires Windows OpenSSH")
}

func hideWindow(*exec.Cmd) {}

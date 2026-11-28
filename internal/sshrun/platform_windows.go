package sshrun

import (
	"errors"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

func New() (Client, error) {
	// Use the system copy even if another ssh.exe appears earlier on PATH.
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return Client{}, errors.New("could not locate the Windows system directory")
	}
	return Client{path: filepath.Join(dir, "OpenSSH", "ssh.exe")}, nil
}

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}

package sshrun

import (
	"context"
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const outputLimit = 8 * 1024

// Result carries the original exit status and a bounded preview of each stream.
type Result struct {
	ExitCode        *int   `json:"exitCode,omitempty"`
	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	StdoutTruncated bool   `json:"stdoutTruncated"`
	StderrTruncated bool   `json:"stderrTruncated"`
}

type Client struct {
	path           string
	knownHostsFile string
}

// WithKnownHostsFile uses a dedicated local trust file in place of the Windows user's file.
func (c Client) WithKnownHostsFile(path string) (Client, error) {
	if !localAbsolutePath(path) {
		return Client{}, errors.New("the Portis known_hosts file requires an absolute local path")
	}
	c.knownHostsFile = path
	return c, nil
}

func (c Client) Execute(ctx context.Context, target Target, command string) (Result, error) {
	if err := target.Validate(); err != nil {
		return Result{}, err
	}
	if strings.TrimSpace(command) == "" || strings.IndexByte(command, 0) >= 0 {
		return Result{}, errors.New("expected a nonblank remote command")
	}
	cmd := exec.CommandContext(ctx, c.path, c.arguments(target, command)...)
	hideWindow(cmd)
	cmd.WaitDelay = 2 * time.Second
	stdout, stderr := &output{}, &output{}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	err := cmd.Run()
	result := Result{
		Stdout: stdout.text(), Stderr: stderr.text(),
		StdoutTruncated: stdout.truncated, StderrTruncated: stderr.truncated,
	}
	if ctx.Err() != nil {
		return result, ctx.Err()
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return result, errors.New("could not run Windows OpenSSH; check that the OpenSSH Client is installed")
	}
	code := cmd.ProcessState.ExitCode()
	result.ExitCode = &code
	return result, nil
}

func (c Client) arguments(target Target, command string) []string {
	// A dedicated connection skips SSH config directives such as ProxyCommand,
	// RemoteCommand, and Match exec. The Windows agent and known_hosts still apply.
	args := []string{
		"-F", "NUL", "-n", "-T",
		"-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=yes", "-o", "UpdateHostKeys=no",
		"-o", "ClearAllForwardings=yes", "-o", "ForwardAgent=no",
		"-o", "ConnectTimeout=10", "-o", "ServerAliveInterval=15", "-o", "ServerAliveCountMax=2",
		"-l", target.User, "-p", strconv.Itoa(target.Port),
	}
	if target.IdentityFile != "" {
		args = append(args, "-o", "IdentitiesOnly=yes", "-i", target.IdentityFile)
	}
	if c.knownHostsFile != "" {
		args = append(args, "-o", `UserKnownHostsFile="`+c.knownHostsFile+`"`, "-o", "GlobalKnownHostsFile=NUL")
	}
	return append(args, "--", target.Address, command)
}

type output struct {
	data      []byte
	truncated bool
}

func (o *output) Write(p []byte) (int, error) {
	space := outputLimit - len(o.data)
	o.data = append(o.data, p[:min(len(p), space)]...)
	o.truncated = o.truncated || len(p) > space
	return len(p), nil
}

func (o *output) text() string {
	return strings.ToValidUTF8(string(o.data), "\uFFFD")
}

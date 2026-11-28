package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"github.com/ai-doubao/Portis-Go/internal/credential"
	"github.com/ai-doubao/Portis-Go/internal/ipc"
	"github.com/ai-doubao/Portis-Go/internal/request"
	"github.com/ai-doubao/Portis-Go/internal/toolserver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/term"
)

func runClient(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	profile := "default"
	if args[0] != "request" && len(args) == 2 {
		profile = args[1]
	}
	path, err := credential.Path(profile)
	if err != nil {
		fmt.Fprintln(stderr, "portis:", err)
		return 2
	}
	client, err := ipc.Connect()
	if err != nil {
		fmt.Fprintln(stderr, "portis:", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	load := func() (string, error) { return credential.Load(path) }
	switch args[0] {
	case "setup":
		if err := setupKey(ctx, client, path, stdin, stdout); err != nil {
			fmt.Fprintln(stderr, "portis:", err)
			return 1
		}
		fmt.Fprintln(stdout, "Paired with Portis Desktop.")
	case "request":
		return sendRequest(ctx, client, load, args[1:], stdin, stdout, stderr)
	case "mcp":
		server := toolserver.New(version, client, load)
		reader, ok := stdin.(io.ReadCloser)
		if !ok {
			reader = io.NopCloser(stdin)
		}
		transport := &mcp.IOTransport{Reader: reader, Writer: writeCloser{stdout}}
		if err := server.Run(ctx, transport); err != nil && ctx.Err() == nil {
			fmt.Fprintln(stderr, "portis: MCP session ended with an error")
			return 1
		}
	}
	return 0
}

func setupKey(ctx context.Context, client ipc.Client, path string, stdin io.Reader, stdout io.Writer) error {
	var data []byte
	var err error
	if f, ok := stdin.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		fmt.Fprint(stdout, "Paste the pairing key from Portis Desktop and press Enter: ")
		data, err = term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(stdout)
	} else {
		data, err = io.ReadAll(io.LimitReader(stdin, 128))
	}
	if err != nil || len(data) >= 128 {
		return errors.New("could not read a pairing key")
	}
	defer clear(data)
	key := strings.TrimSpace(string(data))
	if !credential.ValidKey(key) {
		return errors.New("that is not a Portis pairing key")
	}
	resp, err := client.Hosts(ctx, key)
	if err != nil {
		return err
	}
	if resp.Status != "ok" {
		return errors.New("the desktop did not accept this pairing key")
	}
	return credential.Save(path, key)
}

func sendRequest(ctx context.Context, client ipc.Client, load func() (string, error), args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	line, err := requestLine(args, stdin)
	if err != nil {
		fmt.Fprintln(stderr, "portis: could not read the request")
		return 1
	}
	if _, err := request.Parse(line); err != nil {
		fmt.Fprintln(stderr, "portis:", err)
		return 2
	}
	key, err := load()
	if err != nil {
		fmt.Fprintln(stderr, "portis:", err)
		return 1
	}
	resp, err := client.Run(ctx, key, line)
	if err != nil {
		fmt.Fprintln(stderr, "portis:", err)
		return 1
	}
	if err := json.NewEncoder(stdout).Encode(resp); err != nil {
		fmt.Fprintln(stderr, "portis: could not write the response")
		return 1
	}
	if resp.Result != nil && resp.Result.ExitCode != nil {
		return *resp.Result.ExitCode
	}
	return 1
}

type writeCloser struct{ io.Writer }

func (writeCloser) Close() error { return nil }

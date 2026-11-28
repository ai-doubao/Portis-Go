package ipc

import (
	"context"
	"crypto/rand"
	"path/filepath"
	"testing"
	"time"

	"github.com/ai-doubao/Portis-Go/internal/approval"
	"github.com/ai-doubao/Portis-Go/internal/config"
	"github.com/ai-doubao/Portis-Go/internal/sshrun"
)

type recordingRunner struct{ called chan string }

func (r recordingRunner) Execute(_ context.Context, _ sshrun.Target, command string) (sshrun.Result, error) {
	r.called <- command
	code := 0
	return sshrun.Result{ExitCode: &code, Stdout: "/project\n"}, nil
}

func TestPipeThroughApproval(t *testing.T) {
	path, sddl, err := address()
	if err != nil {
		t.Fatal(err)
	}
	path += "-test-" + rand.Text()
	store, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	const alias = "研发 / Dev #01"
	if err := store.AddHost(config.Host{Alias: alias, Target: sshrun.Target{Address: "127.0.0.1", User: "dev", Port: 22}}); err != nil {
		t.Fatal(err)
	}
	key, err := store.CreatePairing("Local agent", []string{alias})
	if err != nil {
		t.Fatal(err)
	}
	calls := make(chan string, 1)
	m := approval.New(store, recordingRunner{calls})
	defer m.Close()
	server, err := listen(path, sddl, m)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	if extra, err := listen(path, sddl, m); err == nil {
		extra.Close()
		t.Fatal("a second desktop opened the same pipe")
	}
	c := Client{path: path}
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	if resp, err := c.Hosts(ctx, "wrong"); err != nil || resp.Status != "denied" || len(resp.Hosts) != 0 {
		t.Fatalf("bad key response %+v, %v", resp, err)
	}
	if resp, err := c.Hosts(ctx, key); err != nil || resp.Status != "ok" || len(resp.Hosts) != 1 || resp.Hosts[0] != alias {
		t.Fatalf("host list response %+v, %v", resp, err)
	}
	resp := make(chan Response, 1)
	go func() {
		r, err := c.Run(ctx, key, "[remote ssh]["+alias+"] pwd")
		if err != nil {
			t.Error(err)
		}
		resp <- r
	}()
	var pending *approval.Pending
	for ctx.Err() == nil {
		if pending = m.Pending(); pending != nil {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if pending == nil || pending.Command != "pwd" || len(calls) != 0 {
		t.Fatal("request did not wait for approval")
	}
	if err := m.Approve(pending.ID); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-resp:
		if r.Status != "completed" || r.Result == nil || r.Result.Stdout != "/project\n" || len(calls) != 1 || <-calls != "pwd" {
			t.Fatalf("pipe reply %+v", r)
		}
	case <-ctx.Done():
		t.Fatal("pipe request did not finish")
	}
}

package approval

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/ai-doubao/Portis-Go/internal/config"
	"github.com/ai-doubao/Portis-Go/internal/sshrun"
)

type runnerFunc func(context.Context, sshrun.Target, string) (sshrun.Result, error)

func (f runnerFunc) Execute(ctx context.Context, target sshrun.Target, command string) (sshrun.Result, error) {
	return f(ctx, target, command)
}

func TestOnlyApprovedRequestRuns(t *testing.T) {
	const cmd = `printf '%s\n' "$PWD"`
	runs := make(chan string, 1)
	m, _, key := setup(t, func(_ context.Context, target sshrun.Target, command string) (sshrun.Result, error) {
		runs <- command
		code := 7
		return sshrun.Result{ExitCode: &code, Stdout: target.Display()}, nil
	})
	if reply := m.Submit(t.Context(), "wrong", "[remote ssh][开发 #01] pwd"); reply.Status != "denied" || m.Pending() != nil {
		t.Fatalf("invalid key produced %+v", reply)
	}
	replies := submit(t.Context(), m, key, "[remote ssh][开发 #01] "+cmd)
	pending := waitPending(t, m)
	if pending.Destination != "dev@127.0.0.1:22" || pending.PairingName != "Agent" || pending.Command != cmd || pending.Running {
		t.Fatalf("bad approval view: %+v", pending)
	}
	if got := m.Submit(t.Context(), key, "[remote ssh][开发 #01] pwd"); got.Status != "busy" {
		t.Fatalf("accepted another command while a request is pending: %+v", got)
	}
	if m.Approve("wrong") == nil || len(runs) != 0 {
		t.Fatal("a mismatched approval started SSH")
	}
	if err := m.Approve(pending.ID); err != nil {
		t.Fatal(err)
	}
	got := waitReply(t, replies)
	if got.Status != "completed" || got.Result == nil || got.Result.ExitCode == nil || *got.Result.ExitCode != 7 || got.Result.Stdout != pending.Destination {
		t.Fatalf("reply=%+v", got)
	}
	if len(runs) != 1 || <-runs != cmd {
		t.Fatal("approved command did not run exactly once")
	}
}

func TestDismissAndRevokeDoNotStartSSH(t *testing.T) {
	m, store, key := setup(t, func(context.Context, sshrun.Target, string) (sshrun.Result, error) {
		t.Error("SSH was called without approval")
		return sshrun.Result{}, nil
	})
	line := "[remote ssh][开发 #01] pwd"
	replies := submit(t.Context(), m, key, line)
	if err := m.Dismiss(waitPending(t, m).ID); err != nil {
		t.Fatal(err)
	}
	if got := waitReply(t, replies); got.Status != "rejected" {
		t.Fatalf("dismiss reply=%+v", got)
	}
	replies = submit(t.Context(), m, key, line)
	stale := waitPending(t, m).ID
	if err := m.Revoke(store.Pairings()[0].ID); err != nil {
		t.Fatal(err)
	}
	if got := waitReply(t, replies); got.Status != "cancelled" || m.Approve(stale) == nil {
		t.Fatalf("revocation reply=%+v", got)
	}
	if reply := m.Submit(t.Context(), key, line); reply.Status != "denied" {
		t.Fatalf("revoked key submitted a request: %+v", reply)
	}
}

func TestAdapterDisconnectCancelsRunningSSH(t *testing.T) {
	started, stopped := make(chan struct{}), make(chan struct{})
	m, _, key := setup(t, func(ctx context.Context, _ sshrun.Target, _ string) (sshrun.Result, error) {
		close(started)
		<-ctx.Done()
		close(stopped)
		return sshrun.Result{}, ctx.Err()
	})
	ctx, disconnect := context.WithCancel(t.Context())
	defer disconnect()
	replies := submit(ctx, m, key, "[remote ssh][开发 #01] pwd")
	if err := m.Approve(waitPending(t, m).ID); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("approved runner did not start")
	}
	disconnect()
	if got := waitReply(t, replies); got.Status != "cancelled" {
		t.Fatalf("disconnect reply=%+v", got)
	}
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("runner was left running after disconnect")
	}
}

func TestRequestExpiresWithoutApproval(t *testing.T) {
	m, _, key := setup(t, func(context.Context, sshrun.Target, string) (sshrun.Result, error) {
		t.Error("expired request ran")
		return sshrun.Result{}, nil
	})
	m.wait = time.Millisecond
	if got := waitReply(t, submit(t.Context(), m, key, "[remote ssh][开发 #01] pwd")); got.Status != "expired" || m.Pending() != nil {
		t.Fatalf("expiry reply=%+v", got)
	}
}

func setup(t *testing.T, run runnerFunc) (*Manager, *config.Store, string) {
	t.Helper()
	store, err := config.Open(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	const alias = "开发 #01"
	if err = store.AddHost(config.Host{Alias: alias, Target: sshrun.Target{Address: "127.0.0.1", User: "dev", Port: 22}}); err != nil {
		t.Fatal(err)
	}
	key, err := store.CreatePairing("Agent", []string{alias})
	if err != nil {
		t.Fatal(err)
	}
	m := New(store, run)
	t.Cleanup(m.Close)
	return m, store, key
}

func submit(ctx context.Context, m *Manager, key, line string) chan Reply {
	replies := make(chan Reply, 1)
	go func() { replies <- m.Submit(ctx, key, line) }()
	return replies
}

func waitPending(t *testing.T, m *Manager) *Pending {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if p := m.Pending(); p != nil {
			return p
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("request did not arrive")
	return nil
}

func waitReply(t *testing.T, replies <-chan Reply) Reply {
	t.Helper()
	select {
	case reply := <-replies:
		return reply
	case <-time.After(2 * time.Second):
		t.Fatal("request did not finish")
		return Reply{}
	}
}

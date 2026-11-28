// Package approval owns the desktop's one active SSH request.
package approval

import (
	"context"
	"crypto/rand"
	"errors"
	"sync"
	"time"

	"github.com/ai-doubao/Portis-Go/internal/config"
	"github.com/ai-doubao/Portis-Go/internal/request"
	"github.com/ai-doubao/Portis-Go/internal/sshrun"
)

const (
	ApprovalTimeout = 2 * time.Minute
	CommandTimeout  = 2 * time.Minute
)

type Reply struct {
	Status  string         `json:"status"`
	Message string         `json:"message,omitempty"`
	Result  *sshrun.Result `json:"result,omitempty"`
}

type Pending struct {
	ID          string `json:"id"`
	PairingName string `json:"pairingName"`
	Host        string `json:"host"`
	Destination string `json:"destination"`
	Command     string `json:"command"`
	Running     bool   `json:"running"`
}

type Runner interface {
	Execute(context.Context, sshrun.Target, string) (sshrun.Result, error)
}

type Manager struct {
	mu      sync.Mutex
	store   *config.Store
	runner  Runner
	current *job
	closed  bool
	wait    time.Duration
	limit   time.Duration
}

type job struct {
	view   Pending
	grant  config.Grant
	ctx    context.Context
	cancel context.CancelFunc
	timer  *time.Timer
	done   chan Reply
}

func New(store *config.Store, runner Runner) *Manager {
	return &Manager{store: store, runner: runner, wait: ApprovalTimeout, limit: CommandTimeout}
}

func (m *Manager) Pending() *Pending {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.current == nil {
		return nil
	}
	view := m.current.view
	return &view
}

func (m *Manager) Submit(ctx context.Context, key, line string) Reply {
	req, err := request.Parse(line)
	if err != nil {
		return Reply{Status: "invalid_request", Message: err.Error()}
	}
	j, reply := m.enqueue(ctx, key, req)
	if j == nil {
		return reply
	}
	defer j.cancel()
	select {
	case reply := <-j.done:
		return reply
	case <-ctx.Done():
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.current == j {
			m.cancelLocked(j)
		}
		return Reply{Status: "cancelled", Message: "the adapter disconnected"}
	}
}

func (m *Manager) enqueue(ctx context.Context, key string, req request.Request) (*job, Reply) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || ctx.Err() != nil {
		return nil, Reply{Status: "unavailable", Message: "the desktop is closing or the adapter disconnected"}
	}
	grant, ok := m.store.Authorize(key, req.Host)
	if !ok {
		return nil, Reply{Status: "denied", Message: "pair this adapter with the requested host in Portis"}
	}
	if m.current != nil {
		return nil, Reply{Status: "busy", Message: "the desktop already has a request to review or run"}
	}
	jobCtx, cancel := context.WithCancel(ctx)
	j := &job{
		view:  Pending{ID: rand.Text(), PairingName: grant.PairingName, Host: req.Host, Destination: grant.Host.Target.Display(), Command: req.Command},
		grant: grant, ctx: jobCtx, cancel: cancel, done: make(chan Reply, 1),
	}
	j.timer = time.AfterFunc(m.wait, func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.current == j && !j.view.Running {
			m.finishLocked(j, Reply{Status: "expired", Message: "the desktop did not approve the request in time"})
		}
	})
	m.current = j
	return j, Reply{}
}

func (m *Manager) Approve(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	j := m.current
	if j == nil || j.view.ID != id || j.view.Running {
		return errors.New("that request is no longer waiting for approval")
	}
	if j.ctx.Err() != nil || !m.store.StillAllowed(j.grant) {
		m.finishLocked(j, Reply{Status: "unavailable", Message: "the host or pairing is no longer available"})
		return errors.New("that request is no longer available")
	}
	j.timer.Stop()
	j.view.Running = true
	ctx, cancel := context.WithTimeout(j.ctx, m.limit)
	go m.execute(ctx, cancel, j)
	return nil
}

func (m *Manager) Dismiss(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	j := m.current
	if j == nil || j.view.ID != id {
		return errors.New("that request has already finished")
	}
	if j.view.Running {
		j.cancel()
	} else {
		m.finishLocked(j, Reply{Status: "rejected", Message: "the user declined the request in Portis"})
	}
	return nil
}

func (m *Manager) RemoveHost(alias string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.store.RemoveHost(alias); err != nil {
		return err
	}
	if m.current != nil && m.current.view.Host == alias {
		m.cancelLocked(m.current)
	}
	return nil
}

func (m *Manager) Revoke(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.store.Revoke(id); err != nil {
		return err
	}
	if m.current != nil && m.current.grant.PairingID == id {
		m.cancelLocked(m.current)
	}
	return nil
}

func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	if m.current != nil {
		m.cancelLocked(m.current)
	}
}

func (m *Manager) execute(ctx context.Context, cancel context.CancelFunc, j *job) {
	defer cancel()
	result, err := m.runner.Execute(ctx, j.grant.Host.Target, j.view.Command)
	reply := Reply{Status: "completed", Result: &result}
	if err != nil {
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			reply.Status, reply.Message = "timeout", "SSH timed out and Portis closed the local connection"
		case errors.Is(err, context.Canceled):
			reply.Status, reply.Message = "cancelled", "Portis closed the local SSH connection"
		default:
			reply.Status, reply.Message = "error", err.Error()
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.finishLocked(j, reply)
}

func (m *Manager) cancelLocked(j *job) {
	if j.view.Running {
		j.cancel()
	} else {
		m.finishLocked(j, Reply{Status: "cancelled", Message: "the request was cancelled before SSH started"})
	}
}

func (m *Manager) finishLocked(j *job, reply Reply) {
	j.timer.Stop()
	j.cancel()
	m.current = nil
	j.done <- reply
}

// ListHosts reports only the aliases the paired adapter can request.
func (m *Manager) ListHosts(key string) ([]string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, false
	}
	return m.store.AllowedHosts(key)
}

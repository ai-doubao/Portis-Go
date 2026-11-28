//go:build desktop

package main

import (
	"context"

	"github.com/ai-doubao/Portis-Go/internal/approval"
	"github.com/ai-doubao/Portis-Go/internal/config"
	"github.com/ai-doubao/Portis-Go/internal/sshrun"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx     context.Context
	store   *config.Store
	manager *approval.Manager
}

type State struct {
	Hosts    []config.Host     `json:"hosts"`
	Pairings []config.Pairing  `json:"pairings"`
	Pending  *approval.Pending `json:"pending"`
	Version  string            `json:"version"`
}

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

func (a *App) GetState() State {
	return State{Hosts: a.store.Hosts(), Pairings: a.store.Pairings(), Pending: a.manager.Pending(), Version: version}
}

func (a *App) AddHost(alias, address, user string, port int, identityFile string) error {
	return a.store.AddHost(config.Host{
		Alias:  alias,
		Target: sshrun.Target{Address: address, User: user, Port: port, IdentityFile: identityFile},
	})
}

func (a *App) PickIdentity() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "Choose an SSH private key"})
}

func (a *App) RemoveHost(alias string) error { return a.manager.RemoveHost(alias) }

func (a *App) CreatePairing(name string, aliases []string) (string, error) {
	return a.store.CreatePairing(name, aliases)
}

func (a *App) RevokePairing(id string) error { return a.manager.Revoke(id) }
func (a *App) Approve(id string) error       { return a.manager.Approve(id) }
func (a *App) Dismiss(id string) error       { return a.manager.Dismiss(id) }
func (a *App) Copy(text string) error        { return runtime.ClipboardSetText(a.ctx, text) }

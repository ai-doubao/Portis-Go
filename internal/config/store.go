// Package config stores Portis host settings for one Windows user.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/ai-doubao/Portis-Go/internal/localfile"
	"github.com/ai-doubao/Portis-Go/internal/sshrun"
)

const (
	maxConfigBytes = 256 * 1024
	maxHosts       = 128
)

type Host struct {
	Alias  string        `json:"alias"`
	Target sshrun.Target `json:"target"`
}

func (h Host) validate() error {
	if len(h.Alias) > 256 || !utf8.ValidString(h.Alias) || strings.TrimSpace(h.Alias) == "" || strings.IndexFunc(h.Alias, invalidAliasRune) >= 0 {
		return errors.New("enter a host alias of up to 256 UTF-8 bytes without control characters")
	}
	return h.Target.Validate()
}

func invalidAliasRune(r rune) bool {
	return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) || r == '\u2028' || r == '\u2029'
}

type document struct {
	Version  int            `json:"version"`
	Hosts    []Host         `json:"hosts"`
	Pairings []savedPairing `json:"pairings,omitempty"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	data document
}

func Directory() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", errors.New("could not find the local Portis data directory")
	}
	return filepath.Join(dir, "Portis"), nil
}

func Open(path string) (*Store, error) {
	s := &Store{path: path, data: document{Version: 1, Hosts: []Host{}}}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, errors.New("could not open Portis settings")
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxConfigBytes+1))
	if err != nil || len(raw) > maxConfigBytes || !utf8.Valid(raw) {
		return nil, errors.New("could not read Portis settings")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s.data); err != nil {
		return nil, errors.New("Portis settings are not valid JSON for this version")
	}
	if dec.Decode(&struct{}{}) != io.EOF || s.data.Version != 1 || len(s.data.Hosts) > maxHosts {
		return nil, errors.New("Portis settings have an unsupported format or size")
	}
	seen := make(map[string]bool)
	for _, host := range s.data.Hosts {
		if host.validate() != nil || seen[host.Alias] {
			return nil, errors.New("Portis settings contain an invalid or duplicate host")
		}
		seen[host.Alias] = true
	}
	if !validPairings(s.data.Hosts, s.data.Pairings) {
		return nil, errors.New("Portis settings contain an invalid or duplicate pairing")
	}
	return s, nil
}

func (s *Store) Hosts() []Host {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Host{}, s.data.Hosts...)
}

func (s *Store) Host(alias string) (Host, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	i := findHost(s.data.Hosts, alias)
	if i < 0 {
		return Host{}, false
	}
	return s.data.Hosts[i], true
}

func (s *Store) AddHost(host Host) error {
	if err := host.validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.data.Hosts) >= maxHosts {
		return errors.New("Portis can store up to 128 hosts")
	}
	if findHost(s.data.Hosts, host.Alias) >= 0 {
		return errors.New("a host already uses that alias")
	}
	next := s.data
	next.Hosts = append(slices.Clone(next.Hosts), host)
	return s.save(next)
}

func (s *Store) RemoveHost(alias string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := findHost(s.data.Hosts, alias)
	if i < 0 {
		return errors.New("that host was already removed")
	}
	next := s.data
	next.Hosts = slices.Delete(slices.Clone(next.Hosts), i, i+1)
	next.Pairings = slices.Clone(next.Pairings)
	for i, pair := range next.Pairings {
		if j := slices.Index(pair.Hosts, alias); j >= 0 {
			next.Pairings[i].Hosts = slices.Delete(slices.Clone(pair.Hosts), j, j+1)
		}
	}
	return s.save(next)
}

func (s *Store) save(next document) error {
	raw, err := json.MarshalIndent(next, "", "  ")
	if err != nil || len(raw)+1 > maxConfigBytes {
		return errors.New("Portis settings exceed the storage limit")
	}
	if err := localfile.Write(s.path, append(raw, '\n')); err != nil {
		return errors.New("could not save Portis settings; previous settings are still active")
	}
	s.data = next
	return nil
}

func findHost(hosts []Host, alias string) int {
	return slices.IndexFunc(hosts, func(h Host) bool { return h.Alias == alias })
}

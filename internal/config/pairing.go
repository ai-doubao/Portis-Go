package config

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
)

const maxPairings = 64

// Pairing is the data the desktop may show after creation.
type Pairing struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Hosts []string `json:"hosts"`
}

type savedPairing struct {
	Pairing
	Digest string `json:"digest"`
}

// Grant identifies the permissions and destination observed when the request arrived.
type Grant struct {
	PairingID   string
	PairingName string
	Host        Host
}

func (s *Store) Pairings() []Pairing {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Pairing, 0, len(s.data.Pairings))
	for _, pair := range s.data.Pairings {
		entry := pair.Pairing
		entry.Hosts = append([]string{}, entry.Hosts...)
		result = append(result, entry)
	}
	return result
}

// CreatePairing returns the key once. The settings file stores only its digest.
func (s *Store) CreatePairing(name string, hosts []string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !validPairingName(name) {
		return "", errors.New("enter a pairing name of up to 80 characters")
	}
	if len(hosts) == 0 || !validHostSelection(s.data.Hosts, hosts) {
		return "", errors.New("select at least one saved host for this adapter")
	}
	if len(s.data.Pairings) >= maxPairings {
		return "", errors.New("Portis can store up to 64 pairings")
	}
	for _, pair := range s.data.Pairings {
		if pair.Name == name {
			return "", errors.New("a pairing already uses that name")
		}
	}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return "", errors.New("could not create a pairing key")
	}
	key := base64.RawURLEncoding.EncodeToString(secret[:])
	next := s.data
	next.Pairings = append(slices.Clone(next.Pairings), savedPairing{
		Pairing: Pairing{ID: rand.Text(), Name: name, Hosts: slices.Clone(hosts)},
		Digest:  keyDigest(key),
	})
	if err := s.save(next); err != nil {
		return "", err
	}
	return key, nil
}

func (s *Store) Revoke(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.data.Pairings, func(p savedPairing) bool { return p.ID == id })
	if i < 0 {
		return errors.New("that pairing was already revoked")
	}
	next := s.data
	next.Pairings = slices.Delete(slices.Clone(next.Pairings), i, i+1)
	return s.save(next)
}

func (s *Store) AllowedHosts(key string) ([]string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p := findPairing(s.data.Pairings, key)
	if p < 0 {
		return nil, false
	}
	aliases := append([]string{}, s.data.Pairings[p].Hosts...)
	slices.Sort(aliases)
	return aliases, true
}

func (s *Store) Authorize(key, alias string) (Grant, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p := findPairing(s.data.Pairings, key)
	if p < 0 || !slices.Contains(s.data.Pairings[p].Hosts, alias) {
		return Grant{}, false
	}
	h := findHost(s.data.Hosts, alias)
	if h < 0 {
		return Grant{}, false
	}
	return Grant{PairingID: s.data.Pairings[p].ID, PairingName: s.data.Pairings[p].Name, Host: s.data.Hosts[h]}, true
}

func (s *Store) StillAllowed(grant Grant) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	h := findHost(s.data.Hosts, grant.Host.Alias)
	if h < 0 || s.data.Hosts[h] != grant.Host {
		return false
	}
	for _, p := range s.data.Pairings {
		if p.ID == grant.PairingID {
			return slices.Contains(p.Hosts, grant.Host.Alias)
		}
	}
	return false
}

func findPairing(pairs []savedPairing, key string) int {
	if len(key) != base64.RawURLEncoding.EncodedLen(32) {
		return -1
	}
	digest := keyDigest(key)
	for i, pair := range pairs {
		if subtle.ConstantTimeCompare([]byte(digest), []byte(pair.Digest)) == 1 {
			return i
		}
	}
	return -1
}

func keyDigest(key string) string {
	digest := sha256.Sum256([]byte(key))
	return hex.EncodeToString(digest[:])
}

func validPairingName(name string) bool {
	return utf8.ValidString(name) && utf8.RuneCountInString(name) <= 80 && strings.TrimSpace(name) != "" && strings.IndexFunc(name, invalidAliasRune) < 0
}

func validPairings(hosts []Host, pairs []savedPairing) bool {
	if len(pairs) > maxPairings {
		return false
	}
	ids, names, digests := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, p := range pairs {
		dec, err := hex.DecodeString(p.Digest)
		if err != nil || len(dec) != sha256.Size || p.ID == "" || !validPairingName(p.Name) || !validHostSelection(hosts, p.Hosts) {
			return false
		}
		if ids[p.ID] || names[p.Name] || digests[p.Digest] {
			return false
		}
		ids[p.ID], names[p.Name], digests[p.Digest] = true, true, true
	}
	return true
}

func validHostSelection(hosts []Host, selection []string) bool {
	if len(selection) > len(hosts) {
		return false
	}
	seen := make(map[string]bool)
	for _, alias := range selection {
		if seen[alias] || findHost(hosts, alias) < 0 {
			return false
		}
		seen[alias] = true
	}
	return true
}

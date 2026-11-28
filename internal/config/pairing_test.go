package config

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestPairingScopeAndRevocation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := openStore(t, path)
	for _, alias := range []string{"dev", "staging"} {
		if err := store.AddHost(testHost(alias)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.CreatePairing("empty", nil); err == nil {
		t.Fatal("accepted empty host selection")
	}
	if _, err := store.CreatePairing("unknown", []string{"unknown"}); err == nil {
		t.Fatal("accepted unknown host")
	}
	key, err := store.CreatePairing("Local agent", []string{"dev"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || bytes.Contains(raw, []byte(key)) {
		t.Fatal("saved settings should contain only the key digest")
	}
	store = openStore(t, path)
	grant, allowed := store.Authorize(key, "dev")
	if !allowed || !store.StillAllowed(grant) || grant.Host.Alias != "dev" {
		t.Fatal("stored pairing did not authorize its selected host")
	}
	if _, allowed := store.Authorize(key, "staging"); allowed {
		t.Fatal("pairing escaped its host scope")
	}
	if err := store.Revoke(grant.PairingID); err != nil {
		t.Fatal(err)
	}
	if _, ok := openStore(t, path).AllowedHosts(key); ok || store.StillAllowed(grant) {
		t.Fatal("revoked pairing remained valid")
	}
}

func TestRemovingHostDropsOldGrant(t *testing.T) {
	store := openStore(t, filepath.Join(t.TempDir(), "settings.json"))
	host := testHost("dev")
	if err := store.AddHost(host); err != nil {
		t.Fatal(err)
	}
	key, err := store.CreatePairing("Adapter", []string{"dev"})
	if err != nil {
		t.Fatal(err)
	}
	grant, ok := store.Authorize(key, "dev")
	if !ok {
		t.Fatal("new grant was unavailable")
	}
	if err := store.RemoveHost("dev"); err != nil {
		t.Fatal(err)
	}
	if err := store.AddHost(host); err != nil {
		t.Fatal(err)
	}
	if store.StillAllowed(grant) {
		t.Fatal("reusing an alias restored an old permission")
	}
	if _, ok := store.Authorize(key, "dev"); ok {
		t.Fatal("reusing an alias authorized a different host")
	}
}

package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ai-doubao/Portis-Go/internal/sshrun"
)

func TestStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Portis 工作区", "settings.json")
	store := openStore(t, path)
	original := testHost(`研发 [Dev]\ #01`)
	if err := store.AddHost(original); err != nil {
		t.Fatal(err)
	}
	if err := store.AddHost(original); err == nil {
		t.Fatal("replaced an existing alias")
	}
	store = openStore(t, path)
	if got, ok := store.Host(original.Alias); !ok || got != original {
		t.Fatalf("stored host = %+v, found=%v", got, ok)
	}
	if err := store.RemoveHost(original.Alias); err != nil {
		t.Fatal(err)
	}
	if got := openStore(t, path).Hosts(); len(got) != 0 {
		t.Fatalf("removed host still on disk: %+v", got)
	}
}

func TestStoreFailedSaveDoesNotChangeMemory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := openStore(t, path)
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := store.AddHost(testHost("dev")); err == nil || len(store.Hosts()) != 0 {
		t.Fatalf("failed write changed live settings, error=%v", err)
	}
}

func TestStoreRejectsInvalidDiskData(t *testing.T) {
	for _, data := range []string{
		`{"version":2,"hosts":[]}`,
		`{"version":1,"hosts":[]} {}`,
		`{"version":1,"hosts":[],"typo":3}`,
		`{"version":1,"hosts":[{"alias":"dummy","target":{"address":"-o","user":"dev","port":22}}]}`,
	} {
		path := filepath.Join(t.TempDir(), "settings.json")
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Open(path); err == nil {
			t.Errorf("accepted invalid settings %s", data)
		}
	}
}

func openStore(t *testing.T, path string) *Store {
	t.Helper()
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func testHost(alias string) Host {
	return Host{Alias: alias, Target: sshrun.Target{Address: "127.0.0.1", User: "dev", Port: 22}}
}

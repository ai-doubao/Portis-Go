package credential

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestDPAPIKeyRoundTrip(t *testing.T) {
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		t.Fatal(err)
	}
	key := base64.RawURLEncoding.EncodeToString(secret[:])
	file := filepath.Join(t.TempDir(), "配对", "key.dpapi")
	if err := Save(file, key); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file)
	if err != nil || bytes.Contains(data, []byte(key)) || bytes.Contains(data, secret[:]) {
		t.Fatal("saved key is not protected")
	}
	if got, err := Load(file); err != nil || got != key {
		t.Fatalf("could not read the same key: %v", err)
	}
	if err := Save(file, "invalid"); err == nil {
		t.Fatal("saved a malformed key")
	}
	if got, err := Load(file); err != nil || got != key {
		t.Fatal("failed save replaced the key")
	}
	if _, err := Path("../../x"); err == nil {
		t.Fatal("profile can escape its directory")
	}
}

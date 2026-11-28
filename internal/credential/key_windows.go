// Package credential stores an adapter's key using Windows DPAPI for the current user.
package credential

import (
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unsafe"

	"github.com/ai-doubao/Portis-Go/internal/config"
	"github.com/ai-doubao/Portis-Go/internal/localfile"
	"golang.org/x/sys/windows"
)

var profileName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,31}$`)

func ValidKey(key string) bool {
	if len(key) != base64.RawURLEncoding.EncodedLen(32) {
		return false
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(key)
	return err == nil && len(decoded) == 32
}

func Path(profile string) (string, error) {
	if !profileName.MatchString(profile) {
		return "", errors.New("use a profile name of up to 32 letters, digits, underscores, or hyphens")
	}
	dir, err := config.Directory()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "adapters", "key-"+strings.ToLower(profile)+".dpapi"), nil
}

func Save(path, key string) error {
	if !ValidKey(key) {
		return errors.New("that is not a Portis pairing key")
	}
	in := []byte(key)
	source, result := windows.DataBlob{Size: uint32(len(in)), Data: &in[0]}, windows.DataBlob{}
	if err := windows.CryptProtectData(&source, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &result); err != nil {
		return errors.New("Windows could not protect the pairing key")
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(result.Data)))
	if err := localfile.Write(path, unsafe.Slice(result.Data, result.Size)); err != nil {
		return errors.New("could not save the pairing key")
	}
	return nil
}

func Load(path string) (string, error) {
	const limit = 16 * 1024
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", errors.New("run portis setup for this adapter profile first")
	}
	if err != nil {
		return "", errors.New("could not open the pairing key")
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) == 0 || len(data) > limit {
		return "", errors.New("could not read the pairing key; run portis setup again")
	}
	source, result := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}, windows.DataBlob{}
	if err := windows.CryptUnprotectData(&source, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &result); err != nil {
		return "", errors.New("Windows could not open the pairing key; run portis setup again")
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(result.Data)))
	unprotected := unsafe.Slice(result.Data, result.Size)
	defer clear(unprotected)
	key := string(unprotected)
	if !ValidKey(key) {
		return "", errors.New("pairing key is invalid; run portis setup again")
	}
	return key, nil
}

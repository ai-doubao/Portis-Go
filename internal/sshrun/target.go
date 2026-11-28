// Package sshrun sends an approved command to a configured host using OpenSSH.
package sshrun

import (
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Target contains the connection settings that the desktop user configured.
type Target struct {
	Address      string `json:"address"`
	User         string `json:"user"`
	Port         int    `json:"port"`
	IdentityFile string `json:"identityFile,omitempty"`
}

var (
	hostLabel = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)
	loginName = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,63}$`)
)

func (t Target) Validate() error {
	if !validAddress(t.Address) {
		return errors.New("enter an IP address or a DNS name")
	}
	if !loginName.MatchString(t.User) {
		return errors.New("enter a Linux username using letters, digits, dots, hyphens, or underscores")
	}
	if t.Port < 1 || t.Port > 65535 {
		return errors.New("enter a port from 1 to 65535")
	}
	if t.IdentityFile != "" && !localAbsolutePath(t.IdentityFile) {
		return errors.New("choose a private key from a local drive using its full path")
	}
	return nil
}

func (t Target) Display() string {
	return fmt.Sprintf("%s@%s", t.User, net.JoinHostPort(t.Address, strconv.Itoa(t.Port)))
}

func validAddress(address string) bool {
	if net.ParseIP(address) != nil {
		return true
	}
	if len(address) > 254 {
		return false
	}
	for _, label := range strings.Split(strings.TrimSuffix(address, "."), ".") {
		if !hostLabel.MatchString(label) {
			return false
		}
	}
	return true
}

func localAbsolutePath(path string) bool {
	volume := filepath.VolumeName(path)
	return filepath.IsAbs(path) && len(volume) == 2 && volume[1] == ':' && strings.IndexFunc(path, unicode.IsControl) < 0
}

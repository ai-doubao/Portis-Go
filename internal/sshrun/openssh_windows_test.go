package sshrun

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/sys/windows"
)

func TestNativeOpenSSH(t *testing.T) {
	client, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(client.path); os.IsNotExist(err) && os.Getenv("PORTIS_REQUIRE_OPENSSH") != "1" {
		t.Skip("Windows OpenSSH Client is not installed")
	} else if err != nil {
		t.Fatal(err)
	}

	serverKey := makeKey(t)
	clientKey := makeKey(t)
	serverSigner, err := ssh.NewSignerFromKey(serverKey)
	if err != nil {
		t.Fatal(err)
	}
	clientSigner, err := ssh.NewSignerFromKey(clientKey)
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{
		PublicKeyCallback: func(meta ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if meta.User() != "portis-test" || string(key.Marshal()) != string(clientSigner.PublicKey().Marshal()) {
				return nil, fmt.Errorf("unexpected test client")
			}
			return nil, nil
		},
	}
	config.AddHostKey(serverSigner)

	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go execFixture(conn, config)
		}
	}()

	dir := filepath.Join(t.TempDir(), "测试 key files")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(clientKey, "Portis native OpenSSH test")
	if err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(dir, "ssh key")
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(block), 0o600); err != nil {
		t.Fatal(err)
	}
	protectFixtureKey(t, keyFile)
	port := listener.Addr().(*net.TCPAddr).Port
	trust := filepath.Join(dir, "known hosts")
	entry := fmt.Sprintf("[127.0.0.1]:%d %s", port, ssh.MarshalAuthorizedKey(serverSigner.PublicKey()))
	if err := os.WriteFile(trust, []byte(entry), 0o600); err != nil {
		t.Fatal(err)
	}

	client.knownHostsFile = trust
	target := Target{Address: "127.0.0.1", User: "portis-test", Port: port, IdentityFile: keyFile}
	const command = `printf '%s\n' "$PWD" | cat  `
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	result, err := client.Execute(ctx, target, command)
	if err != nil || result.ExitCode == nil || *result.ExitCode != 7 || result.Stdout != command || result.Stderr != "fixture stderr\n" {
		t.Fatalf("native OpenSSH exchange: code=%v stdout matched=%v stderr=%q err=%v", exitString(result), result.Stdout == command, result.Stderr, err)
	}

	client.knownHostsFile = filepath.Join(dir, "unknown hosts")
	result, err = client.Execute(ctx, target, command)
	if err != nil || result.ExitCode == nil || *result.ExitCode != 255 || !strings.Contains(result.Stderr, "Host key verification failed") || result.Stdout != "" {
		t.Fatalf("host key check: code=%v stdout empty=%v err=%v", exitString(result), result.Stdout == "", err)
	}
}

func protectFixtureKey(t *testing.T, path string) {
	t.Helper()
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		t.Fatal(err)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		t.Fatal(err)
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil); err != nil {
		t.Fatalf("protect fixture key: %v", err)
	}
}

func makeKey(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func exitString(r Result) string {
	if r.ExitCode == nil {
		return "none"
	}
	return fmt.Sprint(*r.ExitCode)
}

// The fixture echoes the SSH exec payload. It cannot launch a shell or forward traffic.
func execFixture(conn net.Conn, config *ssh.ServerConfig) {
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(15 * time.Second))
	_, channels, requests, err := ssh.NewServerConn(conn, config)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(requests)
	for request := range channels {
		if request.ChannelType() != "session" {
			request.Reject(ssh.UnknownChannelType, "session required")
			continue
		}
		channel, commands, err := request.Accept()
		if err != nil {
			return
		}
		defer channel.Close()
		for command := range commands {
			var payload struct{ Command string }
			if command.Type != "exec" || ssh.Unmarshal(command.Payload, &payload) != nil {
				command.Reply(false, nil)
				continue
			}
			command.Reply(true, nil)
			io.WriteString(channel, payload.Command)
			io.WriteString(channel.Stderr(), "fixture stderr\n")
			channel.SendRequest("exit-status", false, ssh.Marshal(struct{ Code uint32 }{7}))
			if err := channel.Close(); err != nil {
				return
			}
			// Wait for OpenSSH to see the channel close before closing TCP.
			for range commands {
			}
			return
		}
	}
}

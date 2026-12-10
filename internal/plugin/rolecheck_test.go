package plugin

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The checker needs its credentials, fails at once on a refused connection within its time limit, and never puts the
// password into an error.
func TestPGRoleChecker(t *testing.T) {
	ctx := context.Background()
	if _, err := (PGRoleChecker{}).InRecovery(ctx, "127.0.0.1", 5432); !errors.Is(err, ErrNoCredentials) {
		t.Errorf("no directory: %v, want ErrNoCredentials", err)
	}
	dir := t.TempDir()
	if _, err := (PGRoleChecker{Dir: dir}).InRecovery(ctx, "127.0.0.1", 5432); err == nil || !strings.Contains(err.Error(), "user name") {
		t.Errorf("no files: %v", err)
	}
	const password = "s3cret-pass"
	for name, value := range map[string]string{"username": "strait_role_check\n", "password": password + "\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(value), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// A port that refuses: a listener closed at once.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := int32(l.Addr().(*net.TCPAddr).Port)
	l.Close()
	start := time.Now()
	_, err = (PGRoleChecker{Dir: dir}).InRecovery(ctx, "127.0.0.1", port)
	if err == nil {
		t.Fatal("a refused connection gave no error")
	}
	if took := time.Since(start); took > RoleCheckTimeout+time.Second {
		t.Errorf("the check took %s", took)
	}
	if strings.Contains(err.Error(), password) {
		t.Errorf("the error holds the password: %v", err)
	}
	if got := redact(errors.New("auth failed for "+password), password).Error(); strings.Contains(got, password) {
		t.Errorf("redact left the password: %s", got)
	}
}

// The checker asks for TLS before anything else, whatever socket directories the host has, and stops when the server
// refuses it.
func TestPGRoleCheckerRequiresTLS(t *testing.T) {
	dir := t.TempDir()
	for name, value := range map[string]string{"username": "strait_role_check", "password": "s3cret-pass"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(value), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	type result struct {
		first []byte
		rest  int64
		err   error
	}
	got := make(chan result, 1)
	go func() {
		conn, err := l.Accept()
		if err != nil {
			got <- result{err: err}
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(3 * time.Second))
		first := make([]byte, 8)
		if _, err := io.ReadFull(conn, first); err != nil {
			got <- result{err: err}
			return
		}
		if _, err := conn.Write([]byte{'N'}); err != nil {
			got <- result{err: err}
			return
		}
		rest, _ := io.Copy(io.Discard, conn)
		got <- result{first: first, rest: rest}
	}()
	port := int32(l.Addr().(*net.TCPAddr).Port)
	if _, err := (PGRoleChecker{Dir: dir}).InRecovery(context.Background(), "127.0.0.1", port); err == nil {
		t.Error("the check succeeded against a server that refuses TLS")
	}
	r := <-got
	if r.err != nil {
		t.Fatalf("the server read nothing: %v", r.err)
	}
	// SSLRequest: length 8, code 80877103.
	if want := []byte{0, 0, 0, 8, 0x04, 0xd2, 0x16, 0x2f}; !bytes.Equal(r.first, want) {
		t.Errorf("first message %x, want the SSLRequest %x", r.first, want)
	}
	if r.rest != 0 {
		t.Errorf("the checker sent %d more bytes after the server refused TLS", r.rest)
	}
}

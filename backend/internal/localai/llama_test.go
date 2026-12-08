package localai

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
)

// markInstalled writes the markers an install leaves, without downloading.
func markInstalled(t *testing.T, m *Manager, ids ...string) {
	t.Helper()
	for _, id := range ids {
		a, ok := findAsset(id)
		if !ok {
			t.Fatalf("no asset %s", id)
		}
		if err := os.MkdirAll(m.path(a.Dir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(m.path(a.Dir, markerFile), []byte(a.fingerprint()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// fakeLlama installs a llama-server that is this test binary, running
// TestFakeLlamaServer in the given mode.
func fakeLlama(t *testing.T, mode string) *Manager {
	t.Helper()
	m := New(t.TempDir(), "", 1)
	markInstalled(t, m, "llama", "embeddinggemma")
	llama, _ := findAsset("llama")
	script := "#!/bin/sh\nexec \"$LEMMARY_TEST_BIN\" -test.run='^TestFakeLlamaServer$' -- \"$@\"\n"
	if err := os.WriteFile(m.path(llama.Dir, "llama-server"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LEMMARY_TEST_BIN", os.Args[0])
	t.Setenv("FAKE_LLAMA", mode)
	t.Cleanup(m.StopEmbeddings)
	return m
}

func TestFakeLlamaServer(t *testing.T) {
	mode := os.Getenv("FAKE_LLAMA")
	if mode == "" {
		t.Skip("run by the supervisor tests as llama-server")
	}
	if mode == "crash" {
		os.Exit(3)
	}
	if mode == "slow" {
		time.Sleep(time.Second)
	}
	port := ""
	for i, a := range os.Args {
		if a == "--port" {
			port = os.Args[i+1]
		}
	}
	_ = http.ListenAndServe(net.JoinHostPort("127.0.0.1", port), http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	os.Exit(0)
}

func TestSupervisorStartsLazilyAndRestartsAfterACrash(t *testing.T) {
	m := fakeLlama(t, "serve")
	s := m.embedder()
	if s.cmd != nil {
		t.Fatal("started before anything asked for it")
	}

	first, err := s.address(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	pid := s.cmd.Process.Pid
	if again, _ := s.address(context.Background()); again != first || s.cmd.Process.Pid != pid {
		t.Fatal("a second request started a second server")
	}

	_ = syscall.Kill(pid, syscall.SIGKILL)
	<-s.exited
	addr, err := s.address(context.Background())
	if err != nil {
		t.Fatalf("not restarted: %v", err)
	}
	if s.cmd.Process.Pid == pid || !healthy(context.Background(), addr) {
		t.Fatal("the restarted server is not a new, healthy process")
	}

	m.StopEmbeddings()
	if s.cmd != nil || healthy(context.Background(), addr) {
		t.Fatal("still running after StopEmbeddings")
	}
}

func TestSupervisorBacksOffAfterAFailedStart(t *testing.T) {
	m := fakeLlama(t, "crash")
	s := m.embedder()
	if _, err := s.address(context.Background()); err == nil {
		t.Fatal("a crashing binary reported a server")
	}
	_, err := s.address(context.Background())
	if err == nil || !strings.Contains(err.Error(), "next attempt") || s.cmd != nil {
		t.Fatalf("restarted at once instead of backing off: %v", err)
	}
}

func TestSupervisorRefusesWhenNotInstalled(t *testing.T) {
	m := New(t.TempDir(), "", 1)
	if _, err := m.embedder().address(context.Background()); !errors.Is(err, ErrNotInstalled) {
		t.Fatalf("err = %v, want ErrNotInstalled", err)
	}
}

func TestSupervisorStartOutlivesAnImpatientCaller(t *testing.T) {
	m := fakeLlama(t, "slow")
	s := m.embedder()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := s.address(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want the caller's deadline", err)
	}
	addr, err := s.address(context.Background())
	if err != nil || s.failures != 0 || !healthy(context.Background(), addr) {
		t.Fatalf("the start was cut short by the first caller: %v (failures %d)", err, s.failures)
	}
}

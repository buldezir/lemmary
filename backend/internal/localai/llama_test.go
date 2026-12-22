package localai

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"slices"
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
	// llama-server gets no environment of the app's, so the mode is baked in.
	script := "#!/bin/sh\nFAKE_LLAMA=" + mode + " exec '" + os.Args[0] + "' -test.run='^TestFakeLlamaServer$' -- \"$@\"\n"
	if err := os.WriteFile(m.path(llama.Dir, "llama-server"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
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
	_ = http.ListenAndServe(net.JoinHostPort("127.0.0.1", port), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			time.Sleep(1200 * time.Millisecond)
		}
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

// The caller has given up already, so there is nothing to start it for.
func TestTransportStartsNothingForACancelledRequest(t *testing.T) {
	m := fakeLlama(t, "serve")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, EmbeddingsBaseURL+"/embeddings", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp, err := (llamaTransport{m}).RoundTrip(req); err == nil {
		_ = resp.Body.Close()
		t.Fatal("a cancelled request was answered")
	}
	s := m.embedder()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cmd != nil || s.starting != nil {
		t.Fatal("a cancelled request started llama-server")
	}
}

// Idle, llama-server gives its memory back; in use, it is never stopped, and
// the next request after a stop starts it again.
func TestSupervisorStopsWhenIdleAndStartsAgainOnUse(t *testing.T) {
	m := fakeLlama(t, "serve")
	m.idle = time.Second
	s := m.embedder()
	running := func() *os.Process {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.cmd == nil {
			return nil
		}
		return s.cmd.Process
	}

	first, err := s.address(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	pid := running().Pid
	for range 12 {
		time.Sleep(100 * time.Millisecond)
		if _, err := s.address(context.Background()); err != nil || running() == nil || running().Pid != pid {
			t.Fatalf("stopped or replaced while in use: %v", err)
		}
	}

	for deadline := time.Now().Add(10 * time.Second); running() != nil; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("still running after being idle")
		}
	}
	if healthy(context.Background(), first) {
		t.Fatal("the idle server still answers")
	}

	addr, err := s.address(context.Background())
	if err != nil || running() == nil || running().Pid == pid || !healthy(context.Background(), addr) {
		t.Fatalf("not started again on use: %v", err)
	}
}

// A request that takes longer than the idle time is still being answered: the
// idle time runs from its end.
func TestSupervisorLeavesARequestInFlightAlone(t *testing.T) {
	m := fakeLlama(t, "serve")
	m.idle = 300 * time.Millisecond
	s := m.embedder()
	client := &http.Client{Transport: llamaTransport{m}}

	resp, err := client.Get("http://llama-server/slow")
	if err != nil {
		t.Fatalf("stopped while answering: %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil || !strings.Contains(string(body), "ok") {
		t.Fatalf("body = %q, %v", body, err)
	}

	stopped := func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.cmd == nil
	}
	if stopped() {
		t.Fatal("stopped the moment the request ended, not an idle time after it")
	}
	for deadline := time.Now().Add(5 * time.Second); !stopped(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("still running after being idle")
		}
	}
}

// A server that crashed is reaped, so its pid may already name something else.
func TestSupervisorSignalsNothingOnceTheServerHasExited(t *testing.T) {
	m := fakeLlama(t, "serve")
	s := m.embedder()
	if _, err := s.address(context.Background()); err != nil {
		t.Fatal(err)
	}
	_ = syscall.Kill(s.cmd.Process.Pid, syscall.SIGKILL)
	<-s.exited

	var signalled []int
	kill := killGroup
	killGroup = func(pid int) error {
		signalled = append(signalled, pid)
		return nil
	}
	t.Cleanup(func() { killGroup = kill })
	m.StopEmbeddings()
	if len(signalled) != 0 || s.cmd != nil {
		t.Fatalf("signalled %v, cmd = %v", signalled, s.cmd)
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

func TestLlamaServerGetsNoneOfTheAppsEnvironment(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "sk-secret")
	t.Setenv("OMP_NUM_THREADS", "1")
	m := New(t.TempDir(), "", 4)
	cmd := m.llamaCommand(8080)
	env := strings.Join(cmd.Env, "\n")
	if strings.Contains(env, "sk-secret") || strings.Contains(env, "OMP_NUM_THREADS") {
		t.Fatalf("the app's environment reached llama-server: %v", cmd.Env)
	}
	if !strings.Contains(env, "LD_LIBRARY_PATH="+m.path("bin/llama-"+llamaBuild)) || !slices.Contains(cmd.Args, "4") {
		t.Fatalf("env %v args %v", cmd.Env, cmd.Args)
	}
}

package localai

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/openai/openai-go/v3/option"

	"lemmary/backend/internal/i18n"
)

// ErrNotInstalled is what a job bound to a model whose files are missing gets:
// the volume was not kept, or someone deleted them. Nothing is downloaded from
// here; the admin reinstalls from the provider row.
var ErrNotInstalled = i18n.Errorf("Lemmary Engine is not set up for this. Open Admin → AI → Providers and choose Manage on it.")

// EmbeddingsBaseURL is what the embedding client is built with. Its transport
// replaces the host with the running llama-server's on every request.
const EmbeddingsBaseURL = "http://llama-server/v1"

const (
	llamaStartTimeout = time.Minute
	llamaBackoffMax   = 5 * time.Minute
)

// supervisor runs llama-server on a loopback port, started on first use and
// restarted on the next one after it dies, with a growing pause after each
// failed start so a broken install does not fork in a loop. A start runs on its
// own, so a caller that gives up waiting neither kills it nor counts a failure,
// and the lock is not held while the model loads.
type supervisor struct {
	m      *Manager
	logger *slog.Logger

	mu        sync.Mutex
	cmd       *exec.Cmd
	exited    chan struct{}
	addr      string
	starting  *startAttempt
	failures  int
	nextStart time.Time
	inflight  int
	lastUsed  time.Time
	idleTimer *time.Timer
}

type startAttempt struct {
	done    chan struct{}
	addr    string
	err     error
	stopped bool
}

func (m *Manager) embedder() *supervisor {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.llama == nil {
		m.llama = &supervisor{m: m, logger: slog.Default().With("component", "local_ai")}
	}
	return m.llama
}

// EmbeddingsClient is the HTTP client that points the OpenAI-compatible
// embedding client at llama-server, starting it first when it is not running.
// A transport rather than an SDK middleware: the SDK refuses a request whose
// origin a middleware changed.
func (m *Manager) EmbeddingsClient(timeout time.Duration) option.RequestOption {
	return option.WithHTTPClient(&http.Client{Timeout: timeout, Transport: llamaTransport{m}})
}

type llamaTransport struct{ m *Manager }

func (t llamaTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// http.Client hands over a request that was cancelled before it was sent,
	// and asking for the address would start llama-server for it.
	if err := req.Context().Err(); err != nil {
		return nil, err
	}
	s := t.m.embedder()
	done := s.begin()
	addr, err := s.address(req.Context())
	if err != nil {
		done()
		return nil, err
	}
	out := req.Clone(req.Context())
	out.URL.Scheme, out.URL.Host, out.Host = "http", addr, addr
	resp, err := http.DefaultTransport.RoundTrip(out)
	if err != nil {
		done()
		return nil, err
	}
	resp.Body = &countedBody{ReadCloser: resp.Body, done: done}
	return resp, nil
}

// countedBody ends its request's count when the caller has finished with the
// response, which is when llama-server has finished with the request.
type countedBody struct {
	io.ReadCloser
	done func()
}

func (b *countedBody) Close() error {
	defer b.done()
	return b.ReadCloser.Close()
}

// begin counts a request in, which keeps the idle stop off llama-server until
// the returned func counts it out; idle time runs from then.
func (s *supervisor) begin() func() {
	s.mu.Lock()
	s.inflight++
	s.mu.Unlock()
	return sync.OnceFunc(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.inflight--
		s.touchLocked()
	})
}

// WarmEmbeddings starts llama-server ahead of the first document, when
// embeddings are bound here and installed.
func (m *Manager) WarmEmbeddings() {
	if !m.Ready(JobEmbed, ModelEmbeddingGemma) {
		return
	}
	if _, err := m.embedder().address(context.Background()); err != nil {
		m.embedder().logger.Warn("llama-server did not start", "error", err)
	}
}

// StopEmbeddings ends llama-server, giving back its memory, when embeddings are
// no longer bound here and when the app stops.
func (m *Manager) StopEmbeddings() {
	s := m.embedder()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.starting != nil {
		s.starting.stopped = true
	}
	s.stopLocked()
}

func (s *supervisor) address(ctx context.Context) (string, error) {
	if !s.m.Ready(JobEmbed, ModelEmbeddingGemma) {
		return "", ErrNotInstalled
	}
	addr, a, err := s.attempt()
	if a == nil {
		return addr, err
	}
	select {
	case <-a.done:
		return a.addr, a.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// attempt returns the running server's address, or the start under way,
// beginning one when nothing runs.
func (s *supervisor) attempt() (string, *startAttempt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.starting != nil {
		return "", s.starting, nil
	}
	if s.cmd != nil {
		select {
		case <-s.exited:
			s.logger.Warn("llama-server exited; restarting it")
			s.cmd = nil
		default:
			s.touchLocked()
			return s.addr, nil, nil
		}
	}
	if wait := time.Until(s.nextStart); wait > 0 {
		return "", nil, fmt.Errorf("llama-server failed to start; next attempt in %s", wait.Round(time.Second))
	}
	a := &startAttempt{done: make(chan struct{})}
	s.starting = a
	go s.run(a)
	return "", a, nil
}

func (s *supervisor) run(a *startAttempt) {
	cmd, err := s.start(a)
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case cmd != nil && s.cmd != cmd:
		err = errors.New("llama-server was stopped while starting")
	case err == nil:
		s.failures = 0
		a.addr = s.addr
		s.touchLocked()
	default:
		if cmd != nil {
			s.stopLocked()
		}
		s.failures++
		s.nextStart = time.Now().Add(min(time.Duration(1<<min(s.failures, 9))*time.Second, llamaBackoffMax))
	}
	a.err = err
	s.starting = nil
	close(a.done)
}

// start launches llama-server and waits for it to answer, returning the
// process it launched, if any.
func (s *supervisor) start(a *startAttempt) (*exec.Cmd, error) {
	port, err := freePort()
	if err != nil {
		return nil, err
	}
	cmd := s.m.llamaCommand(port)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start llama-server: %w", err)
	}
	exited := make(chan struct{})
	go s.log(out)
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	s.mu.Lock()
	s.cmd, s.exited, s.addr = cmd, exited, addr
	if a.stopped {
		s.stopLocked()
	}
	s.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), llamaStartTimeout)
	defer cancel()
	for {
		if healthy(ctx, addr) {
			s.logger.Info("llama-server started", "addr", addr, "threads", s.m.threads)
			return cmd, nil
		}
		select {
		case <-exited:
			return cmd, errors.New("llama-server exited while starting; see the log")
		case <-ctx.Done():
			return cmd, fmt.Errorf("llama-server did not become ready: %w", ctx.Err())
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// llamaCommand is llama-server on a port. Like lit it gets none of the app's
// environment: no API keys, and none of the image's thread limits, which would
// override -t.
func (m *Manager) llamaCommand(port int) *exec.Cmd {
	llama, _ := findAsset("llama")
	gemma, _ := findAsset("embeddinggemma")
	bin := m.path(llama.Dir)
	cmd := exec.Command(filepath.Join(bin, "llama-server"),
		"--model", m.path(gemma.Dir, gemma.Files[0].Path),
		"--embedding", "--host", "127.0.0.1", "--port", strconv.Itoa(port),
		"-t", strconv.Itoa(m.threads), "-c", "2048", "-ub", "2048", "-np", "1",
	)
	cmd.Dir = bin
	cmd.Env = []string{"PATH=/usr/local/bin:/usr/bin:/bin", "LD_LIBRARY_PATH=" + bin}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return cmd
}

// touchLocked records a use under the same lock that hands the address out, so
// an idle stop cannot fall between a caller getting the address and using it.
func (s *supervisor) touchLocked() {
	if s.m.idle <= 0 {
		return
	}
	s.lastUsed = time.Now()
	if s.idleTimer == nil {
		s.idleTimer = time.AfterFunc(s.m.idle, s.stopIfIdle)
	}
}

// stopIfIdle gives llama-server's memory back once nothing has asked for it for
// m.idle; the next request starts it again.
func (s *supervisor) stopIfIdle() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cmd == nil || s.starting != nil {
		s.idleTimer = nil
		return
	}
	left := s.m.idle - time.Since(s.lastUsed)
	if s.inflight > 0 {
		left = s.m.idle
	}
	if left > 0 {
		s.idleTimer.Reset(left)
		return
	}
	s.logger.Info("stopping idle llama-server", "idle", s.m.idle)
	s.stopLocked()
	s.idleTimer = nil
}

func (s *supervisor) stopLocked() {
	if s.cmd == nil {
		return
	}
	select {
	case <-s.exited:
		// Reaped already: by now its pid may be another process's.
	default:
		_ = killGroup(s.cmd.Process.Pid)
		<-s.exited
	}
	s.cmd = nil
}

// killGroup ends the whole group: llama-server is the leader, and nothing it
// starts should outlive it. A var so a test can see what is signalled.
var killGroup = func(pid int) error {
	return syscall.Kill(-pid, syscall.SIGKILL)
}

func (s *supervisor) log(r io.Reader) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		s.logger.Debug("llama-server", "line", sc.Text())
	}
}

func healthy(ctx context.Context, addr string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/health", nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

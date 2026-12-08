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
	"os"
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
var ErrNotInstalled = i18n.Errorf("Lemmary Local AI is not set up for this. Open Admin → AI → Providers and choose Manage on it.")

// EmbeddingsBaseURL is what the embedding client is built with. Its transport
// replaces the host with the running llama-server's on every request.
const EmbeddingsBaseURL = "http://llama-server/v1"

const (
	llamaStartTimeout = time.Minute
	llamaBackoffMax   = 5 * time.Minute
)

// supervisor runs llama-server on a loopback port, started on first use and
// restarted on the next one after it dies, with a growing pause after each
// failed start so a broken install does not fork in a loop.
type supervisor struct {
	m      *Manager
	logger *slog.Logger

	mu        sync.Mutex
	cmd       *exec.Cmd
	exited    chan struct{}
	addr      string
	failures  int
	nextStart time.Time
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
	addr, err := t.m.embedder().address(req.Context())
	if err != nil {
		return nil, err
	}
	out := req.Clone(req.Context())
	out.URL.Scheme, out.URL.Host, out.Host = "http", addr, addr
	return http.DefaultTransport.RoundTrip(out)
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
	s.stopLocked()
}

func (s *supervisor) address(ctx context.Context) (string, error) {
	if !s.m.Ready(JobEmbed, ModelEmbeddingGemma) {
		return "", ErrNotInstalled
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cmd != nil {
		select {
		case <-s.exited:
			s.logger.Warn("llama-server exited; restarting it")
			s.cmd = nil
		default:
			return s.addr, nil
		}
	}
	if wait := time.Until(s.nextStart); wait > 0 {
		return "", fmt.Errorf("llama-server failed to start; next attempt in %s", wait.Round(time.Second))
	}
	if err := s.start(ctx); err != nil {
		s.failures++
		s.nextStart = time.Now().Add(min(time.Duration(1<<min(s.failures, 9))*time.Second, llamaBackoffMax))
		return "", err
	}
	s.failures = 0
	return s.addr, nil
}

func (s *supervisor) start(ctx context.Context) error {
	port, err := freePort()
	if err != nil {
		return err
	}
	llama, _ := findAsset("llama")
	gemma, _ := findAsset("embeddinggemma")
	bin := s.m.path(llama.Dir)
	cmd := exec.Command(filepath.Join(bin, "llama-server"),
		"--model", s.m.path(gemma.Dir, gemma.Files[0].Path),
		"--embedding", "--host", "127.0.0.1", "--port", strconv.Itoa(port),
		"-t", strconv.Itoa(s.m.threads), "-c", "2048", "-ub", "2048", "-np", "1",
	)
	cmd.Dir = bin
	cmd.Env = append(os.Environ(), "LD_LIBRARY_PATH="+bin)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start llama-server: %w", err)
	}
	exited := make(chan struct{})
	go s.log(out)
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()
	s.cmd, s.exited, s.addr = cmd, exited, net.JoinHostPort("127.0.0.1", strconv.Itoa(port))

	ctx, cancel := context.WithTimeout(ctx, llamaStartTimeout)
	defer cancel()
	for {
		if healthy(ctx, s.addr) {
			s.logger.Info("llama-server started", "addr", s.addr, "threads", s.m.threads)
			return nil
		}
		select {
		case <-exited:
			s.cmd = nil
			return errors.New("llama-server exited while starting; see the log")
		case <-ctx.Done():
			s.stopLocked()
			return fmt.Errorf("llama-server did not become ready: %w", ctx.Err())
		case <-time.After(200 * time.Millisecond):
		}
	}
}

func (s *supervisor) stopLocked() {
	if s.cmd == nil {
		return
	}
	// The whole group: llama-server is the leader, and nothing it starts
	// should outlive it.
	_ = syscall.Kill(-s.cmd.Process.Pid, syscall.SIGKILL)
	<-s.exited
	s.cmd = nil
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

package localai

import (
	"context"
	"errors"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestLitCommandArgvAndEnv(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "sk-secret")
	m := New(t.TempDir(), "", 3)
	if _, err := m.LitCommand(context.Background(), ModelTesseract, "/tmp/a.pdf"); !errors.Is(err, ErrNotInstalled) {
		t.Fatalf("err = %v before install, want ErrNotInstalled", err)
	}
	markInstalled(t, m, "lit", "tessdata", "ocria")

	tess, err := m.LitCommand(context.Background(), ModelTesseract, "/tmp/a.pdf")
	if err != nil {
		t.Fatal(err)
	}
	args := strings.Join(tess.Args[1:], " ")
	want := "parse /tmp/a.pdf --format text --ocr-backend tesseract --num-workers 3 --quiet --ocr-language eng+deu+rus --tessdata-path " + m.path("tessdata")
	if args != want {
		t.Fatalf("argv = %q\nwant   %q", args, want)
	}
	if tess.Path != m.path("bin/lit-2.23.0/lit") {
		t.Fatalf("runs %s", tess.Path)
	}
	for _, kv := range []string{"HOME=" + m.path("home"), "LITEPARSE_MODEL_DIR=" + m.path("models")} {
		if !slices.Contains(tess.Env, kv) {
			t.Errorf("env lacks %s: %v", kv, tess.Env)
		}
	}
	if strings.Contains(strings.Join(tess.Env, "\n"), "sk-secret") {
		t.Fatal("the app's environment, API keys included, reached lit")
	}

	ocria, err := m.LitCommand(context.Background(), ModelOCRiaNano, "/tmp/a.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(ocria.Env, "ORT_DYLIB_PATH="+m.path("models/ocria-nano/runtime/"+ortLib(runtime.GOOS))) {
		t.Fatalf("ocria-nano env lacks ONNX Runtime: %v", ocria.Env)
	}
	if slices.Contains(ocria.Args, "--tessdata-path") || !slices.Contains(ocria.Args, "ocria-nano") {
		t.Fatalf("ocria-nano argv = %v", ocria.Args)
	}
}

// A document that times out must not leave lit's OCR workers running: the
// deadline kills the whole process group, children included.
func TestLitCommandTimeoutKillsTheProcessGroup(t *testing.T) {
	m := New(t.TempDir(), "", 1)
	markInstalled(t, m, "lit", "tessdata")
	script := "#!/bin/sh\nsleep 30 &\necho $! > \"$HOME/child.pid\"\nwait\n"
	if err := os.WriteFile(m.path("bin/lit-2.23.0/lit"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	cmd, err := m.LitCommand(ctx, ModelTesseract, "/tmp/a.pdf")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if err := cmd.Run(); err == nil {
		t.Fatal("a hung lit returned no error")
	}
	if time.Since(start) > 4*time.Second {
		t.Fatalf("returned after %s; the deadline did not end it", time.Since(start))
	}
	raw, err := os.ReadFile(m.path("home", "child.pid"))
	if err != nil {
		t.Fatal(err)
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(string(raw)))
	deadline := time.Now().Add(2 * time.Second)
	for syscall.Kill(pid, 0) == nil {
		if time.Now().After(deadline) {
			t.Fatalf("child %d survived its group being killed", pid)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

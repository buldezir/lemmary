package localai

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

// LitCommand is `lit parse` of one file on an OCR engine this manager
// installed. Its environment holds only what lit needs: the app's own carries
// API keys. The context's deadline kills the whole process group, so no OCR
// worker outlives a document that timed out.
func (m *Manager) LitCommand(ctx context.Context, model, file string) (*exec.Cmd, error) {
	if !m.Ready(JobOCR, model) {
		return nil, ErrNotInstalled
	}
	lit, _ := findAsset("lit")
	home := m.path("home")
	if err := os.MkdirAll(home, 0o700); err != nil {
		return nil, err
	}
	args := []string{"parse", file, "--format", "text", "--ocr-backend", model,
		"--num-workers", strconv.Itoa(m.threads), "--quiet"}
	env := []string{
		"PATH=/usr/local/bin:/usr/bin:/bin",
		"HOME=" + home,
		// lit looks for ocria-nano in $LITEPARSE_MODEL_DIR/ocria-nano.
		"LITEPARSE_MODEL_DIR=" + m.path("models"),
	}
	switch model {
	case ModelTesseract:
		tessdata, _ := findAsset("tessdata")
		args = append(args, "--ocr-language", "eng+deu+rus", "--tessdata-path", m.path(tessdata.Dir))
	case ModelOCRiaNano:
		ocria, _ := findAsset("ocria")
		env = append(env, "ORT_DYLIB_PATH="+m.path(ocria.Dir, "runtime", "libonnxruntime.so."+ortVersion))
	}
	cmd := exec.CommandContext(ctx, m.path(lit.Dir, "lit"), args...)
	cmd.Env = env
	cmd.Dir = home
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second
	return cmd, nil
}

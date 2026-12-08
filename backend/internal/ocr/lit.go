package ocr

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	"lemmary/backend/internal/aiprovider"
	"lemmary/backend/internal/localai"
)

// LitProvider reads a document with LiteParse, installed by the built-in
// Lemmary Local AI provider. LiteParse takes a PDF's text layer where there is
// one and runs OCR only on the pages without.
type LitProvider struct {
	model   string
	command func(ctx context.Context, file string) (*exec.Cmd, error)
}

func NewLitProvider(local *localai.Manager, model string) *LitProvider {
	return &LitProvider{model: model, command: func(ctx context.Context, file string) (*exec.Cmd, error) {
		return local.LitCommand(ctx, model, file)
	}}
}

func (p *LitProvider) Name() string { return aiprovider.SDKLemmaryLocalAI }

// MaxConcurrency is one: lit already spreads a document's pages over
// LOCAL_AI_THREADS cores, and a second document would only queue behind it.
func (p *LitProvider) MaxConcurrency() int { return 1 }

func (p *LitProvider) ExtractText(ctx context.Context, filePath string, _ string) (string, error) {
	cmd, err := p.command(ctx, filePath)
	if err != nil {
		return "", err
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("lit %s: %w", p.model, ctx.Err())
		}
		return "", fmt.Errorf("lit %s: %w: %s", p.model, err, lastLine(stderr.String()))
	}
	text := cleanLitText(stdout.String())
	if text == "" {
		return "", fmt.Errorf("lit %s %w", p.model, ErrEmptyText)
	}
	return text, nil
}

var (
	litPageMarker = regexp.MustCompile(`(?m)^--- Page \d+ ---$`)
	trailingSpace = regexp.MustCompile(`(?m)[ \t]+$`)
	blankRuns     = regexp.MustCompile(`\n{3,}`)
)

// cleanLitText drops lit's page markers and the blank lines its layout
// reconstruction pads with, keeping one empty line between blocks.
func cleanLitText(s string) string {
	s = litPageMarker.ReplaceAllString(s, "")
	s = trailingSpace.ReplaceAllString(s, "")
	return strings.TrimSpace(blankRuns.ReplaceAllString(s, "\n\n"))
}

func lastLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.LastIndexByte(s, '\n'); i >= 0 {
		s = s[i+1:]
	}
	return s
}

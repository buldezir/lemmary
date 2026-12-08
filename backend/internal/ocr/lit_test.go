package ocr

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func fakeLit(script string) *LitProvider {
	return &LitProvider{model: "tesseract", command: func(ctx context.Context, _ string) (*exec.Cmd, error) {
		return exec.CommandContext(ctx, "sh", "-c", script), nil
	}}
}

func TestLitTextLosesPageMarkersAndPadding(t *testing.T) {
	t.Parallel()
	got, err := fakeLit(`printf -- '\n--- Page 1 ---\n  Rechnung   \n\n\n\n\nBetrag 84,20 EUR\n\n--- Page 2 ---\nСчёт\n\n\n'`).
		ExtractText(context.Background(), "x.pdf", "application/pdf")
	if err != nil {
		t.Fatal(err)
	}
	if want := "Rechnung\n\nBetrag 84,20 EUR\n\nСчёт"; got != want {
		t.Fatalf("text = %q", got)
	}
}

func TestLitWithNothingToReadIsEmptyText(t *testing.T) {
	t.Parallel()
	_, err := fakeLit(`printf -- '\n--- Page 1 ---\n\n'`).ExtractText(context.Background(), "x.png", "image/png")
	if !errors.Is(err, ErrEmptyText) {
		t.Fatalf("err = %v, want ErrEmptyText", err)
	}
}

func TestLitFailureNamesWhatLitSaid(t *testing.T) {
	t.Parallel()
	_, err := fakeLit(`echo starting >&2; echo "unsupported file format" >&2; exit 2`).
		ExtractText(context.Background(), "x.bin", "application/octet-stream")
	if err == nil || !strings.Contains(err.Error(), "unsupported file format") {
		t.Fatalf("err = %v", err)
	}
}

func TestLitIsOneDocumentAtATime(t *testing.T) {
	t.Parallel()
	var p Provider = withMetrics(NewLitProvider(nil, "tesseract"), "lemmary_local_ai", "tesseract")
	limited, ok := p.(LimitedConcurrency)
	if !ok || limited.MaxConcurrency() != 1 {
		t.Fatal("the metrics wrapper hides the one-at-a-time limit")
	}
}

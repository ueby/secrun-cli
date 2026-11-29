package cli

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestBannerArtIsPrintableASCIIWithin80Columns(t *testing.T) {
	t.Parallel()

	for i, line := range strings.Split(strings.TrimSuffix(bannerArt, "\n"), "\n") {
		if len(line) > 80 {
			t.Errorf("linha %d tem %d colunas (máximo 80): %q", i+1, len(line), line)
		}
		for _, r := range line {
			if r < 0x20 || r > 0x7e {
				t.Errorf("linha %d contém caractere não ASCII imprimível %q", i+1, r)
			}
		}
	}
	if len(bannerTagline)+2 > 80 {
		t.Errorf("lema com %d colunas (máximo 78)", len(bannerTagline))
	}
}

func TestHelpShowsBanner(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{{"help"}, {"--help"}, {"-h"}} {
		h := newHarness(nil, nil)
		if code := h.app.Run(t.Context(), args); code != ExitOK {
			t.Fatalf("Run(%v) = %d", args, code)
		}
		out := h.stdout.String()
		if !strings.HasPrefix(out, bannerArt) || !strings.Contains(out, bannerTagline) || !strings.Contains(out, "Uso:") {
			t.Errorf("Run(%v): ajuda sem banner/lema/uso:\n%s", args, out)
		}
	}

	// Sem argumentos: banner + ajuda no stderr, com código de uso incorreto.
	h := newHarness(nil, nil)
	if code := h.app.Run(t.Context(), nil); code != ExitUsage || !strings.HasPrefix(h.stderr.String(), bannerArt) {
		t.Errorf("sem argumentos: código %d, stderr:\n%s", code, h.stderr)
	}
}

func TestBannerNotShownOutsideGeneralHelp(t *testing.T) {
	t.Parallel()

	marker := strings.SplitN(bannerArt, "\n", 2)[0]
	cases := [][]string{
		{"version"},
		{"run", "--help"},
		{"run", "--secret-id", "a", "--", "app"},
		{"nope"},
	}
	for _, args := range cases {
		h := newHarness(nil, fakeFetcher{values: map[string]string{}})
		h.app.Run(t.Context(), args)
		if out := h.stdout.String() + h.stderr.String(); strings.Contains(out, marker) {
			t.Errorf("Run(%v) não deveria exibir o banner:\n%s", args, out)
		}
	}

	h := newHarness(nil, nil)
	h.app.Run(t.Context(), []string{"version"})
	if lines := strings.Count(strings.TrimSpace(h.stdout.String()), "\n"); lines != 0 {
		t.Errorf("version deveria ter uma única linha:\n%s", h.stdout)
	}
}

func TestBannerColor(t *testing.T) {
	t.Parallel()

	terminal := func(io.Writer) bool { return true }
	tests := []struct {
		name      string
		env       map[string]string
		isTTY     func(io.Writer) bool
		wantColor bool
	}{
		{name: "terminal interativo", isTTY: terminal, wantColor: true},
		{name: "pipe ou arquivo", isTTY: func(io.Writer) bool { return false }},
		{name: "NO_COLOR", env: map[string]string{"NO_COLOR": "1"}, isTTY: terminal},
		{name: "TERM=dumb", env: map[string]string{"TERM": "dumb"}, isTTY: terminal},
		{name: "detecção padrão em buffer", isTTY: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(tt.env, nil)
			h.app.IsTerminal = tt.isTTY
			h.app.Run(t.Context(), []string{"help"})
			out := h.stdout.String()
			if got := strings.Contains(out, "\x1b["); got != tt.wantColor {
				t.Errorf("cor = %v, esperado %v:\n%q", got, tt.wantColor, out[:min(len(out), 120)])
			}
			if tt.wantColor && !strings.HasPrefix(out, ansiGreen) {
				t.Errorf("banner deveria começar com verde: %q", out[:20])
			}
		})
	}
}

func TestIsCharDeviceRejectsNonFiles(t *testing.T) {
	t.Parallel()

	if isCharDevice(&bytes.Buffer{}) {
		t.Error("buffer não é terminal")
	}
}

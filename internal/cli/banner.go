package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/ueby/secrun-cli/internal/version"
)

// bannerArt é a identidade visual do secrun (a chave da arte de social preview
// e o nome). Usa apenas ASCII imprimível e cabe em 80 colunas; um teste
// garante as duas coisas.
//
// O banner aparece só na ajuda geral. Nunca é exibido em "run" (ENTRYPOINT
// dos containers: poluiria os logs da aplicação) nem em "version" (lido por
// scripts e pelo install.sh).
const bannerArt = `     .--.                 ___  ___  ___ _ __ _   _ _ __
    / () \_____________  / __|/ _ \/ __| '__| | | | '_ \
    \    /----._.-._.-'  \__ \  __/ (__| |  | |_| | | | |
     '--'     |_| |_|    |___/\___|\___|_|   \__,_|_| |_|
`

const bannerTagline = "Injeta segredos do AWS Secrets Manager no ambiente de containers ECS/EKS."

// Sequências ANSI usadas quando a saída é um terminal interativo.
const (
	ansiGreen = "\x1b[32m"
	ansiDim   = "\x1b[2m"
	ansiReset = "\x1b[0m"
)

// writeBanner escreve o banner em w; colorido apenas se colorEnabled(w).
func (a *App) writeBanner(w io.Writer) {
	art, dim, reset := bannerArt, "", ""
	if a.colorEnabled(w) {
		art = ansiGreen + bannerArt + ansiReset
		dim, reset = ansiDim, ansiReset
	}
	fmt.Fprint(w, art)
	fmt.Fprintf(w, "\n  %s\n  %s%s%s\n\n", bannerTagline, dim, version.Get().Version, reset)
}

// colorEnabled informa se w aceita cores: precisa ser um terminal interativo,
// e as convenções NO_COLOR (https://no-color.org) e TERM=dumb são respeitadas.
func (a *App) colorEnabled(w io.Writer) bool {
	if a.Getenv("NO_COLOR") != "" || a.Getenv("TERM") == "dumb" {
		return false
	}
	isTerminal := a.IsTerminal
	if isTerminal == nil {
		isTerminal = isCharDevice
	}
	return isTerminal(w)
}

// isCharDevice detecta um terminal sem dependências externas: os.Stdout e
// os.Stderr apontam para um dispositivo de caractere quando ligados a um TTY.
func isCharDevice(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

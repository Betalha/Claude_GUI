package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

// Apps abertos pelo Finder/Dock (macOS) ou por um .desktop (Linux) não herdam o
// PATH do shell — recebem apenas o mínimo do launchd/systemd. Por isso tanto o
// binário 'claude' quanto o 'node' que ele usa precisam ser procurados nos
// diretórios usuais de instalação, e não só no PATH herdado.

var (
	resolveOnce sync.Once
	claudeBin   string // caminho do 'claude' (vazio se não encontrado)
	claudeEnv   string // PATH ampliado usado nos subprocessos
)

// extraBinDirs lista os diretórios onde o claude/node costumam ser instalados.
func extraBinDirs() []string {
	dirs := []string{
		"/opt/homebrew/bin", // Homebrew (Apple Silicon)
		"/usr/local/bin",    // Homebrew (Intel) e instalações manuais
		"/usr/bin",
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return dirs
	}
	dirs = append(dirs,
		filepath.Join(home, ".claude", "local"), // instalador oficial do Claude Code
		filepath.Join(home, ".local", "bin"),
		filepath.Join(home, "bin"),
		filepath.Join(home, ".bun", "bin"),
		filepath.Join(home, ".volta", "bin"),
		filepath.Join(home, ".asdf", "shims"),
	)
	// versões do node gerenciadas pelo nvm
	if nvm, err := filepath.Glob(filepath.Join(home, ".nvm", "versions", "node", "*", "bin")); err == nil {
		dirs = append(dirs, nvm...)
	}
	return dirs
}

// isExecutable indica se o caminho é um arquivo com bit de execução.
func isExecutable(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir() && fi.Mode()&0111 != 0
}

func resolveClaude() {
	dirs := extraBinDirs()

	// PATH ampliado = o do processo + os diretórios usuais ainda ausentes.
	claudeEnv = os.Getenv("PATH")
	present := map[string]bool{}
	for _, d := range filepath.SplitList(claudeEnv) {
		present[d] = true
	}
	for _, d := range dirs {
		if !present[d] {
			claudeEnv += string(os.PathListSeparator) + d
			present[d] = true
		}
	}

	// procura o binário: primeiro no PATH herdado, depois nos diretórios extras.
	if bin, err := exec.LookPath("claude"); err == nil {
		claudeBin = bin
		return
	}
	for _, d := range dirs {
		if candidate := filepath.Join(d, "claude"); isExecutable(candidate) {
			claudeBin = candidate
			return
		}
	}
}

// claudeExe retorna o caminho do binário 'claude' ("" se não encontrado).
func claudeExe() string {
	resolveOnce.Do(resolveClaude)
	return claudeBin
}

// claudeCommand monta um exec.Cmd do 'claude' com o PATH ampliado no ambiente,
// para que o próprio CLI encontre o node e demais dependências.
func claudeCommand(args ...string) (*exec.Cmd, error) {
	bin := claudeExe()
	if bin == "" {
		return nil, fmt.Errorf("binário 'claude' não encontrado no PATH")
	}
	cmd := exec.Command(bin, args...)
	cmd.Env = append(os.Environ(), "PATH="+claudeEnv)
	return cmd, nil
}

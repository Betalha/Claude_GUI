//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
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

// binaryNames são os nomes possíveis do executável do Claude.
func binaryNames() []string { return []string{"claude"} }

// isExecutable indica se o caminho é um arquivo com bit de execução.
func isExecutable(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir() && fi.Mode()&0111 != 0
}

// newCommand executa o binário diretamente.
func newCommand(bin string, args ...string) *exec.Cmd {
	return exec.Command(bin, args...)
}

// hideWindow não faz nada fora do Windows (não há console para esconder).
func hideWindow(*exec.Cmd) {}

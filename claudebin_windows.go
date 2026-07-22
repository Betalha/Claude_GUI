//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// createNoWindow (CREATE_NO_WINDOW) impede que o subprocesso aloque um console.
// Sem isso, cada turno faz piscar uma janela preta: o app é compilado como
// GUI-subsystem e o 'claude' é um programa de console.
const createNoWindow = 0x08000000

// extraBinDirs lista os diretórios onde o claude/node costumam ser instalados
// no Windows — instalador nativo, npm global, gerenciadores de pacote.
func extraBinDirs() []string {
	var dirs []string
	add := func(parts ...string) {
		if parts[0] == "" {
			return
		}
		dirs = append(dirs, filepath.Join(parts...))
	}

	home, _ := os.UserHomeDir()
	add(home, ".local", "bin")    // instalador oficial (install.ps1)
	add(home, ".claude", "local") // instalação local do Claude Code
	add(os.Getenv("LOCALAPPDATA"), "Programs", "claude")
	add(os.Getenv("APPDATA"), "npm") // npm -g
	add(os.Getenv("ProgramFiles"), "nodejs")
	add(home, ".bun", "bin")
	add(home, "scoop", "shims")
	add(os.Getenv("ProgramData"), "chocolatey", "bin")

	return dirs
}

// binaryNames cobre o instalador nativo (.exe) e os wrappers do npm/PowerShell.
func binaryNames() []string {
	return []string{"claude.exe", "claude.cmd", "claude.bat", "claude.ps1"}
}

// isExecutable no Windows é só "o arquivo existe": não há bit de execução, a
// executabilidade vem da extensão.
func isExecutable(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir()
}

// newCommand escolhe o interpretador certo pela extensão. O CreateProcess do
// Windows não executa .cmd/.bat/.ps1 diretamente — precisa do cmd.exe ou do
// PowerShell, e o os/exec do Go se recusa a adivinhar isso por nós.
func newCommand(bin string, args ...string) *exec.Cmd {
	switch strings.ToLower(filepath.Ext(bin)) {
	case ".cmd", ".bat":
		return exec.Command("cmd.exe", append([]string{"/c", bin}, args...)...)
	case ".ps1":
		return exec.Command("powershell.exe",
			append([]string{"-NoProfile", "-ExecutionPolicy", "Bypass", "-File", bin}, args...)...)
	default:
		return exec.Command(bin, args...)
	}
}

// hideWindow suprime o console do subprocesso.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}

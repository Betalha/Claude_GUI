package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

// Apps abertos pelo Finder/Dock (macOS), por um .desktop (Linux) ou pelo
// Explorer (Windows) não herdam o PATH do shell — recebem apenas o mínimo do
// launchd/systemd/Explorer. Por isso tanto o binário 'claude' quanto o 'node'
// que ele usa precisam ser procurados nos diretórios usuais de instalação, e
// não só no PATH herdado.
//
// As partes específicas de cada plataforma — quais diretórios procurar, quais
// nomes de arquivo o binário pode ter e como esconder a janela de console —
// ficam em claudebin_unix.go e claudebin_windows.go.

var (
	resolveOnce sync.Once
	claudeBin   string // caminho do 'claude' (vazio se não encontrado)
	claudeEnv   string // PATH ampliado usado nos subprocessos
)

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
	// No Windows o LookPath já resolve as extensões do PATHEXT.
	if bin, err := exec.LookPath("claude"); err == nil {
		claudeBin = bin
		return
	}
	for _, d := range dirs {
		for _, name := range binaryNames() {
			if candidate := filepath.Join(d, name); isExecutable(candidate) {
				claudeBin = candidate
				return
			}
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
	cmd := newCommand(bin, args...)
	cmd.Env = append(os.Environ(), "PATH="+claudeEnv)
	hideWindow(cmd)
	return cmd, nil
}

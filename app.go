package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
)

// App struct
type App struct {
	ctx    context.Context
	claude *ClaudeManager
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		claude: NewClaudeManager(),
	}
}

// startup é chamado quando o app inicia.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.claude.setContext(ctx)

	// diretório de trabalho padrão = home do usuário
	if home, err := os.UserHomeDir(); err == nil {
		a.claude.SetCwd(home)
	}
}

// ---- Bindings expostos ao frontend ----

// CheckClaudeCLI verifica se o binário 'claude' está disponível e retorna a versão.
func (a *App) CheckClaudeCLI() map[string]any {
	path, err := exec.LookPath("claude")
	if err != nil {
		return map[string]any{"available": false, "error": "binário 'claude' não encontrado no PATH"}
	}
	out, verr := exec.Command("claude", "--version").Output()
	version := ""
	if verr == nil {
		version = strings.TrimSpace(string(out))
	}
	return map[string]any{"available": true, "path": path, "version": version}
}

// SendMessage envia uma mensagem do usuário para o Claude.
func (a *App) SendMessage(text string) error {
	return a.claude.Send(text)
}

// RunSkill executa uma skill enviando o comando /nome.
func (a *App) RunSkill(name string) error {
	name = strings.TrimPrefix(name, "/")
	return a.claude.Send("/" + name)
}

// SetModel troca o modelo (opus/sonnet/haiku ou nome completo).
func (a *App) SetModel(model string) {
	a.claude.SetModel(model)
}

// NewConversation reinicia a sessão (nova conversa).
func (a *App) NewConversation() {
	a.claude.Reset()
}

// IsBusy indica se há um turno em andamento.
func (a *App) IsBusy() bool {
	return a.claude.IsRunning()
}

// GetWorkingDir retorna o diretório de trabalho atual da sessão.
func (a *App) GetWorkingDir() string {
	a.claude.mu.Lock()
	defer a.claude.mu.Unlock()
	return a.claude.cwd
}

// SetWorkingDir altera o diretório de trabalho da sessão.
func (a *App) SetWorkingDir(dir string) {
	a.claude.SetCwd(dir)
}

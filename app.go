package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx       context.Context
	claude    *ClaudeManager
	skillsDir string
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
	cmd, err := claudeCommand("--version")
	if err != nil {
		return map[string]any{"available": false, "error": err.Error()}
	}
	version := ""
	if out, verr := cmd.Output(); verr == nil {
		version = strings.TrimSpace(string(out))
	}
	return map[string]any{"available": true, "path": claudeExe(), "version": version}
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

// SelectSkillsDirectory abre o diálogo nativo para selecionar pasta de skills.
func (a *App) SelectSkillsDirectory() (string, error) {
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Selecionar pasta de skills",
	})
	if err != nil {
		return "", err
	}
	if dir != "" {
		a.skillsDir = dir
		if err := a.SetupSkillsPlugin(dir); err != nil {
			return dir, fmt.Errorf("erro ao configurar plugin: %w", err)
		}
		a.claude.SetSkillsPluginDir(dir)
	}
	return dir, nil
}

// ListSkillsFromDirectory retorna os nomes das subpastas (skills) no diretório.
func (a *App) ListSkillsFromDirectory(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var skills []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		if hasMDFiles(filepath.Join(dir, name)) {
			skills = append(skills, name)
		}
	}
	return skills, nil
}

// GetSkillsDir retorna o diretório de skills atualmente configurado.
func (a *App) GetSkillsDir() string {
	return a.skillsDir
}

// ClearSkillsDir reseta o diretório de skills (volta a usar skills do CLI).
func (a *App) ClearSkillsDir() {
	a.skillsDir = ""
	a.claude.SetSkillsPluginDir("")
}

// GetSkillContent lê e retorna o conteúdo concatenado dos arquivos .md de uma skill.
func (a *App) GetSkillContent(skillName string) (string, error) {
	if a.skillsDir == "" {
		return "", fmt.Errorf("nenhum diretório de skills configurado")
	}
	skillDir := filepath.Join(a.skillsDir, skillName)
	entries, err := os.ReadDir(skillDir)
	if err != nil {
		return "", err
	}
	var parts []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(skillDir, e.Name()))
		if err != nil {
			return "", err
		}
		parts = append(parts, string(data))
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("nenhum arquivo .md encontrado em %s", skillDir)
	}
	return strings.Join(parts, "\n\n"), nil
}

// hasMDFiles verifica se um diretório contém ao menos um arquivo .md.
func hasMDFiles(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			return true
		}
	}
	return false
}

// pluginConfig é a estrutura do .claude-plugin/plugin.json
type pluginConfig struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Skills      []string `json:"skills"`
}

// SetupSkillsPlugin cria/atualiza a estrutura de plugin do Claude no diretório.
func (a *App) SetupSkillsPlugin(dir string) error {
	pluginDir := filepath.Join(dir, ".claude-plugin")
	if err := os.MkdirAll(pluginDir, 0755); err != nil {
		return err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	var skills []string
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		skillDir := filepath.Join(dir, e.Name())
		if !hasMDFiles(skillDir) {
			continue
		}
		ensureSkillMD(skillDir)
		skills = append(skills, "./"+e.Name())
	}

	cfg := pluginConfig{
		Name:        "nuevo-gui-skills",
		Description: "Skills carregadas pelo Nuevo GUI",
		Skills:      skills,
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "plugin.json"), data, 0644); err != nil {
		return err
	}

	return nil
}

// ensureSkillMD cria SKILL.md em um diretório se não existir.
func ensureSkillMD(skillDir string) {
	skillMDPath := filepath.Join(skillDir, "SKILL.md")
	if _, err := os.Stat(skillMDPath); err == nil {
		return // já existe
	}

	entries, err := os.ReadDir(skillDir)
	if err != nil {
		return
	}

	var parts []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(skillDir, e.Name()))
		if err != nil {
			continue
		}
		parts = append(parts, string(data))
	}
	if len(parts) == 0 {
		return
	}

	body := strings.Join(parts, "\n\n")
	name := filepath.Base(skillDir)
	desc := extractDescription(body, name)

	skillMD := fmt.Sprintf("---\nname: %s\ndescription: >-\n  %s\n---\n\n%s\n", toKebabCase(name), desc, body)
	os.WriteFile(skillMDPath, []byte(skillMD), 0644)
}

// extractDescription pega a primeira linha não-vazia do corpo como descrição.
func extractDescription(body string, fallback string) string {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			if len(line) > 200 {
				line = line[:200]
			}
			return line
		}
	}
	return "Skill: " + fallback
}

// toKebabCase converte um nome para kebab-case (lowercase + hífens).
func toKebabCase(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "_", "-")
	return s
}

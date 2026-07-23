package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os/exec"
	"sync"
)

// Emitter entrega um evento ao frontend, via runtime do Wails. É uma indireção
// (o entrypoint injeta a função em SetEmitter) para o ClaudeManager não depender
// do Wails diretamente — o que também deixa o parser testável sem subir a UI.
type Emitter func(event string, data any)

// ClaudeManager gerencia um subprocesso do Claude CLI por turno, mantendo a
// continuidade da conversa via session_id (--resume).
type ClaudeManager struct {
	emitFn Emitter

	mu              sync.Mutex
	cmd             *exec.Cmd
	running         bool
	sessionID       string
	model           string
	cwd             string
	skillsPluginDir string

	// acumuladores da sessão
	contextWindow int
	lastModel     string
	totalCost     float64
}

// NewClaudeManager cria o gerenciador.
func NewClaudeManager() *ClaudeManager {
	return &ClaudeManager{
		model: "opus",
	}
}

// SetEmitter define como os eventos chegam ao frontend.
func (m *ClaudeManager) SetEmitter(e Emitter) {
	m.mu.Lock()
	m.emitFn = e
	m.mu.Unlock()
}

func (m *ClaudeManager) emit(event string, data any) {
	m.mu.Lock()
	fn := m.emitFn
	m.mu.Unlock()
	if fn != nil {
		fn(event, data)
	}
}

// IsRunning informa se há um turno em andamento.
func (m *ClaudeManager) IsRunning() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.running
}

// SetModel altera o modelo usado nos próximos turnos.
func (m *ClaudeManager) SetModel(model string) {
	m.mu.Lock()
	m.model = model
	m.mu.Unlock()
}

// SetCwd define o diretório de trabalho da sessão do Claude.
func (m *ClaudeManager) SetCwd(cwd string) {
	m.mu.Lock()
	m.cwd = cwd
	m.mu.Unlock()
}

// SetSkillsPluginDir define o diretório do plugin de skills (--plugin-dir).
func (m *ClaudeManager) SetSkillsPluginDir(dir string) {
	m.mu.Lock()
	m.skillsPluginDir = dir
	m.mu.Unlock()
}

// Reset zera a sessão (nova conversa).
func (m *ClaudeManager) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessionID = ""
	m.contextWindow = 0
	m.totalCost = 0
}

// Send envia uma mensagem do usuário e processa a resposta em streaming.
// Roda em goroutine — retorna imediatamente após iniciar.
func (m *ClaudeManager) Send(prompt string) error {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return fmt.Errorf("já existe um turno em andamento")
	}
	m.running = true
	model := m.model
	sessionID := m.sessionID
	cwd := m.cwd
	skillsPluginDir := m.skillsPluginDir
	m.mu.Unlock()

	go m.runTurn(prompt, model, sessionID, cwd, skillsPluginDir)
	return nil
}

func (m *ClaudeManager) runTurn(prompt, model, sessionID, cwd, skillsPluginDir string) {
	defer func() {
		m.mu.Lock()
		m.running = false
		m.mu.Unlock()
		m.emit(EvtStatus, StatusPayload{State: "idle"})
	}()

	m.emit(EvtStatus, StatusPayload{State: "running"})

	args := []string{
		"-p", prompt,
		"--output-format", "stream-json",
		"--verbose",
		"--model", model,
		"--permission-mode", "bypassPermissions",
	}
	if sessionID != "" {
		args = append(args, "--resume", sessionID)
	}
	if skillsPluginDir != "" {
		args = append(args, "--plugin-dir", skillsPluginDir)
	}

	cmd, err := claudeCommand(args...)
	if err != nil {
		m.emit(EvtError, ErrorPayload{Message: err.Error()})
		return
	}
	if cwd != "" {
		cmd.Dir = cwd
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		m.emit(EvtError, ErrorPayload{Message: "stdout pipe: " + err.Error()})
		return
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		m.emit(EvtError, ErrorPayload{Message: "stderr pipe: " + err.Error()})
		return
	}

	if err := cmd.Start(); err != nil {
		m.emit(EvtError, ErrorPayload{Message: "não foi possível iniciar o 'claude': " + err.Error()})
		return
	}

	m.mu.Lock()
	m.cmd = cmd
	m.mu.Unlock()

	// coleta stderr em paralelo
	var stderrBuf []byte
	stderrDone := make(chan struct{})
	go func() {
		sc := bufio.NewScanner(stderr)
		sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		for sc.Scan() {
			stderrBuf = append(stderrBuf, sc.Bytes()...)
			stderrBuf = append(stderrBuf, '\n')
		}
		close(stderrDone)
	}()

	// lê stdout linha-a-linha (JSONL)
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 256*1024), 16*1024*1024)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		m.handleLine(line)
	}

	<-stderrDone
	waitErr := cmd.Wait()

	m.mu.Lock()
	m.cmd = nil
	m.mu.Unlock()

	if waitErr != nil {
		msg := "processo 'claude' terminou com erro: " + waitErr.Error()
		if len(stderrBuf) > 0 {
			msg += "\n" + string(stderrBuf)
		}
		m.emit(EvtError, ErrorPayload{Message: msg})
	}
}

// handleLine faz o parse de uma linha JSONL e emite eventos apropriados.
func (m *ClaudeManager) handleLine(line []byte) {
	var ev StreamEvent
	if err := json.Unmarshal(line, &ev); err != nil {
		// linha não-JSON: ignora silenciosamente
		return
	}

	switch ev.Type {
	case "system":
		if ev.Subtype == "init" {
			m.mu.Lock()
			if ev.SessionID != "" {
				m.sessionID = ev.SessionID
			}
			if ev.Model != "" {
				m.lastModel = ev.Model
			}
			m.mu.Unlock()
			m.emit(EvtSessionInit, SessionInitPayload{
				SessionID: ev.SessionID,
				Model:     ev.Model,
				Skills:    ev.Skills,
				Cwd:       ev.Cwd,
			})
		}

	case "assistant":
		if ev.Message == nil {
			return
		}
		for _, block := range ev.Message.Content {
			switch block.Type {
			case "text":
				if block.Text != "" {
					m.emit(EvtChunk, ChunkPayload{Text: block.Text})
				}
			case "tool_use":
				m.emit(EvtToolUse, ToolUsePayload{
					ID:    block.ID,
					Name:  block.Name,
					Input: block.Input,
				})
			}
		}
		if ev.Message.Usage != nil {
			m.emitUsage(ev.Message.Usage, ev.Message.Model, 0)
		}

	case "user":
		// resultados de ferramentas voltam como mensagens user
		if ev.Message == nil {
			return
		}
		for _, block := range ev.Message.Content {
			if block.Type == "tool_result" {
				m.emit(EvtToolResult, map[string]any{
					"toolUseId": block.ToolUseID,
					"content":   block.Content,
				})
			}
		}

	case "rate_limit_event":
		if ev.RateLimitInfo != nil {
			m.emit(EvtRateLimit, RateLimitPayload{
				Status:         ev.RateLimitInfo.Status,
				ResetsAt:       ev.RateLimitInfo.ResetsAt,
				RateLimitType:  ev.RateLimitInfo.RateLimitType,
				IsUsingOverage: ev.RateLimitInfo.IsUsingOverage,
			})
		}

	case "result":
		// Escolhe a entrada do modelo PRINCIPAL da conversa (o que mais
		// consumiu tokens/cache), e não o de maior janela — pois o CLI pode
		// incluir modelos auxiliares (ex.: haiku) no mesmo result.
		var cw int
		var model string
		var bestActivity int
		for name, mu := range ev.ModelUsage {
			activity := mu.InputTokens + mu.OutputTokens +
				mu.CacheReadInputTokens + mu.CacheCreationInputTokens
			if activity > bestActivity {
				bestActivity = activity
				cw = mu.ContextWindow
				model = name
			}
		}
		m.mu.Lock()
		if cw > 0 {
			m.contextWindow = cw
		}
		m.totalCost = ev.TotalCostUSD
		m.mu.Unlock()

		if ev.Usage != nil {
			m.emitUsage(ev.Usage, model, ev.TotalCostUSD)
		}
		m.emit(EvtResult, ResultPayload{
			IsError:    ev.IsError,
			CostUSD:    ev.TotalCostUSD,
			DurationMs: ev.DurationMs,
			NumTurns:   ev.NumTurns,
		})
	}
}

func (m *ClaudeManager) emitUsage(u *Usage, model string, cost float64) {
	m.mu.Lock()
	cw := m.contextWindow
	if cost == 0 {
		cost = m.totalCost
	}
	m.mu.Unlock()

	// contexto ocupado = tokens da última requisição + cache lido
	used := u.InputTokens + u.OutputTokens + u.CacheReadInputTokens + u.CacheCreationInputTokens
	var pct float64
	if cw > 0 {
		pct = float64(used) / float64(cw) * 100
	}

	m.emit(EvtUsage, UsagePayload{
		ContextUsed:    used,
		ContextWindow:  cw,
		ContextPercent: pct,
		CostUSD:        cost,
		Model:          model,
		InputTokens:    u.InputTokens,
		OutputTokens:   u.OutputTokens,
		CacheTokens:    u.CacheReadInputTokens + u.CacheCreationInputTokens,
	})
}

package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// recorder captura os eventos emitidos por um ClaudeManager. O Emitter ser
// injetável (claude.go, SetEmitter) é o que permite testar o parser sem
// subir o subprocesso do CLI.
type recorder struct {
	mu     sync.Mutex
	events []recorded
}

type recorded struct {
	name string
	data any
}

func (r *recorder) emit(name string, data any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, recorded{name: name, data: data})
}

// only devolve os eventos de um nome específico.
func (r *recorder) only(name string) []any {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []any
	for _, e := range r.events {
		if e.name == name {
			out = append(out, e.data)
		}
	}
	return out
}

// first devolve o primeiro evento de um nome, falhando se não houver.
func (r *recorder) first(t *testing.T, name string) any {
	t.Helper()
	got := r.only(name)
	if len(got) == 0 {
		t.Fatalf("nenhum evento %q emitido; recebidos: %v", name, r.names())
	}
	return got[0]
}

func (r *recorder) names() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for _, e := range r.events {
		out = append(out, e.name)
	}
	return out
}

// newTestManager cria um manager ligado a um recorder.
func newTestManager() (*ClaudeManager, *recorder) {
	rec := &recorder{}
	m := NewClaudeManager()
	m.SetEmitter(rec.emit)
	return m, rec
}

// ---- handleLine ----

func TestHandleLineSystemInit(t *testing.T) {
	m, rec := newTestManager()

	m.handleLine([]byte(`{"type":"system","subtype":"init",
		"session_id":"abc-123","model":"claude-opus-4-8",
		"skills":["debug","dataviz"],"cwd":"/workspace"}`))

	p, ok := rec.first(t, EvtSessionInit).(SessionInitPayload)
	if !ok {
		t.Fatalf("payload de tipo inesperado")
	}
	if p.SessionID != "abc-123" {
		t.Errorf("SessionID = %q, quer %q", p.SessionID, "abc-123")
	}
	if p.Model != "claude-opus-4-8" {
		t.Errorf("Model = %q", p.Model)
	}
	if len(p.Skills) != 2 || p.Skills[0] != "debug" {
		t.Errorf("Skills = %v", p.Skills)
	}
	if p.Cwd != "/workspace" {
		t.Errorf("Cwd = %q", p.Cwd)
	}

	// o sessionID precisa ficar guardado: é ele que alimenta o --resume
	// e mantém a continuidade da conversa entre turnos.
	if m.sessionID != "abc-123" {
		t.Errorf("sessionID não retido: %q", m.sessionID)
	}
}

// Um "system" que não seja init não deve emitir nada.
func TestHandleLineSystemNonInitIsIgnored(t *testing.T) {
	_, rec := newTestManagerAndFeed(t, `{"type":"system","subtype":"compact"}`)
	if got := rec.names(); len(got) != 0 {
		t.Errorf("esperava nenhum evento, veio %v", got)
	}
}

func TestHandleLineAssistantText(t *testing.T) {
	_, rec := newTestManagerAndFeed(t, `{"type":"assistant","message":{
		"role":"assistant","model":"claude-opus-4-8",
		"content":[{"type":"text","text":"pong"}]}}`)

	p := rec.first(t, EvtChunk).(ChunkPayload)
	if p.Text != "pong" {
		t.Errorf("Text = %q, quer %q", p.Text, "pong")
	}
}

// Bloco de texto vazio não vira chunk — evita piscar mensagem em branco na UI.
func TestHandleLineAssistantEmptyTextEmitsNothing(t *testing.T) {
	_, rec := newTestManagerAndFeed(t, `{"type":"assistant","message":{
		"content":[{"type":"text","text":""}]}}`)

	if got := rec.only(EvtChunk); len(got) != 0 {
		t.Errorf("esperava nenhum chunk, veio %v", got)
	}
}

func TestHandleLineToolUse(t *testing.T) {
	_, rec := newTestManagerAndFeed(t, `{"type":"assistant","message":{
		"content":[{"type":"tool_use","id":"toolu_01","name":"Bash",
		"input":{"command":"echo oi"}}]}}`)

	p := rec.first(t, EvtToolUse).(ToolUsePayload)
	if p.ID != "toolu_01" || p.Name != "Bash" {
		t.Errorf("ID/Name = %q/%q", p.ID, p.Name)
	}
	input, ok := p.Input.(map[string]any)
	if !ok || input["command"] != "echo oi" {
		t.Errorf("Input = %#v", p.Input)
	}
}

// Resultados de ferramenta voltam como mensagens "user".
func TestHandleLineToolResult(t *testing.T) {
	_, rec := newTestManagerAndFeed(t, `{"type":"user","message":{
		"content":[{"type":"tool_result","tool_use_id":"toolu_01",
		"content":"oi"}]}}`)

	p := rec.first(t, EvtToolResult).(map[string]any)
	if p["toolUseId"] != "toolu_01" {
		t.Errorf("toolUseId = %v", p["toolUseId"])
	}
	if p["content"] != "oi" {
		t.Errorf("content = %v", p["content"])
	}
}

func TestHandleLineRateLimit(t *testing.T) {
	_, rec := newTestManagerAndFeed(t, `{"type":"rate_limit_event","rate_limit_info":{
		"status":"allowed","resetsAt":1784757600,
		"rateLimitType":"five_hour","isUsingOverage":false}}`)

	p := rec.first(t, EvtRateLimit).(RateLimitPayload)
	if p.Status != "allowed" || p.ResetsAt != 1784757600 {
		t.Errorf("Status/ResetsAt = %q/%d", p.Status, p.ResetsAt)
	}
	if p.RateLimitType != "five_hour" {
		t.Errorf("RateLimitType = %q", p.RateLimitType)
	}
}

// A regra sutil de claude.go: entre várias entradas de modelUsage, vale a de
// maior ATIVIDADE (tokens somados), não a de maior janela de contexto. O CLI
// inclui modelos auxiliares no mesmo result, e pegar a maior janela faria a
// barra de contexto ser calculada contra o modelo errado.
func TestHandleLineResultPicksBusiestModelNotWidestWindow(t *testing.T) {
	m, rec := newTestManager()

	m.handleLine([]byte(`{"type":"result","total_cost_usd":0.05,
		"duration_ms":2222,"num_turns":1,
		"usage":{"input_tokens":2,"output_tokens":4,"cache_read_input_tokens":12580},
		"modelUsage":{
			"claude-haiku-4-5":  {"inputTokens":1,"outputTokens":1,"contextWindow":900000},
			"claude-opus-4-8":   {"inputTokens":5000,"outputTokens":900,"contextWindow":200000}
		}}`))

	p := rec.first(t, EvtUsage).(UsagePayload)
	if p.Model != "claude-opus-4-8" {
		t.Errorf("Model = %q, quer o mais ativo (claude-opus-4-8)", p.Model)
	}
	if p.ContextWindow != 200000 {
		t.Errorf("ContextWindow = %d, quer 200000 (a do modelo ativo)", p.ContextWindow)
	}

	// a porcentagem sai da janela do modelo escolhido
	wantUsed := 2 + 4 + 12580
	if p.ContextUsed != wantUsed {
		t.Errorf("ContextUsed = %d, quer %d", p.ContextUsed, wantUsed)
	}
	wantPct := float64(wantUsed) / 200000 * 100
	if p.ContextPercent != wantPct {
		t.Errorf("ContextPercent = %v, quer %v", p.ContextPercent, wantPct)
	}

	r := rec.first(t, EvtResult).(ResultPayload)
	if r.IsError || r.CostUSD != 0.05 || r.NumTurns != 1 {
		t.Errorf("ResultPayload = %+v", r)
	}
}

// Sem modelUsage a janela fica desconhecida — a porcentagem tem que ser 0, e
// não uma divisão por zero virando +Inf/NaN na barra da UI.
func TestHandleLineResultWithoutModelUsage(t *testing.T) {
	_, rec := newTestManagerAndFeed(t, `{"type":"result",
		"usage":{"input_tokens":10,"output_tokens":5}}`)

	p := rec.first(t, EvtUsage).(UsagePayload)
	if p.ContextPercent != 0 {
		t.Errorf("ContextPercent = %v, quer 0", p.ContextPercent)
	}
	if p.ContextUsed != 15 {
		t.Errorf("ContextUsed = %d, quer 15", p.ContextUsed)
	}
}

// Linhas não-JSON aparecem na saída do CLI e não podem derrubar nem poluir a UI.
func TestHandleLineIgnoresGarbage(t *testing.T) {
	m, rec := newTestManager()
	for _, line := range []string{
		"não é json",
		"",
		"{quebrado",
		`{"type":"desconhecido"}`,
	} {
		m.handleLine([]byte(line))
	}
	if got := rec.names(); len(got) != 0 {
		t.Errorf("esperava nenhum evento, veio %v", got)
	}
}

func newTestManagerAndFeed(t *testing.T, line string) (*ClaudeManager, *recorder) {
	t.Helper()
	m, rec := newTestManager()
	m.handleLine([]byte(line))
	return m, rec
}

// ---- BrowseDirectory ----

func TestBrowseDirectory(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"zebra", "alpha", ".oculta", "meio"} {
		if err := os.Mkdir(filepath.Join(root, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	// arquivos vão para Files (não Dirs); a oculta some das duas listas
	if err := os.WriteFile(filepath.Join(root, "arquivo.md"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".secreto"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	app := NewApp()
	got, err := app.BrowseDirectory(root)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"alpha", "meio", "zebra"} // ordenado, sem a oculta
	if len(got.Dirs) != len(want) {
		t.Fatalf("Dirs = %v, quer %v", got.Dirs, want)
	}
	for i := range want {
		if got.Dirs[i] != want[i] {
			t.Errorf("Dirs[%d] = %q, quer %q", i, got.Dirs[i], want[i])
		}
	}

	// só o arquivo visível entra em Files
	if len(got.Files) != 1 || got.Files[0] != "arquivo.md" {
		t.Errorf("Files = %v, quer [arquivo.md]", got.Files)
	}
	if got.Path != root {
		t.Errorf("Path = %q, quer %q", got.Path, root)
	}
	if got.Parent != filepath.Dir(root) {
		t.Errorf("Parent = %q, quer %q", got.Parent, filepath.Dir(root))
	}
}

// Na raiz do filesystem não há nível acima: Parent tem que vir vazio, senão o
// botão "subir" do FolderPicker fica ativo apontando para o próprio lugar.
func TestBrowseDirectoryAtRootHasNoParent(t *testing.T) {
	app := NewApp()
	got, err := app.BrowseDirectory(string(filepath.Separator))
	if err != nil {
		t.Fatal(err)
	}
	if got.Parent != "" {
		t.Errorf("Parent = %q, quer vazio na raiz", got.Parent)
	}
}

// Caminho vazio significa "comece na home" — é como o FolderPicker abre.
func TestBrowseDirectoryEmptyPathUsesHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("sem home neste ambiente")
	}
	app := NewApp()
	got, err := app.BrowseDirectory("")
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != home {
		t.Errorf("Path = %q, quer a home %q", got.Path, home)
	}
}

func TestBrowseDirectoryMissingPathErrors(t *testing.T) {
	app := NewApp()
	if _, err := app.BrowseDirectory(filepath.Join(t.TempDir(), "nao-existe")); err == nil {
		t.Error("esperava erro para caminho inexistente")
	}
}

// ---- UseSkillsDirectory ----

func TestUseSkillsDirectoryScaffoldsPlugin(t *testing.T) {
	root := t.TempDir()
	skill := filepath.Join(root, "resumir")
	if err := os.Mkdir(skill, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skill, "GUIA.md"), []byte("# Resumir\n\nResuma."), 0644); err != nil {
		t.Fatal(err)
	}
	// pasta sem .md não conta como skill
	if err := os.Mkdir(filepath.Join(root, "vazia"), 0755); err != nil {
		t.Fatal(err)
	}

	app := NewApp()
	skills, err := app.UseSkillsDirectory(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 || skills[0] != "resumir" {
		t.Fatalf("skills = %v, quer [resumir]", skills)
	}

	if _, err := os.Stat(filepath.Join(root, ".claude-plugin", "plugin.json")); err != nil {
		t.Errorf("plugin.json não gerado: %v", err)
	}
	// SKILL.md é o que o CLI carrega; sem ele a skill não aparece
	if _, err := os.Stat(filepath.Join(skill, "SKILL.md")); err != nil {
		t.Errorf("SKILL.md não gerado: %v", err)
	}
	if app.GetSkillsDir() != root {
		t.Errorf("GetSkillsDir = %q, quer %q", app.GetSkillsDir(), root)
	}
}

func TestUseSkillsDirectoryRejectsFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "arquivo.md")
	if err := os.WriteFile(file, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	if _, err := app.UseSkillsDirectory(file); err == nil {
		t.Error("esperava erro ao apontar para um arquivo")
	}
}

// ---- helpers de texto ----

func TestToKebabCase(t *testing.T) {
	cases := map[string]string{
		"Minha Skill": "minha-skill",
		"minha_skill": "minha-skill",
		"MinhaSkill":  "minhaskill",
		"já-em-kebab": "já-em-kebab",
		"Mix_de Tudo": "mix-de-tudo",
	}
	for in, want := range cases {
		if got := toKebabCase(in); got != want {
			t.Errorf("toKebabCase(%q) = %q, quer %q", in, got, want)
		}
	}
}

func TestExtractDescription(t *testing.T) {
	t.Run("primeira linha não vazia", func(t *testing.T) {
		got := extractDescription("\n\n  # Título  \nresto", "fb")
		if got != "# Título" {
			t.Errorf("= %q", got)
		}
	})

	t.Run("fallback quando vazio", func(t *testing.T) {
		got := extractDescription("   \n\n", "minha-skill")
		if got != "Skill: minha-skill" {
			t.Errorf("= %q", got)
		}
	})

	t.Run("trunca em 200", func(t *testing.T) {
		got := extractDescription(strings.Repeat("a", 500), "fb")
		if len(got) != 200 {
			t.Errorf("len = %d, quer 200", len(got))
		}
	})
}

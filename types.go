package main

// ---- Structs para o protocolo stream-json do Claude CLI ----

// Usage representa o bloco de uso de tokens retornado pelo CLI.
type Usage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
}

// ModelUsageEntry traz limites do modelo (janela de contexto etc).
type ModelUsageEntry struct {
	InputTokens              int     `json:"inputTokens"`
	OutputTokens             int     `json:"outputTokens"`
	CacheReadInputTokens     int     `json:"cacheReadInputTokens"`
	CacheCreationInputTokens int     `json:"cacheCreationInputTokens"`
	CostUSD                  float64 `json:"costUSD"`
	ContextWindow            int     `json:"contextWindow"`
	MaxOutputTokens          int     `json:"maxOutputTokens"`
}

// ContentBlock é um bloco dentro de uma mensagem assistant.
type ContentBlock struct {
	Type  string `json:"type"`
	Text  string `json:"text,omitempty"`
	ID    string `json:"id,omitempty"`
	Name  string `json:"name,omitempty"`
	Input any    `json:"input,omitempty"`
	// tool_result
	ToolUseID string `json:"tool_use_id,omitempty"`
	Content   any    `json:"content,omitempty"`
}

// InnerMessage é o campo message dentro de eventos assistant/user.
type InnerMessage struct {
	ID      string         `json:"id"`
	Role    string         `json:"role"`
	Model   string         `json:"model"`
	Content []ContentBlock `json:"content"`
	Usage   *Usage         `json:"usage"`
}

// RateLimitInfo dados do evento rate_limit_event.
type RateLimitInfo struct {
	Status         string `json:"status"`
	ResetsAt       int64  `json:"resetsAt"`
	RateLimitType  string `json:"rateLimitType"`
	OverageStatus  string `json:"overageStatus"`
	IsUsingOverage bool   `json:"isUsingOverage"`
}

// StreamEvent é o envelope genérico de cada linha JSONL da saída do CLI.
type StreamEvent struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype"`

	// system/init
	SessionID     string   `json:"session_id"`
	Cwd           string   `json:"cwd"`
	Model         string   `json:"model"`
	Tools         []string `json:"tools"`
	Skills        []string `json:"skills"`
	SlashCommands []string `json:"slash_commands"`

	// assistant / user
	Message *InnerMessage `json:"message"`

	// rate_limit_event
	RateLimitInfo *RateLimitInfo `json:"rate_limit_info"`

	// result
	IsError      bool                       `json:"is_error"`
	Result       string                     `json:"result"`
	TotalCostUSD float64                    `json:"total_cost_usd"`
	Usage        *Usage                     `json:"usage"`
	ModelUsage   map[string]ModelUsageEntry `json:"modelUsage"`
	DurationMs   int                        `json:"duration_ms"`
	NumTurns     int                        `json:"num_turns"`
}

// DirListing é o resultado de BrowseDirectory. Parent vazio significa que não há
// nível acima. Dirs e Files são separados: o seletor de pasta de skills usa só
// Dirs; o seletor de arquivos/pastas do chat usa ambos.
type DirListing struct {
	Path   string   `json:"path"`
	Parent string   `json:"parent"`
	Dirs   []string `json:"dirs"`
	Files  []string `json:"files"`
}

// ---- Eventos que o backend emite para o frontend ----

const (
	EvtSessionInit = "claude:session_init"
	EvtChunk       = "claude:chunk"
	EvtToolUse     = "claude:tool_use"
	EvtToolResult  = "claude:tool_result"
	EvtUsage       = "claude:usage"
	EvtRateLimit   = "claude:rate_limit"
	EvtResult      = "claude:result"
	EvtError       = "claude:error"
	EvtStatus      = "claude:status"
)

// SessionInitPayload enviado no início da sessão.
type SessionInitPayload struct {
	SessionID string   `json:"sessionId"`
	Model     string   `json:"model"`
	Skills    []string `json:"skills"`
	Cwd       string   `json:"cwd"`
}

// ChunkPayload texto incremental do assistant.
type ChunkPayload struct {
	Text string `json:"text"`
}

// ToolUsePayload uma chamada de ferramenta.
type ToolUsePayload struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Input any    `json:"input"`
}

// UsagePayload indicadores de contexto/custo calculados.
type UsagePayload struct {
	ContextUsed    int     `json:"contextUsed"`
	ContextWindow  int     `json:"contextWindow"`
	ContextPercent float64 `json:"contextPercent"`
	CostUSD        float64 `json:"costUSD"`
	Model          string  `json:"model"`
	InputTokens    int     `json:"inputTokens"`
	OutputTokens   int     `json:"outputTokens"`
	CacheTokens    int     `json:"cacheTokens"`
}

// RateLimitPayload status do limite de 5h.
type RateLimitPayload struct {
	Status         string `json:"status"`
	ResetsAt       int64  `json:"resetsAt"`
	RateLimitType  string `json:"rateLimitType"`
	IsUsingOverage bool   `json:"isUsingOverage"`
}

// ResultPayload fim de um turno.
type ResultPayload struct {
	IsError    bool    `json:"isError"`
	CostUSD    float64 `json:"costUSD"`
	DurationMs int     `json:"durationMs"`
	NumTurns   int     `json:"numTurns"`
}

// StatusPayload estado geral do backend (idle/running/etc).
type StatusPayload struct {
	State   string `json:"state"`
	Message string `json:"message"`
}

// ErrorPayload erro.
type ErrorPayload struct {
	Message string `json:"message"`
}

# Documentação técnica — Nuevo GUI

Referência de arquitetura e funcionalidades do **Nuevo GUI**, um app desktop que
executa o **Claude CLI** por baixo dos panos. Este documento é para quem vai
**ler, manter ou estender o código**; para instalar e rodar, veja o
[README principal](../README.md).

- [Visão geral](#visão-geral)
- [Modelo de execução: um subprocesso por turno](#modelo-de-execução-um-subprocesso-por-turno)
- [Arquitetura do backend (Go)](#arquitetura-do-backend-go)
- [Protocolo de eventos](#protocolo-de-eventos)
- [Arquitetura do frontend (React)](#arquitetura-do-frontend-react)
- [A ponte com o backend](#a-ponte-com-o-backend)
- [Localização do binário `claude`](#localização-do-binário-claude)
- [Skills e o plugin gerado](#skills-e-o-plugin-gerado)
- [Cálculo de contexto, custo e limite de 5h](#cálculo-de-contexto-custo-e-limite-de-5h)
- [Segurança](#segurança)
- [Build e distribuição](#build-e-distribuição)
- [Testes](#testes)
- [Mapa de arquivos](#mapa-de-arquivos)

---

## Visão geral

O Nuevo GUI **não é um cliente de API**. Ele não implementa login, não fala com
a API da Anthropic e não guarda credenciais. Ele é um **wrapper de UI** em cima
do binário `claude` já instalado e autenticado na máquina: a cada turno, executa
o CLI como subprocesso, faz o parse da saída `stream-json` e transmite os eventos
para a interface.

Stack:

| Camada | Tecnologia |
| --- | --- |
| Aplicação | [Wails v2](https://wails.io) — janela nativa com webview do sistema |
| Backend | Go 1.25 |
| Frontend | React + TypeScript + Vite + Tailwind |
| Motor | Claude CLI (`claude`), invocado como subprocesso |

O app roda dentro da **webview nativa** do host — WebView2 no Windows,
WebKitGTK no Linux, WKWebView no macOS. O frontend inteiro é embutido no binário
(`//go:embed all:frontend/dist`), então o executável é **autocontido**.

```
┌──────────────────────────────────────────────────────────┐
│                Frontend (React) — na webview               │
│      useClaude ──▶ lib/bridge.ts ──▶ bindings do Wails     │
└───────────────────────────┬────────────────────────────────┘
                            │ bindings gerados / eventos
┌───────────────────────────▼────────────────────────────────┐
│                     Backend (Go) — App                      │
│                     ClaudeManager                           │
│   spawn ─▶ claude -p … --output-format stream-json          │
│   stdout JSONL ─▶ handleLine ─▶ Emitter ─▶ eventos           │
└───────────────────────────┬────────────────────────────────┘
                            │ subprocesso
                    ┌───────▼────────┐
                    │   claude CLI   │  (sessão herdada de ~/.claude)
                    └────────────────┘
```

---

## Modelo de execução: um subprocesso por turno

Cada mensagem do usuário dispara **um novo processo `claude -p`** que roda até o
fim daquele turno e encerra. Não há um processo `claude` persistente. A
continuidade da conversa é preservada por `--resume <sessionId>`:

1. O primeiro turno roda sem `--resume`. O CLI emite `system/init` com um
   `session_id`.
2. O backend guarda esse `sessionId` (`claude.go` → `handleLine`, caso `system`).
3. Os turnos seguintes passam `--resume <sessionId>`, retomando o histórico.

Uma "nova conversa" simplesmente **zera** o `sessionID` (`ClaudeManager.Reset`),
então o próximo turno começa uma sessão limpa.

Comando montado a cada turno (`claude.go` → `runTurn`):

```bash
claude -p "<mensagem>" \
  --output-format stream-json \
  --verbose \
  --model <opus|sonnet|haiku|nome-completo> \
  --permission-mode bypassPermissions \
  [--resume <sessionId>] \
  [--plugin-dir <pasta de skills>]
```

O processo é iniciado em uma **goroutine** (`Send` retorna imediatamente); só um
turno roda por vez, protegido pelo flag `running` sob mutex.

---

## Arquitetura do backend (Go)

### Entrypoint

`main_desktop.go` sobe a janela Wails: define título, dimensões, embute os
assets e faz o *bind* de `App`, expondo seus métodos públicos ao frontend. No
`OnStartup` ele injeta o `Emitter` que despacha os eventos via
`wailsruntime.EventsEmit`.

### `App` — a fachada de bindings

`App` (`app.go`) é a superfície exposta ao frontend: cada método público vira um
binding Wails gerado em `wailsjs/`. Métodos principais:

| Método | Responsabilidade |
| --- | --- |
| `CheckClaudeCLI()` | verifica se o binário existe e retorna versão/caminho |
| `SendMessage(text)` | encaminha a mensagem do usuário para o `ClaudeManager` |
| `RunSkill(name)` | envia `/nome` como mensagem |
| `SetModel(model)` | troca o modelo dos próximos turnos |
| `NewConversation()` | reseta a sessão |
| `IsBusy()` | há turno em andamento? |
| `Get/SetWorkingDir()` | diretório de trabalho da sessão |
| `BrowseDirectory(path)` | lista subpastas (seletor de pastas) |
| `UseSkillsDirectory(dir)` | adota uma pasta como fonte de skills |
| `ListSkillsFromDirectory` / `GetSkillsDir` / `ClearSkillsDir` | gestão de skills |
| `GetSkillContent(name)` | lê os `.md` concatenados de uma skill |

### `ClaudeManager` — o ciclo de vida do subprocesso

`ClaudeManager` (`claude.go`) é o coração do backend. Guarda o estado da sessão
sob um `sync.Mutex`:

- `sessionID`, `model`, `cwd`, `skillsPluginDir` — parâmetros do próximo turno;
- `running`, `cmd` — controle do processo em execução;
- `contextWindow`, `lastModel`, `totalCost` — acumuladores para os indicadores.

Fluxo de um turno (`runTurn`):

1. emite `status: running`;
2. monta os argumentos e cria o `exec.Cmd` com o PATH ampliado;
3. abre pipes de `stdout` e `stderr`;
4. lê `stdout` **linha a linha** como JSONL — cada linha vai para `handleLine`;
5. coleta `stderr` em paralelo (só usado se o processo falhar);
6. ao terminar, emite `status: idle`; se `cmd.Wait()` deu erro, emite `error`
   com o `stderr` anexado.

Os buffers do `Scanner` são grandes de propósito (16 MB em stdout) porque uma
única linha JSONL pode conter uma mensagem inteira do assistant.

### O `Emitter` como ponto de desacoplamento

O `ClaudeManager` não chama o Wails diretamente. Ele recebe uma função `Emitter`
do entrypoint (`SetEmitter`) e chama `emit(evento, dados)`:

```go
type Emitter func(event string, data any)
```

No app, o `Emitter` é `wailsruntime.EventsEmit`. Essa indireção é também o que
torna o parser **testável sem subir a UI**: os testes injetam um `Emitter` que só
coleta os eventos (`main_test.go` → `recorder`).

### `handleLine` — o parser

`handleLine` faz `json.Unmarshal` de cada linha em `StreamEvent` (envelope
genérico, `types.go`) e despacha por `type`:

| `type` do CLI | O que o backend faz |
| --- | --- |
| `system` / `init` | captura `session_id` e `model`; emite `session_init` |
| `assistant` | para cada bloco: `text` → `chunk`, `tool_use` → `tool_use`; se houver `usage`, emite `usage` |
| `user` | blocos `tool_result` → emite `tool_result` |
| `rate_limit_event` | emite `rate_limit` (status + `resetsAt`) |
| `result` | escolhe o modelo principal, atualiza `contextWindow`/`totalCost`, emite `usage` e `result` |

Linhas que não são JSON válido são **ignoradas silenciosamente** — o CLI às
vezes intercala texto não estruturado.

---

## Protocolo de eventos

Eventos emitidos pelo backend (`types.go`, constantes `Evt*`) via runtime do
Wails; o frontend os assina com `EventsOn('claude:...')`.

| Evento | Payload | Significado |
| --- | --- | --- |
| `claude:session_init` | `{sessionId, model, skills, cwd}` | início da sessão |
| `claude:chunk` | `{text}` | texto incremental do assistant (streaming) |
| `claude:tool_use` | `{id, name, input}` | uma chamada de ferramenta |
| `claude:tool_result` | `{toolUseId, content}` | resultado de uma ferramenta |
| `claude:usage` | `{contextUsed, contextWindow, contextPercent, costUSD, model, inputTokens, outputTokens, cacheTokens}` | indicadores calculados |
| `claude:rate_limit` | `{status, resetsAt, rateLimitType, isUsingOverage}` | limite de 5h |
| `claude:result` | `{isError, costUSD, durationMs, numTurns}` | fim do turno |
| `claude:status` | `{state, message}` | `idle` / `running` |
| `claude:error` | `{message}` | erro do processo |

---

## Arquitetura do frontend (React)

O frontend é um SPA React. Todo o estado do chat vive num único hook,
`useClaude`, e os componentes são apresentação.

### `useClaude` — o hook de estado

`hooks/useClaude.ts` centraliza tudo:

- **Estado**: `messages`, `skills`, `usage`, `rateLimit`, `state`
  (`idle`/`running`), `session`, `model`, `cliStatus`, `skillsDir`.
- **Assinatura de eventos**: no `useEffect` inicial, registra um `EventsOn` para
  cada `claude:*` e monta a lista de mensagens à medida que os eventos chegam:
  - `chunk` **anexa** texto à mensagem assistant "em construção"
    (`activeAssistant`, guardado num `ref`);
  - `tool_use` adiciona um `ToolCall` à mensagem atual;
  - `tool_result` casa pelo `toolUseId` e preenche o resultado;
  - `status: idle` finaliza a mensagem em streaming (`streaming: false`);
  - `error` injeta o erro como bloco de citação na própria mensagem.
- **Recuperação de estado**: ao montar, chama `GetStatus()` — se o backend está
  `busy` (um turno seguia rodando), o hook já assume `running`, para o próximo
  envio não ser recusado sem explicação.
- **Ações**: `send`, `runSkill`, `changeModel`, `newConversation`,
  `selectSkillsDir`, `clearSkillsDir`.

### Componentes

| Componente | Papel |
| --- | --- |
| `App.tsx` | layout raiz; conecta `useClaude` aos componentes |
| `TopBar.tsx` | contexto, seletor de modelo, custo, badge de 5h, tema |
| `ContextBar.tsx` | barra de % da janela de contexto (verde/amarelo/vermelho) |
| `RateLimitBadge.tsx` | status e countdown do limite de 5h |
| `SkillSidebar.tsx` | botões de skills + busca (Ctrl+F) + "nova conversa" |
| `FolderPicker.tsx` | seletor de pasta de skills (via `BrowseDirectory`) |
| `FilePicker.tsx` | seletor de arquivos/pastas do chat, multi-seleção (via `BrowseDirectory`) |
| `ChatView.tsx` | lista de mensagens com auto-scroll |
| `Message.tsx` | bolha de mensagem (markdown ou tools) |
| `ToolBlock.tsx` | bloco expansível de tool use/result |
| `MessageInput.tsx` | textarea + anexos (chips) + enviar |
| `ui/` | primitivos (button, badge, select, scroll-area, tooltip) |
| `hooks/useTheme.ts` | tema claro/escuro com persistência |
| `lib/format.ts` | formatação de números, custo e tempo |

---

## A ponte com o backend

`lib/bridge.ts` é a única parte do frontend que importa de `wailsjs/`. Ele
encapsula os bindings gerados (`SendMessage`, `RunSkill`, `BrowseDirectory`, …) e
os wrappers de evento (`EventsOn`/`EventsOff`), para que o resto do frontend
dependa apenas de `@/lib/bridge`. É uma camada fina — cada função só repassa a
chamada para o binding correspondente do Wails.

---

## Localização do binário `claude`

Apps abertos pelo Finder/Dock (macOS), por um `.desktop` (Linux) ou pelo
Explorer (Windows) **não herdam o PATH do shell**. Por isso o `claude` — e o
`node` que ele usa — precisam ser procurados nos diretórios usuais de
instalação. Essa lógica está em três arquivos:

- `claudebin.go` — lógica comum: `resolveClaude` monta um **PATH ampliado**
  (PATH do processo + diretórios usuais ausentes) e procura o binário primeiro no
  PATH herdado (`exec.LookPath`), depois nos diretórios extras. O resultado é
  memoizado com `sync.Once`. `claudeCommand` monta o `exec.Cmd` já com o PATH
  ampliado no ambiente, para o próprio CLI achar o `node`.
- `claudebin_unix.go` — diretórios (Homebrew, `~/.claude/local`, `~/.local/bin`,
  nvm, bun, volta, asdf), nomes de arquivo e execução no Linux/macOS.
- `claudebin_windows.go` — caminhos do Windows, resolução de `.cmd`/`.bat` via
  `cmd.exe` e supressão da janela de console (`CREATE_NO_WINDOW`).

> A supressão do console no Windows (`CREATE_NO_WINDOW`) evita que um terminal
> preto pisque a cada turno. Se isso acontecer, é bug em `claudebin_windows.go`.

---

## Skills e o plugin gerado

Skills aparecem como botões na barra lateral. Elas vêm de duas fontes:

1. **Da sessão do Claude** — o evento `session_init` traz a lista `skills` que o
   CLI conhece. É o padrão quando nenhuma pasta foi selecionada.
2. **De uma pasta escolhida** — pelo seletor de pastas. Ao adotar uma pasta
   (`UseSkillsDirectory`), o backend **gera uma estrutura de plugin do Claude**
   nela e passa `--plugin-dir` nos turnos seguintes.

### Geração do plugin (`app.go` → `SetupSkillsPlugin`)

Ao adotar `dir`, o backend:

1. cria `dir/.claude-plugin/`;
2. para cada subpasta que contenha ao menos um `.md`:
   - garante um `SKILL.md` (`ensureSkillMD`) — se não existir, concatena os
     `.md` da pasta, extrai a primeira linha não-vazia como `description` e
     escreve o frontmatter (`name` em kebab-case, `description`);
   - registra a skill em `plugin.json`;
3. escreve `dir/.claude-plugin/plugin.json` com nome, descrição e a lista de
   skills.

Helpers puros envolvidos — `toKebabCase`, `extractDescription`, `hasMDFiles` —
são cobertos por testes.

> O `FolderPicker` navega o filesystem via `BrowseDirectory` e monta a árvore de
> pastas dentro da própria UI. A pasta escolhida fica **disponível** para seleção
> — não é carregada automaticamente.

---

## Cálculo de contexto, custo e limite de 5h

### % da janela de contexto

Derivado com precisão do `contextWindow` que o CLI reporta em `modelUsage`
(evento `result`). O detalhe importante (`handleLine`, caso `result`): um
`result` pode listar **vários modelos** (ex.: um `haiku` auxiliar além do
modelo principal). O backend escolhe a entrada com **maior atividade** — soma de
input + output + cache — e não a de maior janela, para o `contextWindow` refletir
o modelo que de fato conduz a conversa.

O contexto ocupado (`emitUsage`) é `input + output + cache_read + cache_creation`
da última requisição, e a porcentagem é `usado / contextWindow * 100`. Faixas na
UI: verde < 60% · amarelo < 85% · vermelho ≥ 85%.

### Custo

`total_cost_usd` do evento `result`, acumulado em `totalCost` e exibido em `$`.

### Limite de 5h

O CLI **não** expõe a porcentagem exata do limite. Do `rate_limit_event` vêm
`status` e `resetsAt`, então a UI mostra **status + countdown** até o reset, em
vez de uma barra de progresso que não teria como ser exata.

---

## Segurança

O app roda o CLI com **`--permission-mode bypassPermissions`**, para a GUI não
travar em prompts de permissão do CLI. Como o app é desktop e local, ele age com
os privilégios do próprio usuário — o mesmo que o Claude Code já teria no
terminal. Se quiser um comportamento de permissões diferente, ajuste os
argumentos em `claude.go` → `runTurn`.

---

## Build e distribuição

- **`assets.go`** embute `frontend/dist` com `//go:embed all:frontend/dist`. O
  `.exe`/binário é, por isso, **autocontido** — não precisa de Node nem de
  arquivos soltos ao lado.
- **`run.sh`** (Linux/macOS) e **`run.ps1`** (Windows) são helpers de
  `dev`/`build`/`run`. No Linux aplicam a tag `webkit2_41`; no macOS, nenhuma; no
  Windows, nenhuma.
- O build é feito com o **Wails CLI** (`wails build`), na respectiva plataforma —
  o CLI do Wails não faz cross-compilation.

Passo a passo de instalação por SO está no [README principal](../README.md).

---

## Testes

```bash
go test ./...
```

`main_test.go` cobre as partes **puras**, sem subir processo do CLI nem UI:

- **Parser JSONL** (`handleLine`): todos os tipos de evento, incluindo a regra de
  escolher a entrada de `modelUsage` com maior atividade em vez da de maior
  janela. Os testes injetam um `Emitter` de coleta.
- **Helpers de skills**: `BrowseDirectory`, `UseSkillsDirectory`, `toKebabCase`,
  `extractDescription`.

---

## Mapa de arquivos

```
Claude_GUI/
├── main_desktop.go         # entrypoint Wails — janela e bind do App
├── assets.go               # embed do frontend/dist no binário
├── app.go                  # bindings expostos ao frontend
├── claude.go               # ClaudeManager: subprocesso `claude` + parse JSONL
├── types.go                # structs do protocolo stream-json + payloads de eventos
├── claudebin.go            # localiza o 'claude' e amplia o PATH do subprocesso
├── claudebin_unix.go       #   └─ caminhos e execução no Linux/macOS
├── claudebin_windows.go    #   └─ caminhos, .cmd/.bat e supressão do console no Windows
├── main_test.go            # testes do parser JSONL e dos helpers de skills
├── run.sh / run.ps1        # helpers dev/build/run (Linux+macOS / Windows)
└── frontend/src/
    ├── App.tsx             # layout raiz
    ├── main.tsx            # bootstrap React
    ├── hooks/
    │   ├── useClaude.ts     # assina eventos → estado do chat
    │   └── useTheme.ts      # tema claro/escuro
    ├── components/
    │   ├── TopBar.tsx        # contexto, modelo, custo, 5h, tema
    │   ├── ContextBar.tsx    # barra de % da janela de contexto
    │   ├── RateLimitBadge.tsx# status/countdown do limite de 5h
    │   ├── SkillSidebar.tsx  # botões de skills + nova conversa
    │   ├── FolderPicker.tsx  # seletor de pastas
    │   ├── ChatView.tsx      # lista de mensagens com auto-scroll
    │   ├── Message.tsx       # bolha de mensagem (markdown / tools)
    │   ├── ToolBlock.tsx     # bloco expansível de tool use/result
    │   ├── MessageInput.tsx  # textarea + enviar
    │   └── ui/               # componentes base
    └── lib/
        ├── bridge.ts         # encapsula os bindings do Wails
        ├── types.ts          # tipos do estado do chat
        ├── format.ts         # formatação de números/custo/tempo
        └── utils.ts          # helper de classes CSS
```

---

*Para instalação, execução e solução de problemas por sistema operacional,
consulte o [README principal](../README.md).*

# Nuevo GUI — Interface desktop para o Claude CLI

Aplicação desktop (**Wails + Go + React + TypeScript + Tailwind**) que roda o
**Claude CLI** por baixo, oferecendo uma interface moderna para conversar,
executar skills e acompanhar o consumo de tokens em tempo real.

A autenticação é **herdada** da sessão do Claude Code já logada na máquina — o
app apenas executa o binário `claude` que você já usa.

## Recursos

- **Chat com streaming** em tempo real, com renderização de markdown e blocos de
  ferramentas (tool use) expansíveis.
- **Barra de % da janela de contexto** no topo (verde < 60% · amarelo < 85% ·
  vermelho ≥ 85%), calculada com precisão a partir do `contextWindow` do modelo.
- **Custo acumulado** em dólar (`$`) da sessão.
- **Status do limite de 5h** com badge (OK / atingido) e **countdown** até o
  reset.
- **Skills como botões** na barra lateral, populados dinamicamente a partir da
  sessão do Claude — um clique executa `/skill`.
- **Seletor de modelo** (Opus / Sonnet / Haiku) trocável em tempo de execução.
- **Tema claro/escuro** com persistência.
- **Nova conversa** a qualquer momento (reinicia a sessão).

## Requisitos

- **Claude CLI** instalado e autenticado (verifique com `claude --version`).
- **Go** e **Node/npm**.
- **Fedora / RHEL:** `gcc gtk3-devel webkit2gtk4.1-devel`
  (outras distros: os equivalentes de GTK3 e WebKit2GTK).
- **macOS:** Xcode Command Line Tools (`xcode-select --install`). Não precisa de
  GTK/WebKit — o Wails usa o WKWebView nativo.
- **Wails CLI:**
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  export PATH="$PATH:$(go env GOPATH)/bin"
  ```

## Como rodar

O helper `run.sh` detecta o sistema e aplica as opções certas — no Linux a build
tag `webkit2_41` (padrão do Fedora atual), no macOS nenhuma tag:

```bash
./run.sh dev     # desenvolvimento com hot reload
./run.sh build   # compila em build/bin/
./run.sh         # executa o app já compilado
```

Ou manualmente:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"

wails dev   -tags webkit2_41   # Linux  — desenvolvimento
wails build -tags webkit2_41   # Linux  — produção

wails dev                      # macOS  — desenvolvimento
wails build                    # macOS  — produção (build/bin/nuevo_gui.app)
```

> Em sistemas com `webkit2gtk-4.0` (mais antigos), remova a tag `webkit2_41`.

### macOS

- Binário universal (Intel + Apple Silicon): `wails build -platform darwin/universal`.
- O app não é assinado/notarizado, então o Gatekeeper bloqueia na primeira
  abertura. Use clique-direito → **Abrir**, ou `xattr -cr build/bin/nuevo_gui.app`.
- Apps abertos pelo Finder/Dock não herdam o PATH do shell. Para que o `claude`
  (e o `node` que ele usa) sejam encontrados mesmo assim, `claudebin.go` procura
  o binário nos caminhos usuais — Homebrew, `~/.claude/local`, `~/.local/bin`,
  nvm, bun, volta, asdf — e repassa um PATH ampliado ao subprocesso.

## Arquitetura

```
nuevo_gui/
├── main.go                 # ponto de entrada Wails (janela, bind do App)
├── app.go                  # bindings expostos ao frontend
├── claude.go               # gerencia o subprocesso `claude` e faz parse do JSONL
├── types.go                # structs do protocolo stream-json + payloads de eventos
├── claudebin.go            # localiza o binário 'claude' e amplia o PATH do subprocesso
├── run.sh                  # helper dev/build/run (detecta Linux/macOS)
└── frontend/
    └── src/
        ├── App.tsx              # layout raiz
        ├── hooks/
        │   ├── useClaude.ts     # assina eventos Wails → estado do chat
        │   └── useTheme.ts      # tema claro/escuro
        ├── components/
        │   ├── TopBar.tsx       # barra superior (contexto, modelo, custo, 5h, tema)
        │   ├── ContextBar.tsx   # barra de % da janela de contexto
        │   ├── RateLimitBadge.tsx # status/countdown do limite de 5h
        │   ├── SkillSidebar.tsx # botões de skills + nova conversa
        │   ├── ChatView.tsx     # lista de mensagens com auto-scroll
        │   ├── Message.tsx      # bolha de mensagem (markdown / tools)
        │   ├── ToolBlock.tsx    # bloco expansível de tool use/result
        │   ├── MessageInput.tsx # textarea + enviar
        │   └── ui/              # componentes base (button, badge, select, ...)
        └── lib/                 # utils, tipos e formatação
```

### Fluxo de dados

O backend executa, por turno:

```bash
claude -p "<msg>" \
  --output-format stream-json \
  --verbose \
  --model <modelo> \
  --permission-mode bypassPermissions \
  [--resume <sessionId>]
```

Lê a saída JSONL linha-a-linha (`claude.go` → `handleLine`), converte cada
evento e emite para o frontend via Wails Events:

| Evento (Go → JS)        | Descrição                                    |
| ----------------------- | -------------------------------------------- |
| `claude:session_init`   | id da sessão, modelo e lista de skills       |
| `claude:chunk`          | texto incremental do assistant (streaming)   |
| `claude:tool_use`       | uma chamada de ferramenta                    |
| `claude:tool_result`    | resultado de uma ferramenta                  |
| `claude:usage`          | tokens/contexto e custo calculados           |
| `claude:rate_limit`     | status e reset do limite de 5h               |
| `claude:result`         | fim do turno (custo, duração, nº de turnos)  |
| `claude:status`         | estado do backend (`idle` / `running`)       |
| `claude:error`          | erro do processo                             |

A continuidade da conversa é mantida com `--resume <sessionId>` (o `sessionId`
é capturado no evento `system/init`).

## Notas técnicas

- **% de contexto:** precisa — derivada do `contextWindow` do `modelUsage`
  retornado pelo CLI. O backend escolhe a entrada do modelo principal da
  conversa (o que mais consumiu tokens), ignorando modelos auxiliares.
- **Limite de 5h:** o CLI **não** expõe a porcentagem exata; por isso é exibido
  **status + countdown** até `resetsAt` (do evento `rate_limit_event`).
- **Permissões:** `--permission-mode bypassPermissions` evita que a GUI trave em
  prompts de permissão do CLI. Ajuste em `claude.go` se quiser outro
  comportamento.

## Build para outras plataformas

O Wails suporta Windows e macOS. Nessas plataformas a tag `webkit2_41` não é
necessária (é específica do Linux/GTK):

```bash
wails build                     # na respectiva plataforma
wails build -platform windows/amd64
wails build -platform darwin/universal
```

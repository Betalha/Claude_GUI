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

Em qualquer sistema são necessários: **Go 1.25+**, **Node.js 20+ / npm**,
**Claude CLI** e o **Wails CLI** — no Linux também as bibliotecas GTK/WebKit
(macOS/Windows usam a webview nativa do sistema).

### Claude CLI

O app não implementa autenticação: ele executa o binário `claude` já logado na
máquina. Instale com o instalador nativo (recomendado — atualiza sozinho):

```bash
# macOS, Linux, WSL
curl -fsSL https://claude.ai/install.sh | bash
```

```powershell
# Windows PowerShell
irm https://claude.ai/install.ps1 | iex
```

Alternativas: `brew install --cask claude-code` (macOS), `winget install
Anthropic.ClaudeCode` (Windows), `npm install -g @anthropic-ai/claude-code`.
Depois rode `claude` uma vez para fazer login e confirme com `claude --version`.
Docs: <https://code.claude.com/docs/en/setup>.

### Wails CLI

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
export PATH="$PATH:$(go env GOPATH)/bin"   # coloque no ~/.bashrc / ~/.zshrc
wails doctor                                # confirma que não falta nada
```

No Windows o equivalente é `$env:Path += ";$(go env GOPATH)\bin"`.

---

### Instalação completa por sistema operacional

Cada bloco abaixo instala **tudo** o que é necessário (Go, Node.js, bibliotecas
gráficas e o Wails CLI) de uma só vez.

<details open>
<summary><strong>Fedora 40+ / RHEL 9+</strong></summary>

```bash
# 1. Go, Node.js, GCC, pkg-config e GTK/WebKit
sudo dnf install golang nodejs npm gcc pkgconf-pkg-config \
                 gtk3-devel webkit2gtk4.1-devel

# 2. Claude CLI
curl -fsSL https://claude.ai/install.sh | bash

# 3. Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.bashrc
export PATH="$PATH:$(go env GOPATH)/bin"
wails doctor
```
</details>

<details>
<summary><strong>Debian 12+ / Ubuntu 22.04+</strong></summary>

```bash
# 1. Go, Node.js, build-essential, pkg-config e GTK/WebKit
sudo apt update
sudo apt install golang-go nodejs npm build-essential pkg-config \
                 libgtk-3-dev libwebkit2gtk-4.1-dev

# 2. Claude CLI
curl -fsSL https://claude.ai/install.sh | bash

# 3. Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.bashrc
export PATH="$PATH:$(go env GOPATH)/bin"
wails doctor
```

> Em versões mais antigas (Ubuntu < 22.04 / Debian < 12) instale
> `libwebkit2gtk-4.0-dev` em vez de `-4.1-dev` e **remova a tag `webkit2_41`**
> dos comandos de build (edite `TAGS` no `run.sh`).
</details>

<details>
<summary><strong>Arch Linux / Manjaro</strong></summary>

```bash
# 1. Go, Node.js, base-devel e GTK/WebKit
sudo pacman -S go nodejs npm base-devel gtk3 webkit2gtk-4.1

# 2. Claude CLI
curl -fsSL https://claude.ai/install.sh | bash

# 3. Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.bashrc
export PATH="$PATH:$(go env GOPATH)/bin"
wails doctor
```
</details>

<details>
<summary><strong>openSUSE Tumbleweed / Leap 15.6+</strong></summary>

```bash
# 1. Go, Node.js, GCC, pkg-config e GTK/WebKit
sudo zypper install go nodejs npm gcc pkg-config \
                    gtk3-devel webkit2gtk3-devel

# 2. Claude CLI
curl -fsSL https://claude.ai/install.sh | bash

# 3. Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.bashrc
export PATH="$PATH:$(go env GOPATH)/bin"
wails doctor
```
</details>

<details>
<summary><strong>Alpine Linux 3.20+</strong></summary>

```bash
# 1. Go, Node.js, build-base, pkgconf e GTK/WebKit
sudo apk add go nodejs npm build-base pkgconf \
             gtk+3.0-dev webkit2gtk-4.1-dev

# 2. Claude CLI
curl -fsSL https://claude.ai/install.sh | bash

# 3. Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.bashrc
export PATH="$PATH:$(go env GOPATH)/bin"
wails doctor
```

> No Alpine pode ser necessário instalar `gcompat` ou `libstdc++` se houver
> erro de linking no Wails.
</details>

<details>
<summary><strong>macOS (Intel / Apple Silicon)</strong></summary>

```bash
# 1. Command Line Tools (compilador + SDK)
xcode-select --install

# 2. Homebrew + Go + Node.js
brew install go node

# 3. Claude CLI
curl -fsSL https://claude.ai/install.sh | bash

# 4. Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.zshrc
export PATH="$PATH:$(go env GOPATH)/bin"
wails doctor
```

Nada de GTK/WebKit: o Wails usa o WKWebView do sistema. Requer macOS 10.13+.
</details>

<details>
<summary><strong>Windows 10 / 11</strong> (não testado neste projeto)</summary>

No Windows o `run.sh` não funciona (é bash). Use os comandos abaixo no
**PowerShell**:

```powershell
# 1. Go, Node.js e WebView2 via winget
winget install GoLang.Go OpenJS.NodeJS Microsoft.EdgeWebView2Runtime

# 2. Claude CLI
irm https://claude.ai/install.ps1 | iex

# 3. Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest
$env:Path += ";$(go env GOPATH)\bin"
wails doctor
```

> O WebView2 Runtime já vem instalado no Windows 11. No Windows 10 talvez
> precise reiniciar após a instalação.
>
> Para persistir o PATH do Go: **Configurações → Sistema → Sobre →
> Configurações avançadas do sistema → Variáveis de Ambiente** e adicione
> `%USERPROFILE%\go\bin` ao PATH do usuário.
</details>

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

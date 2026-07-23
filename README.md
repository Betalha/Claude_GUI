# Nuevo GUI — Interface gráfica para o Claude CLI

Aplicativo **desktop** (**Go + Wails + React + TypeScript + Tailwind**) que roda o
**Claude CLI** por baixo, numa janela nativa: conversar, executar skills e
acompanhar o consumo de tokens em tempo real.

A autenticação é **herdada** da sessão do Claude já logada na máquina — o app
apenas executa o binário `claude` que você já usa. Ele não faz login, não fala
com a API e não guarda credenciais.

> Arquitetura e detalhes técnicos: [`docs/README.md`](docs/README.md).

## Recursos

- **Chat com streaming** em tempo real, com markdown e blocos de ferramentas
  (tool use) expansíveis.
- **Barra de % da janela de contexto** (verde < 60% · amarelo < 85% · vermelho ≥ 85%).
- **Custo acumulado** da sessão em dólar.
- **Status do limite de 5h** com badge e countdown até o reset.
- **Skills como botões** na barra lateral — da sessão do Claude ou de uma pasta
  que você escolhe — com **busca** (Ctrl+F) para filtrar a lista.
- **Anexar arquivos e pastas** à mensagem: um seletor aponta caminhos
  específicos para o Claude usar na conversa.
- **Seletor de modelo** (Opus / Sonnet / Haiku) trocável em execução.
- **Tema claro/escuro** e **nova conversa** a qualquer momento.

---

## Pré-requisito: Claude CLI

Obrigatório em qualquer sistema — o app executa o `claude`, não faz login.

```bash
# Linux / macOS
curl -fsSL https://claude.ai/install.sh | bash
```

```powershell
# Windows
irm https://claude.ai/install.ps1 | iex

# ou via npm
npm install -g @anthropic-ai/claude-code
```

Depois rode `claude` uma vez para autenticar e confirme com `claude --version`.

---

## Rodar

### Windows 11

Instale **Go**, **Node.js** e o **Claude CLI** (acima). Depois:

```powershell
# Wails CLI (adicione ao PATH da sessão)
go install github.com/wailsapp/wails/v2/cmd/wails@latest
$env:Path += ";$(go env GOPATH)\bin"

.\run.ps1 build   # gera build\bin\nuevo_gui.exe
.\run.ps1         # executa o app compilado (ou duplo clique no .exe)
```

Ou manualmente, sem o helper (no Windows não se usa nenhuma build tag):

```powershell
wails dev                     # desenvolvimento com hot reload
wails build                   # compila em build\bin\nuevo_gui.exe
.\build\bin\nuevo_gui.exe     # executa o app compilado
```

> Na primeira execução o SmartScreen bloqueia (o `.exe` não é assinado):
> **"Mais informações" → "Executar assim mesmo"**. Se a janela abrir em branco,
> falta o WebView2 — instale com `.\run.ps1 webview2`.

### Linux

```bash
# 1. Dependências (exemplo Fedora — veja a nota para Debian/Ubuntu)
sudo dnf install golang nodejs npm gcc pkgconf-pkg-config gtk3-devel webkit2gtk4.1-devel

# 2. Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest
export PATH="$PATH:$(go env GOPATH)/bin"

# 3. Rodar
./run.sh dev     # desenvolvimento com hot reload
./run.sh build   # compila em build/bin/
./run.sh         # executa o app compilado
```

> **Debian/Ubuntu:** `sudo apt install golang-go nodejs npm build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev`.
> Em sistemas com `webkit2gtk-4.0` (mais antigos), remova a tag `webkit2_41` do `run.sh`.

### macOS

```bash
xcode-select --install          # compilador + SDK
brew install go node            # Go e Node.js
go install github.com/wailsapp/wails/v2/cmd/wails@latest
export PATH="$PATH:$(go env GOPATH)/bin"

./run.sh build                  # build/bin/nuevo_gui.app
./run.sh dev                    # desenvolvimento
```

> Usa o WKWebView do sistema (sem GTK). Na primeira abertura o Gatekeeper
> bloqueia: clique-direito → **Abrir**, ou `xattr -cr build/bin/nuevo_gui.app`.

---

## Como funciona

A cada turno, o backend executa um subprocesso:

```bash
claude -p "<msg>" --output-format stream-json --verbose \
  --model <modelo> --permission-mode bypassPermissions \
  [--resume <sessionId>] [--plugin-dir <pasta de skills>]
```

Lê a saída JSONL linha-a-linha (`claude.go`) e emite eventos `claude:*` para o
frontend via runtime do Wails. A continuidade da conversa é mantida com
`--resume <sessionId>`.

Estrutura:

```
main_desktop.go   entrypoint Wails (janela + bind do App)
app.go            métodos expostos ao frontend
claude.go         subprocesso `claude` + parse do JSONL
types.go          protocolo stream-json + payloads de eventos
claudebin*.go     localiza o binário 'claude' por SO
frontend/src/     UI React (bridge.ts encapsula os bindings do Wails)
```

Detalhamento completo em [`docs/README.md`](docs/README.md).

## Testes

```bash
go test ./...
```

Cobrem as partes puras: o parse do JSONL e os helpers de skills. Não sobem
processo do CLI nem rede.

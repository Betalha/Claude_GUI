# Nuevo GUI — Interface gráfica para o Claude CLI

Interface moderna (**Go + React + TypeScript + Tailwind**) que roda o **Claude
CLI** por baixo, para conversar, executar skills e acompanhar o consumo de tokens
em tempo real.

A autenticação é **herdada** da sessão do Claude Code já logada na máquina — o
app apenas executa o binário `claude` que você já usa.

Roda de dois jeitos, a partir do mesmo código:

| Modo | Como aparece | Quando usar |
| --- | --- | --- |
| **Desktop** | Janela nativa (Wails) | Linux e macOS, com o toolchain instalado |
| **Servidor** | UI no navegador, backend headless | **Docker** — não exige Go/Node/Wails/WebView2 no host |

O modo é escolhido em tempo de compilação (build tag `server`); o frontend é o
mesmo e detecta o transporte em runtime.

## Recursos

- **Chat com streaming** em tempo real, com renderização de markdown e blocos de
  ferramentas (tool use) expansíveis.
- **Barra de % da janela de contexto** no topo (verde < 60% · amarelo < 85% ·
  vermelho ≥ 85%), calculada com precisão a partir do `contextWindow` do modelo.
- **Custo acumulado** em dólar (`$`) da sessão.
- **Status do limite de 5h** com badge (OK / atingido) e **countdown** até o
  reset.
- **Skills como botões** na barra lateral, vindas da sessão do Claude ou de uma
  pasta que você escolhe — um clique executa `/skill`.
- **Seletor de pasta de skills** que navega pelo filesystem do backend e monta a
  estrutura de plugin sozinho.
- **Seletor de modelo** (Opus / Sonnet / Haiku) trocável em tempo de execução.
- **Tema claro/escuro** com persistência.
- **Nova conversa** a qualquer momento (reinicia a sessão).

## Por onde começar

| Seu caso | Vá para |
| --- | --- |
| Windows, só quero usar | [Baixar o `.exe` e rodar](#só-rodar-sem-instalar-toolchain) |
| Windows, quero isolar o Claude | [Docker](#docker) |
| Linux / macOS, quer a janela nativa | [Modo desktop](#modo-desktop) |
| Quer isolar o Claude do resto do disco | [Docker](#docker) |
| Só quer o `.exe` do Windows | [Gerar binários via Docker](#gerar-binários-via-docker) |

Em qualquer caminho é preciso ter o **Claude CLI instalado e logado** — veja
[Claude CLI](#claude-cli).

---

## Docker

Uma webview nativa não atravessa a fronteira de um container, então no Docker o
app roda em **modo servidor**: o mesmo backend Go serve o frontend por HTTP e
transmite os eventos por SSE. A UI abre no navegador do host.

```bash
docker compose up --build
```

Depois abra <http://localhost:8080>. No **Linux e no macOS** não é preciso
configurar nada. No **Windows**, copie `.env.example` para `.env` e defina
`CLAUDE_HOME` — veja abaixo.

### Autenticação

O app não implementa login: o container reaproveita a sessão do Claude Code **já
autenticada na sua máquina**, via bind-mount da pasta `.claude`.

O padrão `${HOME}/.claude` resolve sozinho no Linux/macOS. No Windows não existe
`$HOME`, então defina o caminho **literal** no `.env`:

```bash
CLAUDE_HOME=C:/Users/SEU_USUARIO/.claude
```

> Não use `~` nem `${USERPROFILE}` no `.env`: valores dentro desse arquivo não
> passam por expansão de variável, e o mount viraria o caminho literal
> `${USERPROFILE}/.claude`.

Se o primeiro turno responder **"Not logged in · Please run /login"**, o mount
não chegou nas credenciais. Faça o login uma vez dentro do container:

```bash
docker compose exec nuevo-gui claude
```

### Volumes

| Variável | Monta em | Padrão | Para quê |
| --- | --- | --- | --- |
| `CLAUDE_HOME` | `/home/claude/.claude` | `~/.claude` | credenciais e configurações |
| `WORKSPACE` | `/workspace` | `./workspace` | onde o Claude lê/escreve arquivos |
| `SKILLS_DIR` | `/skills` | `./workspace/skills` | pasta de skills disponível para seleção |

O Claude só enxerga o que está montado — o resto do seu disco fica fora de
alcance, o que é uma vantagem em relação ao app nativo. A pasta de skills não é
carregada automaticamente: ela fica **disponível** para você escolher no botão
"Selecionar pasta..." da barra lateral.

### Notas

- **A porta é publicada só em `127.0.0.1`.** O app roda o CLI com
  `--permission-mode bypassPermissions`, então quem alcança a porta manda
  comandos com acesso total ao filesystem do container. Para expor na rede,
  defina `NUEVO_TOKEN` no `.env` e acesse com `?token=<valor>`.
- **SELinux (Fedora/RHEL):** o compose já usa `security_opt: label=disable`. Sem
  isso o mount de `~/.claude` é bloqueado e o Claude reporta "Not logged in" — um
  erro que parece de credencial, mas é de rótulo. A alternativa (sufixo `:z`)
  reetiquetaria a sua `~/.claude` e afetaria o Claude Code que roda fora do
  container. No Docker Desktop a opção é ignorada.
- **Linux:** faça o UID casar com o seu para o mount continuar gravável —
  `echo "UID=$(id -u)" >> .env && echo "GID=$(id -g)" >> .env`.
- Hooks configurados no `settings.json` do host que apontem para binários
  inexistentes no container (ex.: `rtk`) falham silenciosamente, sem interromper
  a execução.
- **Recarregar a aba não interrompe o turno** — o backend continua rodando e a UI
  recupera o estado de "ocupado" ao carregar (`/api/status`). O que já tinha sido
  transmitido em streaming, porém, não volta: a conversa segue viva, mas a tela
  recomeça vazia.

> **Estado de verificação:** as imagens foram exercitadas com `podman build` e
> `podman run` passando os mesmos mounts e flags à mão — turno completo, SSE,
> seleção de pasta de skills e geração do `.exe`. O `docker-compose.yml` em si
> **não** chegou a ser executado (não há Docker na máquina onde isso foi
> desenvolvido). Se algo falhar, é o candidato mais provável.

### Gerar binários via Docker

Compila sem toolchain no host — útil para produzir o `.exe` do Windows a partir
do Linux/macOS:

```bash
docker compose --profile build run --rm build
```

Saída em `build/bin/`: `nuevo_gui.exe` (desktop Windows, com ícone e manifest) e
`nuevo-gui-server` (modo servidor Linux). O CLI do Wails não faz
cross-compilation, mas o backend Windows do Wails v2 é Go puro, então um
`go build` com `GOOS=windows` basta.

---

## Modo desktop

### Requisitos

**Go 1.25+**, **Node.js 20+ / npm**, **Claude CLI** e o **Wails CLI** — no Linux
também as bibliotecas GTK/WebKit (macOS e Windows usam a webview nativa do
sistema). Nada disso é necessário se você usar o [Docker](#docker).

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

### Rodar no Linux / macOS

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

#### Notas do macOS

- Binário universal (Intel + Apple Silicon): `wails build -platform darwin/universal`.
- O app não é assinado/notarizado, então o Gatekeeper bloqueia na primeira
  abertura. Use clique-direito → **Abrir**, ou `xattr -cr build/bin/nuevo_gui.app`.
- Apps abertos pelo Finder/Dock não herdam o PATH do shell. Para que o `claude`
  (e o `node` que ele usa) sejam encontrados mesmo assim, `claudebin_unix.go`
  procura o binário nos caminhos usuais — Homebrew, `~/.claude/local`,
  `~/.local/bin`, nvm, bun, volta, asdf — e repassa um PATH ampliado ao
  subprocesso.

### Windows 10 / 11

**O `run.sh` não funciona no Windows** — é bash. Se você o abrir pelo Git Bash, a
janela fecha na hora, porque o script morre no primeiro comando ausente antes de
conseguir imprimir qualquer coisa. Use o `.exe` pronto, o `run.ps1` (PowerShell)
ou o [Docker](#docker).

#### Só rodar (sem instalar toolchain)

O `.exe` é **autocontido** — o frontend inteiro está embutido nele
(`//go:embed all:frontend/dist`, em `assets.go`). Não precisa de Go, Node nem
Wails, e nem de clonar o repositório.

**1. Claude CLI** — obrigatório: o app não faz login, ele executa o `claude`.

```powershell
irm https://claude.ai/install.ps1 | iex
claude              # faça o login uma vez
claude --version    # confirme que responde
```

> Prefira o instalador nativo ao `npm install -g`: ele é autocontido e dispensa
> ter Node.js na máquina.

**2. WebView2** — já vem no Windows 11; no Windows 10 pode faltar. Confira antes
de instalar qualquer coisa (se imprimir uma versão, pule este passo):

```powershell
(Get-ItemProperty 'HKLM:\SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}' -EA 0).pv
```

Se faltar, instale pelo bootstrapper oficial, num PowerShell **como
Administrador**:

```powershell
$exe = "$env:TEMP\MicrosoftEdgeWebview2Setup.exe"
Invoke-WebRequest 'https://go.microsoft.com/fwlink/p/?LinkId=2124703' -OutFile $exe -UseBasicParsing
Start-Process -FilePath $exe -ArgumentList '/silent','/install' -Wait
```

> **Não use `winget install Microsoft.EdgeWebView2Runtime`** — ele fica carregando
> para sempre. O pacote é justamente esse bootstrapper, que baixa ~150 MB num
> processo filho destacado; o winget espera essa árvore terminar sem repassar
> progresso nenhum, e a barra fica idêntica a um travamento. Quem clonou o
> repositório pode rodar `.\run.ps1 webview2`, que faz exatamente o que está
> acima.

**3. Baixe** o `nuevo_gui.exe` da página de **Releases** do repositório.

**4. Libere no SmartScreen.** Na primeira execução o Windows vai bloquear, porque
o `.exe` não é assinado. Clique em **"Mais informações" → "Executar assim mesmo"**.
É o mesmo que o Gatekeeper faz no macOS — não é sinal de problema.

**5. Rode** — duplo clique, ou pelo PowerShell se quiser ver os logs:

```powershell
.\nuevo_gui.exe
```

#### Se algo der errado

| Sintoma | Causa provável |
| --- | --- |
| Faixa vermelha "Claude CLI não encontrado no PATH" | O `claude` não está instalado, ou está fora dos caminhos que `claudebin_windows.go` varre. Teste `claude --version` no PowerShell. |
| Janela abre em branco, ou não abre | WebView2 ausente — confira com o comando de registro do passo 2. |
| `winget install ...EdgeWebView2Runtime` fica carregando para sempre | Esperado: ele não mostra o progresso do download de ~150 MB. Use o bootstrapper do passo 2. |
| Respostas dizem "Not logged in" | Rode `claude` uma vez no PowerShell para autenticar. |
| Um console preto pisca a cada mensagem | O `CREATE_NO_WINDOW` não pegou — é bug, por favor reporte. |

#### Compilar no Windows

Só é necessário se você for editar o código na máquina Windows:

```powershell
# 1. Go e Node.js via winget (o WebView2 fica de fora — veja o passo 2 acima)
winget install GoLang.Go OpenJS.NodeJS

# 2. Claude CLI
irm https://claude.ai/install.ps1 | iex

# 3. Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest
$env:Path += ";$(go env GOPATH)\bin"

# 4. Compilar e rodar (o script confere as dependências antes)
.\run.ps1 build
.\run.ps1
```

`.\run.ps1 dev` roda com hot reload e `.\run.ps1 nsis` gera o instalador. O
script valida Go/Node/Wails/WebView2 antes de compilar e **mantém a janela aberta
em caso de erro**, em vez de fechar sem mensagem. O modo `run` não exige
toolchain — serve para executar um `.exe` baixado, desde que ele esteja em
`build\bin\`.

> Se o PowerShell recusar o script com *"a execução de scripts foi desabilitada
> neste sistema"*, rode uma vez:
> `powershell -ExecutionPolicy Bypass -File .\run.ps1 build`

> O WebView2 Runtime já vem instalado no Windows 11. No Windows 10 talvez precise
> reiniciar após a instalação. Instale com `.\run.ps1 webview2` — o comando
> detecta se já existe (inclusive instalação por usuário) e só baixa se faltar.
> Se ainda assim quiser usar o winget, as flags abaixo evitam o travamento no
> prompt de aceite das fontes:
> `winget install --id Microsoft.EdgeWebView2Runtime -e --silent --accept-source-agreements --accept-package-agreements --disable-interactivity`
> (e `winget source reset --force` se a fonte estiver emperrada).
>
> Para persistir o PATH do Go: **Configurações → Sistema → Sobre → Configurações
> avançadas do sistema → Variáveis de Ambiente** e adicione `%USERPROFILE%\go\bin`
> ao PATH do usuário.

> **Estado de verificação:** o suporte a Windows — busca do binário `claude` nos
> caminhos do sistema, execução de `claude.cmd` via `cmd.exe`, supressão do
> console (`CREATE_NO_WINDOW`) e o próprio `run.ps1` — foi escrito e compilado
> cruzado, mas **nunca executado numa máquina Windows real**. O `.exe` gerado é um
> PE32+ GUI válido, o que não é o mesmo que ter rodado. Se algo falhar, comece por
> `claudebin_windows.go`.

Você também pode gerar o `.exe` **sem toolchain nenhum no Windows**, a partir de
outra máquina — veja [gerar binários via Docker](#gerar-binários-via-docker).

---

## Modo servidor sem Docker

```bash
cd frontend && npm run build && cd ..
go build -tags server -o nuevo-gui-server .
./nuevo-gui-server                      # abre em http://127.0.0.1:8080
```

| Variável | Padrão | Para quê |
| --- | --- | --- |
| `NUEVO_ADDR` | `127.0.0.1:8080` | endereço de bind |
| `NUEVO_CWD` | home do usuário | diretório de trabalho inicial da sessão |
| `NUEVO_TOKEN` | vazio | se definido, exige `?token=<valor>` na URL |

> O bind padrão é **só loopback** de propósito: o app roda o CLI com
> `--permission-mode bypassPermissions`, então abrir a porta na rede entrega o
> filesystem a quem a alcançar. Para expor de fato (`NUEVO_ADDR=:8080`), defina
> também `NUEVO_TOKEN`. No container o `NUEVO_ADDR=:8080` é obrigatório — lá quem
> restringe o acesso à loopback do host é o port-publish do Docker.

## Arquitetura

```
nuevo_gui/
├── main_desktop.go         # entrypoint Wails (tag !server) — janela e bind do App
├── main_server.go          # entrypoint HTTP (tag server) — rotas /api/*
├── sse.go                  # hub de Server-Sent Events (tag server)
├── assets.go               # embed do frontend/dist, comum aos dois modos
├── app.go                  # bindings expostos ao frontend
├── claude.go               # gerencia o subprocesso `claude` e faz parse do JSONL
├── types.go                # structs do protocolo stream-json + payloads de eventos
├── claudebin.go            # localiza o binário 'claude' e amplia o PATH do subprocesso
├── claudebin_unix.go       #   └─ caminhos e execução no Linux/macOS
├── claudebin_windows.go    #   └─ caminhos, .cmd/.bat e supressão do console no Windows
├── main_test.go            # testes do parser JSONL e dos helpers de skills
├── run.sh / run.ps1        # helpers dev/build/run (Linux+macOS / Windows)
├── Dockerfile              # imagem do modo servidor
├── Dockerfile.build        # container que gera o .exe do Windows
└── frontend/src/
    ├── App.tsx                 # layout raiz
    ├── hooks/
    │   ├── useClaude.ts        # assina eventos → estado do chat
    │   └── useTheme.ts         # tema claro/escuro
    ├── components/
    │   ├── TopBar.tsx          # barra superior (contexto, modelo, custo, 5h, tema)
    │   ├── ContextBar.tsx      # barra de % da janela de contexto
    │   ├── RateLimitBadge.tsx  # status/countdown do limite de 5h
    │   ├── SkillSidebar.tsx    # botões de skills + nova conversa
    │   ├── FolderPicker.tsx    # seletor de pastas server-side
    │   ├── ChatView.tsx        # lista de mensagens com auto-scroll
    │   ├── Message.tsx         # bolha de mensagem (markdown / tools)
    │   ├── ToolBlock.tsx       # bloco expansível de tool use/result
    │   ├── MessageInput.tsx    # textarea + enviar
    │   └── ui/                 # componentes base (button, badge, select, ...)
    └── lib/
        ├── bridge.ts           # escolhe o transporte: Wails ou HTTP+SSE
        ├── types.ts            # tipos do estado do chat
        ├── format.ts           # formatação de números/custo/tempo
        └── utils.ts            # helper de classes CSS
```

### Fluxo de dados

O backend executa, por turno:

```bash
claude -p "<msg>" \
  --output-format stream-json \
  --verbose \
  --model <modelo> \
  --permission-mode bypassPermissions \
  [--resume <sessionId>] \
  [--plugin-dir <pasta de skills>]
```

Lê a saída JSONL linha-a-linha (`claude.go` → `handleLine`) e emite os eventos
abaixo. **Quem entrega ao frontend depende do modo**: eventos do Wails no
desktop, SSE em `/api/events` no servidor. O `ClaudeManager` não sabe a diferença
— recebe um `Emitter` do entrypoint (`claude.go` → `SetEmitter`), o que também é
o que torna o parser testável sem subir processo.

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

A continuidade da conversa é mantida com `--resume <sessionId>` (o `sessionId` é
capturado no evento `system/init`).

Do lado do frontend, `lib/bridge.ts` detecta em qual dos dois modos está rodando
(`window.go` existe?) e escolhe entre os bindings do Wails e `fetch` + `EventSource`.
Por isso o bundle React é idêntico nos dois modos.

## Testes

```bash
go test ./...
```

Cobrem as partes puras: o parse do JSONL em `handleLine` (todos os tipos de
evento, incluindo a regra de escolher a entrada de `modelUsage` com maior
atividade em vez da de maior janela) e os helpers de skills — `BrowseDirectory`,
`UseSkillsDirectory`, `toKebabCase` e `extractDescription`. Não sobem processo do
CLI nem rede.

## Notas técnicas

- **% de contexto:** precisa — derivada do `contextWindow` do `modelUsage`
  retornado pelo CLI. O backend escolhe a entrada do modelo principal da conversa
  (o que mais consumiu tokens), ignorando modelos auxiliares.
- **Limite de 5h:** o CLI **não** expõe a porcentagem exata; por isso é exibido
  **status + countdown** até `resetsAt` (do evento `rate_limit_event`).
- **Permissões:** `--permission-mode bypassPermissions` evita que a GUI trave em
  prompts de permissão do CLI. Ajuste em `claude.go` se quiser outro
  comportamento — e note que é essa escolha que torna a exposição da porta do modo
  servidor uma questão de segurança.
- **Pasta de skills:** ao selecionar uma pasta, o backend gera
  `.claude-plugin/plugin.json` e um `SKILL.md` por subpasta que tenha `.md`, e
  passa `--plugin-dir` ao CLI (`app.go` → `UseSkillsDirectory`).

## Build para outras plataformas

A tag `webkit2_41` é específica do Linux/GTK — no Windows e no macOS não se usa
nenhuma tag:

```bash
wails build                        # na respectiva plataforma
wails build -platform darwin/universal
```

Para o Windows a partir do Linux/macOS, use o
[container de build](#gerar-binários-via-docker): o CLI do Wails não suporta
cross-compilation, mas o container contorna isso com `go build` direto, já que o
backend Windows do Wails v2 não usa cgo.

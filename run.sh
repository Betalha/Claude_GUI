#!/usr/bin/env bash
# Helper para rodar o Nuevo GUI no Linux (webkit2gtk-4.1) e no macOS.
# Uso:
#   ./run.sh dev     -> modo desenvolvimento (hot reload)
#   ./run.sh build   -> compila o app em build/bin/
#   ./run.sh          -> executa o app já compilado
#
# No Windows use o run.ps1 (PowerShell) — veja o README.
set -euo pipefail

# Quando o script é aberto com duplo clique, a janela fecha junto com o shell e
# a mensagem de erro se perde. O trap segura a janela até o usuário ler.
die() {
  echo "" >&2
  echo "ERRO: $*" >&2
  echo "" >&2
  # só espera se houver alguém para ler (terminal interativo)
  if [ -t 0 ]; then
    read -r -p "Pressione Enter para fechar" _ || true
  fi
  exit 1
}
trap 'die "falhou ao executar: $BASH_COMMAND"' ERR

case "$(uname -s)" in
  Darwin)
    # macOS usa o WKWebView nativo — a tag webkit2_41 é específica do Linux/GTK.
    # Executa o binário dentro do bundle (em vez de `open`) para herdar o PATH
    # do shell e mostrar os logs no terminal.
    TAGS=""
    APP="./build/bin/nuevo_gui.app/Contents/MacOS/nuevo_gui"
    ;;
  MINGW*|MSYS*|CYGWIN*)
    die "este script é bash e não funciona no Windows.
  Use o PowerShell:   .\\run.ps1 dev"
    ;;
  *)
    # Fedora e demais distros com webkit2gtk-4.1; remova a tag se tiver a 4.0.
    TAGS="webkit2_41"
    APP="./build/bin/nuevo_gui"
    # Evita glitches de render em alguns drivers/Wayland
    export WEBKIT_DISABLE_DMABUF_RENDERER=1
    export WEBKIT_DISABLE_COMPOSITING_MODE=1
    ;;
esac

cmd="${1:-run}"

# ---- preflight ----
# Checagens explícitas com mensagem, em vez de morrer num "command not found".

need() {
  command -v "$1" >/dev/null 2>&1 || die "'$1' não encontrado no PATH.
  -> $2"
}

if [ "$cmd" != "run" ]; then
  need go "Instale o Go 1.25+ (veja o README para o comando da sua distro)"
  need node "Instale o Node.js 20+ (veja o README)"

  # o wails vive no GOPATH/bin, que raramente está no PATH por padrão
  export PATH="$PATH:$(go env GOPATH)/bin"

  need wails "Instale com:
       go install github.com/wailsapp/wails/v2/cmd/wails@latest
     E adicione ao seu ~/.bashrc / ~/.zshrc:
       export PATH=\"\$PATH:\$(go env GOPATH)/bin\""
fi

if ! command -v claude >/dev/null 2>&1; then
  echo "aviso: Claude CLI não encontrado no PATH." >&2
  echo "       O app procura em outros locais; se não achar, instale com:" >&2
  echo "       curl -fsSL https://claude.ai/install.sh | bash" >&2
  echo "" >&2
fi

wails_args=()
if [ -n "$TAGS" ]; then
  wails_args=(-tags "$TAGS")
fi

# O bash 3.2 do macOS trata "${arr[@]}" de um array vazio como variável não
# definida e aborta por causa do -u (só corrigido no bash 4.4). A forma
# ${arr[@]+"${arr[@]}"} só expande quando há elementos.
case "$cmd" in
  dev)
    exec wails dev ${wails_args[@]+"${wails_args[@]}"}
    ;;
  build)
    exec wails build ${wails_args[@]+"${wails_args[@]}"}
    ;;
  run)
    [ -x "$APP" ] || die "binário não encontrado em $APP — rode ./run.sh build antes"
    exec "$APP"
    ;;
  *)
    die "uso: ./run.sh [dev|build|run]"
    ;;
esac

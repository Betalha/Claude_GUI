#!/usr/bin/env bash
# Helper para rodar o Nuevo GUI no Linux (webkit2gtk-4.1) e no macOS.
# Uso:
#   ./run.sh dev     -> modo desenvolvimento (hot reload)
#   ./run.sh build   -> compila o app em build/bin/
#   ./run.sh          -> executa o app já compilado
set -e

export PATH="$PATH:$(go env GOPATH)/bin"

TAGS=""
case "$(uname -s)" in
  Darwin)
    # macOS usa o WKWebView nativo — a tag webkit2_41 é específica do Linux/GTK.
    # Executa o binário dentro do bundle (em vez de `open`) para herdar o PATH
    # do shell e mostrar os logs no terminal.
    APP="./build/bin/nuevo_gui.app/Contents/MacOS/nuevo_gui"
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

wails_args=()
if [ -n "$TAGS" ]; then
  wails_args=(-tags "$TAGS")
fi

cmd="${1:-run}"
case "$cmd" in
  dev)
    exec wails dev "${wails_args[@]}"
    ;;
  build)
    exec wails build "${wails_args[@]}"
    ;;
  run)
    if [ ! -x "$APP" ]; then
      echo "binário não encontrado em $APP — rode ./run.sh build antes" >&2
      exit 1
    fi
    exec "$APP"
    ;;
  *)
    echo "uso: ./run.sh [dev|build|run]"
    exit 1
    ;;
esac

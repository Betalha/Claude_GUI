#!/usr/bin/env bash
# Helper para rodar o Nuevo GUI em Fedora (webkit2gtk-4.1).
# Uso:
#   ./run.sh dev     -> modo desenvolvimento (hot reload)
#   ./run.sh build   -> gera binário em build/bin/nuevo_gui
#   ./run.sh          -> executa o binário já compilado
set -e

export PATH="$PATH:$(go env GOPATH)/bin"
# Fedora usa webkit2gtk-4.1 (tag necessária)
TAGS="webkit2_41"
# Evita glitches de render em alguns drivers/Wayland
export WEBKIT_DISABLE_DMABUF_RENDERER=1
export WEBKIT_DISABLE_COMPOSITING_MODE=1

cmd="${1:-run}"
case "$cmd" in
  dev)
    exec wails dev -tags "$TAGS"
    ;;
  build)
    exec wails build -tags "$TAGS"
    ;;
  run)
    exec ./build/bin/nuevo_gui
    ;;
  *)
    echo "uso: ./run.sh [dev|build|run]"
    exit 1
    ;;
esac

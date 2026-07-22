#!/usr/bin/env bash
# Roda dentro do container de build (Dockerfile.build), sobre o repo montado
# em /src. Gera o .exe do Windows e o binário do modo servidor.
set -euo pipefail

cd /src

# O frontend é compilado numa cópia fora do bind-mount: um `npm ci` dentro de
# /src sobrescreveria o node_modules do host com binários nativos do container.
echo "==> frontend"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp -r frontend/package.json frontend/package-lock.json frontend/src frontend/index.html \
      frontend/tsconfig.json frontend/tsconfig.node.json frontend/vite.config.ts \
      frontend/wailsjs "$work/"
(cd "$work" && npm ci --no-audit --no-fund && npm run build)

rm -rf frontend/dist
cp -r "$work/dist" frontend/dist

mkdir -p build/bin

echo "==> recursos do Windows (ícone + manifest)"
# Embute o que o `wails build` normalmente adicionaria. Os arquivos em
# build/windows/ são templates Go ({{.Info.ProductVersion}}), não manifests
# literais, então não dá para reaproveitá-los: o tipo "gui" do go-winres gera o
# equivalente (Common-Controls + DPI awareness). Se falhar, o .exe ainda
# funciona — sai só sem ícone.
if ! go-winres simply \
      --arch amd64 \
      --icon build/windows/icon.ico \
      --manifest gui \
      --product-name "Nuevo GUI" \
      --file-description "Nuevo GUI — Claude" \
      --out rsrc; then
  echo "    aviso: go-winres falhou — o .exe sairá sem ícone"
fi

echo "==> nuevo_gui.exe (windows/amd64)"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -ldflags "-H=windowsgui -s -w" -o build/bin/nuevo_gui.exe .

# O .syso só deve existir durante o build do Windows: no build Linux ele é
# ignorado, mas deixá-lo no repo confunde quem for compilar depois.
rm -f rsrc_windows_*.syso

echo "==> nuevo-gui-server (linux/amd64)"
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
  go build -tags server -ldflags "-s -w" -o build/bin/nuevo-gui-server .

echo ""
echo "pronto:"
ls -lh build/bin/

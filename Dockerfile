# Nuevo GUI — modo servidor.
#
# Uma webview nativa não atravessa a fronteira de um container, então aqui o app
# roda headless: o mesmo backend Go serve o frontend por HTTP e transmite os
# eventos por SSE. A UI abre no navegador do host — o que faz o Windows deixar
# de precisar de Go, Node, Wails e WebView2 instalados.

# ---- 1. frontend ----
FROM node:22-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# ---- 2. backend (tag 'server') ----
FROM golang:1.25-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
COPY --from=frontend /src/frontend/dist ./frontend/dist
RUN CGO_ENABLED=0 go build -tags server -ldflags="-s -w" -o /out/nuevo-gui .

# ---- 3. runtime ----
# O Claude CLI roda em Node, então a imagem final é a do Node — não uma scratch.
FROM node:22-slim

ARG UID=1000
ARG GID=1000

RUN apt-get update \
 && apt-get install -y --no-install-recommends git ca-certificates ripgrep \
 && rm -rf /var/lib/apt/lists/* \
 && npm install -g @anthropic-ai/claude-code \
 && npm cache clean --force

# UID/GID casando com o do host para que o bind-mount de ~/.claude continue
# gravável — o Claude precisa escrever estado de sessão lá.
#
# A imagem do Node já traz um usuário 'node' ocupando o UID 1000, então o UID
# pedido é liberado antes de criar o nosso. Sem isso o useradd é silenciosamente
# pulado, /home/claude nunca é criado e o mount cai num diretório root.
RUN set -eux; \
    if getent passwd "$UID" >/dev/null; then \
      userdel -r "$(getent passwd "$UID" | cut -d: -f1)" 2>/dev/null || true; \
    fi; \
    if getent group "$GID" >/dev/null; then \
      groupmod -n claude "$(getent group "$GID" | cut -d: -f1)"; \
    else \
      groupadd -g "$GID" claude; \
    fi; \
    useradd -m -u "$UID" -g "$GID" -s /bin/bash claude; \
    mkdir -p /home/claude/.claude /workspace /skills; \
    chown -R "$UID:$GID" /home/claude /workspace /skills

COPY --from=backend /out/nuevo-gui /usr/local/bin/nuevo-gui

USER $UID:$GID
WORKDIR /workspace

# HOME precisa ser explícito: o Docker não o define para USER numérico, e é lá
# que o Claude CLI procura as credenciais (~/.claude) montadas do host.
ENV HOME=/home/claude \
    NUEVO_ADDR=:8080 \
    NUEVO_CWD=/workspace

EXPOSE 8080

CMD ["nuevo-gui"]

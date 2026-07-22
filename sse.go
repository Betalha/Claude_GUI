//go:build server

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// sseMessage é um evento já serializado, pronto para ir no fio.
type sseMessage struct {
	event string
	data  []byte
}

// sseHub distribui os eventos do ClaudeManager para todos os navegadores
// conectados. Cada cliente tem um canal com buffer; se um cliente lento encher
// o buffer, o evento é descartado para ele em vez de travar o backend.
type sseHub struct {
	mu      sync.Mutex
	clients map[chan sseMessage]struct{}
}

func newSSEHub() *sseHub {
	return &sseHub{clients: make(map[chan sseMessage]struct{})}
}

func (h *sseHub) subscribe() chan sseMessage {
	ch := make(chan sseMessage, 256)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

func (h *sseHub) unsubscribe(ch chan sseMessage) {
	h.mu.Lock()
	if _, ok := h.clients[ch]; ok {
		delete(h.clients, ch)
		close(ch)
	}
	h.mu.Unlock()
}

// broadcast implementa a assinatura de Emitter.
func (h *sseHub) broadcast(event string, data any) {
	payload, err := json.Marshal(data)
	if err != nil {
		return
	}
	msg := sseMessage{event: event, data: payload}

	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.clients {
		select {
		case ch <- msg:
		default: // cliente lento: descarta em vez de bloquear o turno
		}
	}
}

// handleEvents é o endpoint SSE. Usa eventos nomeados, que casam 1:1 com os
// nomes `claude:*` já usados pelo frontend via EventsOn.
func (h *sseHub) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming não suportado", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no") // desativa buffer de proxies
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	ch := h.subscribe()
	defer h.unsubscribe(ch)

	// heartbeat: mantém a conexão viva através de proxies e do NAT do Docker
	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", msg.event, msg.data)
			flusher.Flush()
		case <-ticker.C:
			fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}

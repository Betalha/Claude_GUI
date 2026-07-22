//go:build server

package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"strings"
)

// Modo servidor: o mesmo backend, mas headless — serve o frontend embutido por
// HTTP e entrega os eventos por SSE. É o modo usado no container Docker, onde
// não existe webview nativa.

func main() {
	app := NewApp()
	app.startup(context.Background())

	hub := newSSEHub()
	app.claude.SetEmitter(hub.broadcast)

	// Default fechado: o app roda o Claude com --permission-mode
	// bypassPermissions, então abrir isso na rede entrega o filesystem inteiro a
	// quem alcançar a porta. No container o Dockerfile sobrescreve com ":8080",
	// que é o que o port-publish do Docker precisa enxergar.
	addr := os.Getenv("NUEVO_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	token := os.Getenv("NUEVO_TOKEN")

	mux := http.NewServeMux()
	registerAPI(mux, app, hub)
	registerAssets(mux)

	log.Printf("Nuevo GUI (modo servidor) em http://%s", displayAddr(addr))
	// Dentro do container o bind em todas as interfaces é obrigatório para o
	// port-publish do Docker funcionar, e ali a porta costuma sair só na
	// loopback do host — por isso o aviso fala em condicional, em vez de
	// afirmar uma exposição que ele não tem como confirmar.
	if token == "" && !isLoopback(addr) {
		log.Printf("aviso: escutando em %s sem NUEVO_TOKEN — se esta porta estiver "+
			"publicada além da loopback, qualquer um que a alcance executa comandos "+
			"com acesso total ao filesystem", addr)
	}
	if err := http.ListenAndServe(addr, withAuth(token, mux)); err != nil {
		log.Fatal(err)
	}
}

// displayAddr transforma o endereço de bind em algo clicável no terminal:
// ":8080" (todas as interfaces) vira "localhost:8080".
func displayAddr(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	return net.JoinHostPort(host, port)
}

// isLoopback indica se o endereço de bind só aceita conexões da própria
// máquina. Um host vazio (":8080") significa todas as interfaces.
func isLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	if host == "" {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// withAuth exige o header X-Auth-Token quando NUEVO_TOKEN está definido. O app
// roda o Claude com --permission-mode bypassPermissions, então quem alcança
// esta porta tem acesso total ao filesystem do processo.
func withAuth(token string, next http.Handler) http.Handler {
	if token == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("X-Auth-Token")
		if got == "" {
			got = r.URL.Query().Get("token") // EventSource não manda headers
		}
		if subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
			http.Error(w, "não autorizado", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ---- helpers ----

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

// decode lê o corpo JSON da requisição para dst.
func decode(r *http.Request, dst any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(dst)
}

// ---- rotas ----

func registerAPI(mux *http.ServeMux, app *App, hub *sseHub) {
	mux.HandleFunc("GET /api/events", hub.handleEvents)

	mux.HandleFunc("GET /api/cli", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, app.CheckClaudeCLI())
	})

	// Consultado ao carregar a página: um F5 no meio de um turno zera o estado do
	// frontend enquanto o backend continua ocupado.
	mux.HandleFunc("GET /api/status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{
			"busy":      app.IsBusy(),
			"cwd":       app.GetWorkingDir(),
			"skillsDir": app.GetSkillsDir(),
		})
	})

	mux.HandleFunc("POST /api/message", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Text string `json:"text"`
		}
		if err := decode(r, &body); err != nil {
			writeErr(w, err, http.StatusBadRequest)
			return
		}
		if err := app.SendMessage(body.Text); err != nil {
			writeErr(w, err, http.StatusConflict)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	})

	mux.HandleFunc("POST /api/skill", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Name string `json:"name"`
		}
		if err := decode(r, &body); err != nil {
			writeErr(w, err, http.StatusBadRequest)
			return
		}
		if err := app.RunSkill(body.Name); err != nil {
			writeErr(w, err, http.StatusConflict)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	})

	mux.HandleFunc("POST /api/model", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Model string `json:"model"`
		}
		if err := decode(r, &body); err != nil {
			writeErr(w, err, http.StatusBadRequest)
			return
		}
		app.SetModel(body.Model)
		writeJSON(w, map[string]bool{"ok": true})
	})

	mux.HandleFunc("POST /api/new", func(w http.ResponseWriter, r *http.Request) {
		app.NewConversation()
		writeJSON(w, map[string]bool{"ok": true})
	})

	// pasta de skills
	mux.HandleFunc("GET /api/skills-dir", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"dir": app.GetSkillsDir()})
	})

	mux.HandleFunc("POST /api/skills-dir", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Dir string `json:"dir"`
		}
		if err := decode(r, &body); err != nil {
			writeErr(w, err, http.StatusBadRequest)
			return
		}
		skills, err := app.UseSkillsDirectory(body.Dir)
		if err != nil {
			writeErr(w, err, http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]any{"dir": app.GetSkillsDir(), "skills": skills})
	})

	mux.HandleFunc("DELETE /api/skills-dir", func(w http.ResponseWriter, r *http.Request) {
		app.ClearSkillsDir()
		writeJSON(w, map[string]bool{"ok": true})
	})

	mux.HandleFunc("GET /api/skills", func(w http.ResponseWriter, r *http.Request) {
		skills, err := app.ListSkillsFromDirectory(r.URL.Query().Get("dir"))
		if err != nil {
			writeErr(w, err, http.StatusBadRequest)
			return
		}
		if skills == nil {
			skills = []string{}
		}
		writeJSON(w, skills)
	})

	mux.HandleFunc("GET /api/browse", func(w http.ResponseWriter, r *http.Request) {
		listing, err := app.BrowseDirectory(r.URL.Query().Get("path"))
		if err != nil {
			writeErr(w, err, http.StatusBadRequest)
			return
		}
		writeJSON(w, listing)
	})

	// diretório de trabalho da sessão
	mux.HandleFunc("GET /api/cwd", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"cwd": app.GetWorkingDir()})
	})

	mux.HandleFunc("POST /api/cwd", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Dir string `json:"dir"`
		}
		if err := decode(r, &body); err != nil {
			writeErr(w, err, http.StatusBadRequest)
			return
		}
		app.SetWorkingDir(body.Dir)
		writeJSON(w, map[string]bool{"ok": true})
	})
}

// registerAssets serve o frontend embutido, com fallback SPA para o index.
func registerAssets(mux *http.ServeMux) {
	dist, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		log.Fatalf("frontend/dist não embutido: %v", err)
	}
	files := http.FileServer(http.FS(dist))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		clean := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if clean == "" || clean == "." {
			clean = "index.html"
		}
		if _, err := fs.Stat(dist, clean); err != nil {
			// rota desconhecida: devolve o index para o roteamento do cliente
			r = r.Clone(r.Context())
			r.URL.Path = "/"
		}
		files.ServeHTTP(w, r)
	})
}

package web

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	serina "serina/src/core/application"
	"serina/src/core/engine"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed assets
var assetFS embed.FS

// Server struct
type Server struct {
	mux       *http.ServeMux
	logger    *slog.Logger
	templates *template.Template
	assets    http.Handler

	base       *serina.Serina
	tt         engine.TranspositionTable[engine.Node]
	searchMu   sync.Mutex
	engineTime time.Duration
}

// NewServer creates a new HTTP server and setup routing
func NewServer(logger *slog.Logger) *Server {
	templates := template.Must(template.New("").ParseFS(templateFS, "templates/*.html"))

	assets, err := fs.Sub(assetFS, "assets")
	if err != nil {
		panic(fmt.Sprintf("failed to load web assets: %v", err))
	}

	base, err := serina.NewSerina(startFEN)
	if err != nil {
		panic(fmt.Sprintf("failed to initialize base position: %v", err))
	}

	server := &Server{
		mux:        http.NewServeMux(),
		logger:     logger,
		templates:  templates,
		assets:     http.StripPrefix("/assets/", http.FileServer(http.FS(assets))),
		base:       base,
		tt:         engine.NewSearchTranspositionTable(18),
		engineTime: playEngineTime,
	}

	server.RegisterHandler()

	return server
}

// newPosition builds a request-local position that reuses the server's
// Zobrist keys, keeping shared transposition table entries consistent.
func (server *Server) newPosition(fen string) (*serina.Serina, error) {
	return server.base.WithFEN(fen)
}

// RegisterHandler register all route
func (server *Server) RegisterHandler() {
	server.mux.HandleFunc("GET /{$}", server.Home)
	server.mux.Handle("GET /assets/", server.assets)

	// Perft tool
	server.mux.HandleFunc("GET /perft", server.PerftPage)
	server.mux.HandleFunc("POST /perft/board", server.PerftBoardHTML)
	server.mux.HandleFunc("POST /perft/run", server.PerftRunHTML)
	server.mux.HandleFunc("POST /api/v1/perft", server.PerftAPI)

	// Play mode
	server.mux.HandleFunc("GET /play", server.PlayPage)
	server.mux.HandleFunc("POST /play/new", server.PlayNewHTML)
	server.mux.HandleFunc("POST /play/move", server.PlayMoveHTML)
	server.mux.HandleFunc("POST /play/player-move", server.PlayPlayerMoveHTML)
	server.mux.HandleFunc("POST /play/engine-move", server.PlayEngineMoveHTML)
	server.mux.HandleFunc("POST /play/state", server.PlayStateHTML)
	server.mux.HandleFunc("POST /api/v1/play/new", server.PlayNewAPI)
	server.mux.HandleFunc("POST /api/v1/play/move", server.PlayMoveAPI)
	server.mux.HandleFunc("POST /api/v1/play/player-move", server.PlayPlayerMoveAPI)
	server.mux.HandleFunc("POST /api/v1/play/engine-move", server.PlayEngineMoveAPI)
	server.mux.HandleFunc("POST /api/v1/play/state", server.PlayStateAPI)

	// Development tool
	server.mux.HandleFunc("GET /development", server.DevelopmentPage)
	server.mux.HandleFunc("POST /development/board", server.DevelopmentHTML)
	server.mux.HandleFunc("POST /api/v1/development", server.DevelopmentAPI)
}

// Home redirects the root page to the first tool.
func (server *Server) Home(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/perft", http.StatusSeeOther)
}

// Start runs the HTTP server on a specific address
func (server *Server) Start() error {
	// Use environment port if provided
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	server.logger.Info(fmt.Sprintf("Server start at %s:%s", "http://localhost", port))
	return http.ListenAndServe(fmt.Sprintf(":%s", "8000"), server.mux)
}

// Handler exposes the HTTP handler, which is useful for tests.
func (server *Server) Handler() http.Handler {
	return server.mux
}

// WriteError writes an error response in JSON format
func (server *Server) WriteError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"message": message,
	})
}

// WriteJSON writes a JSON response with the given status code and data in any data type
func (server *Server) WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"data": data,
	})
}

// layoutData is the shared page shell fed to layout.html.
type layoutData struct {
	Title   string
	Active  string
	Content template.HTML
}

// render executes a named template directly into the response.
func (server *Server) render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := server.templates.ExecuteTemplate(w, name, data); err != nil {
		server.logger.Error("failed to render template", "template", name, "error", err)
	}
}

// renderPage renders a page fragment inside the shared layout.
func (server *Server) renderPage(w http.ResponseWriter, page, title, active string, data any) {
	var body bytes.Buffer
	if err := server.templates.ExecuteTemplate(&body, page, data); err != nil {
		server.logger.Error("failed to render page", "page", page, "error", err)
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	server.render(w, "layout", layoutData{
		Title:   title,
		Active:  active,
		Content: template.HTML(body.String()),
	})
}

// decodeJSON reads a JSON request body into dst.
func decodeJSON(r *http.Request, dst any) error {
	err := json.NewDecoder(r.Body).Decode(dst)
	if err != nil {
		return err
	}

	return r.Body.Close()
}

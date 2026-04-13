package dashboard

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"time"
)

// Handler provides HTTP handlers for the dashboard.
type Handler struct {
	startTime time.Time
	version   string
}

// NewHandler creates a new dashboard handler.
func NewHandler() *Handler {
	return &Handler{
		startTime: time.Now(),
		version:   "0.1.0",
	}
}

type statusResponse struct {
	Name       string `json:"name"`
	Version    string `json:"version"`
	Uptime     string `json:"uptime"`
	OS         string `json:"os"`
	Arch       string `json:"arch"`
	GoVersion  string `json:"go_version"`
	Goroutines int    `json:"goroutines"`
	MemoryMB   float64 `json:"memory_mb"`
}

func (h *Handler) handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	uptime := time.Since(h.startTime).Round(time.Second)

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
	<meta charset="UTF-8">
	<title>Djinn Dashboard 🧞</title>
	<style>
		* { margin: 0; padding: 0; box-sizing: border-box; }
		body { font-family: -apple-system, BlinkMacSystemFont, 'SF Pro', sans-serif; background: #0d1117; color: #c9d1d9; min-height: 100vh; padding: 40px; }
		.header { text-align: center; margin-bottom: 40px; }
		.header h1 { font-size: 2.5em; color: #58a6ff; }
		.header p { color: #8b949e; font-size: 1.1em; margin-top: 8px; }
		.grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 20px; max-width: 900px; margin: 0 auto; }
		.card { background: #161b22; border: 1px solid #30363d; border-radius: 12px; padding: 24px; }
		.card h3 { color: #58a6ff; margin-bottom: 12px; font-size: 0.9em; text-transform: uppercase; letter-spacing: 1px; }
		.card .value { font-size: 1.8em; font-weight: 700; color: #f0f6fc; }
		.card .label { color: #8b949e; font-size: 0.85em; margin-top: 4px; }
		.status { display: inline-block; width: 10px; height: 10px; background: #3fb950; border-radius: 50%%; margin-right: 8px; animation: pulse 2s infinite; }
		@keyframes pulse { 0%%, 100%% { opacity: 1; } 50%% { opacity: 0.5; } }
		.footer { text-align: center; margin-top: 40px; color: #484f58; font-size: 0.85em; }
	</style>
</head>
<body>
	<div class="header">
		<h1>🧞 Djinn Dashboard</h1>
		<p><span class="status"></span>The Unseen Servant is active</p>
	</div>
	<div class="grid">
		<div class="card">
			<h3>⏱️ Uptime</h3>
			<div class="value">%s</div>
		</div>
		<div class="card">
			<h3>💻 System</h3>
			<div class="value">%s/%s</div>
			<div class="label">%s</div>
		</div>
		<div class="card">
			<h3>⚡ Goroutines</h3>
			<div class="value">%d</div>
		</div>
		<div class="card">
			<h3>🧠 Memory</h3>
			<div class="value">%.1f MB</div>
		</div>
	</div>
	<div class="footer">Djinn v%s — جن — github.com/sharpdeveye/djinn</div>
</body>
</html>`,
		uptime,
		runtime.GOOS, runtime.GOARCH, runtime.Version(),
		runtime.NumGoroutine(),
		float64(memStats.Alloc)/1024/1024,
		h.version,
	)

	fmt.Fprint(w, html)
}

func (h *Handler) handleStatus(w http.ResponseWriter, r *http.Request) {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	status := statusResponse{
		Name:       "Djinn",
		Version:    h.version,
		Uptime:     time.Since(h.startTime).Round(time.Second).String(),
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		GoVersion:  runtime.Version(),
		Goroutines: runtime.NumGoroutine(),
		MemoryMB:   float64(memStats.Alloc) / 1024 / 1024,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"status":"ok"}`)
}

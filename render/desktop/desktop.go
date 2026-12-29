package desktop

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/render/web"
)

// Config defines settings for launching a GoUILib desktop application window.
type Config struct {
	Title    string
	Width    int
	Height   int
	WebOpts  web.Options
	OnAction func(action, payload string) (map[string]any, error)
}

// App hosts a GoUILib UI inside a standalone native OS app window
// using the system WebView/Chromium engine (zero CGo required).
//
// Using Chromium/WebView2/WebKit gives GoUILib hardware-accelerated rendering,
// exact parity with the Web target, and flawless Devanagari shaping for Marathi & Hindi.
type App struct {
	cfg      Config
	renderer *web.Renderer
	server   *http.Server
	url      string
}

// New creates a Desktop App configured with Config.
func New(cfg Config) *App {
	if cfg.Width <= 0 {
		cfg.Width = 1280
	}
	if cfg.Height <= 0 {
		cfg.Height = 820
	}
	if cfg.Title == "" {
		cfg.Title = "GoUILib Desktop"
	}
	// Inject lightweight IPC bridge JS so data-ui-on-click triggers Go callbacks directly.
	cfg.WebOpts.CustomJS += `
window.goui = Object.assign(window.goui || {}, {
  send: function (action, payload) {
    fetch("/__goui/action", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ action: action, payload: payload || "" })
    })
    .then(function (r) { return r.json(); })
    .then(function (res) {
      if (res && res.toast && window.goui.toast) {
        window.goui.toast(res.toast, res.tone || "info");
      }
    })
    .catch(function (err) { console.error("GoUILib IPC error:", err); });
  }
});
`
	return &App{
		cfg:      cfg,
		renderer: web.New(cfg.WebOpts),
	}
}

// URL returns the bound local loopback URL once Start is called.
func (a *App) URL() string { return a.url }

// Run starts the loopback server, opens a standalone desktop window, and blocks until ctx is done.
func (a *App) Run(ctx context.Context, page func(rctx *core.RenderContext) core.Node) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", a.renderer.Handler(func(_ *core.RenderContext) string {
		return a.cfg.Title
	}, page))
	mux.HandleFunc("/__goui/action", a.handleAction)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("desktop listen: %w", err)
	}
	a.url = "http://" + ln.Addr().String()
	a.server = &http.Server{Handler: mux}

	go func() {
		if err := a.server.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("desktop server error: %v", err)
		}
	}()

	if err := openAppWindow(a.url, a.cfg.Width, a.cfg.Height); err != nil {
		log.Printf("could not auto-open desktop window (%v); open manually at %s", err, a.url)
	}

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return a.server.Shutdown(shutdownCtx)
}

func (a *App) handleAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Action  string `json:"action"`
		Payload string `json:"payload"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	var resp map[string]any
	var err error
	if a.cfg.OnAction != nil {
		resp, err = a.cfg.OnAction(req.Action, req.Payload)
	}
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": err.Error()})
		return
	}
	if resp == nil {
		resp = map[string]any{"ok": true}
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func openAppWindow(url string, width, height int) error {
	sizeArg := fmt.Sprintf("--window-size=%d,%d", width, height)
	appArg := "--app=" + url

	switch runtime.GOOS {
	case "windows":
		// Prefer Edge/Chrome app mode for a clean frameless desktop app window using WebView/Chromium engine.
		candidates := []string{
			os.Getenv("ProgramFiles(x86)") + `\Microsoft\Edge\Application\msedge.exe`,
			os.Getenv("ProgramFiles") + `\Microsoft\Edge\Application\msedge.exe`,
			os.Getenv("ProgramFiles") + `\Google\Chrome\Application\chrome.exe`,
			os.Getenv("LocalAppData") + `\Google\Chrome\Application\chrome.exe`,
		}
		for _, bin := range candidates {
			if _, err := os.Stat(bin); err == nil {
				return exec.Command(bin, appArg, sizeArg).Start()
			}
		}
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		for _, app := range []string{"Google Chrome", "Microsoft Edge"} {
			if err := exec.Command("open", "-na", app, "--args", appArg, sizeArg).Start(); err == nil {
				return nil
			}
		}
		return exec.Command("open", url).Start()
	default:
		for _, bin := range []string{"microsoft-edge", "google-chrome", "chromium", "chromium-browser"} {
			if p, err := exec.LookPath(bin); err == nil {
				return exec.Command(p, appArg, sizeArg).Start()
			}
		}
		return exec.Command("xdg-open", url).Start()
	}
}

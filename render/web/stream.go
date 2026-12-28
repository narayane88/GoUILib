package web

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/narayane88/GoUILib/core"
)

// PartialHandler serves an HTML fragment rendered from a single core.Node for
// zero-dependency declarative partial swaps (data-ui-swap="<url>", data-ui-target="#id").
func (r *Renderer) PartialHandler(fn func(ctx *core.RenderContext, req *http.Request) core.Node) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		ctx := r.ContextFromRequest(req)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if fn == nil {
			return
		}
		node := fn(ctx, req)
		if node == nil {
			return
		}
		_, _ = w.Write([]byte(node.Render(ctx)))
	}
}

// Stream wraps an http.ResponseWriter for Server-Sent Events (SSE) live updates
// powering real-time dashboards, background progress bars, logs, and notifications.
type Stream struct {
	w       http.ResponseWriter
	flusher http.Flusher
	ctx     *core.RenderContext
}

// NewStream initializes an SSE response stream. Returns ok=false if the underlying
// ResponseWriter does not implement http.Flusher.
func (r *Renderer) NewStream(w http.ResponseWriter, req *http.Request) (*Stream, bool) {
	fl, ok := w.(http.Flusher)
	if !ok {
		return nil, false
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	ctx := r.ContextFromRequest(req)
	fl.Flush()
	return &Stream{w: w, flusher: fl, ctx: ctx}, true
}

// Context returns the request's RenderContext (theme, locale, Devanagari digit preference).
func (s *Stream) Context() *core.RenderContext {
	return s.ctx
}

// Send emits an unnamed SSE data frame.
func (s *Stream) Send(data string) error {
	return s.SendEvent("", data)
}

// SendEvent emits a named SSE event handling multi-line payloads safely.
func (s *Stream) SendEvent(event, data string) error {
	var b strings.Builder
	if event != "" {
		fmt.Fprintf(&b, "event: %s\n", strings.ReplaceAll(event, "\n", ""))
	}
	lines := strings.Split(data, "\n")
	for _, ln := range lines {
		fmt.Fprintf(&b, "data: %s\n", ln)
	}
	b.WriteByte('\n')
	if _, err := s.w.Write([]byte(b.String())); err != nil {
		return err
	}
	s.flusher.Flush()
	return nil
}

// SendNode renders a core.Node to HTML and pushes it over SSE for live DOM replacement.
func (s *Stream) SendNode(event string, node core.Node) error {
	if node == nil {
		return nil
	}
	return s.SendEvent(event, node.Render(s.ctx))
}

// KeepAlive emits an SSE comment frame to keep proxies/load-balancers open.
func (s *Stream) KeepAlive() error {
	if _, err := s.w.Write([]byte(": keepalive\n\n")); err != nil {
		return err
	}
	s.flusher.Flush()
	return nil
}

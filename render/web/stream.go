package web

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/narayane88/GoUILib/v4/core"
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

// HubOptions configures a shared SSE broadcast Hub.
type HubOptions struct {
	KeepAlive time.Duration // defaults to 25s
	Buffer    int           // bounded per-client queue (defaults to 16)
}

type sseMsg struct {
	event string
	data  string
}

type hubClient struct {
	ch  chan sseMsg
	ctx *core.RenderContext
}

// Hub fans out Server-Sent Events across any number of connected tabs using a single
// shared broadcaster instead of spawning per-tab polling tickers.
//
// Tip: if your http.Server sets WriteTimeout, Hub.Handler automatically clears the
// write deadline for the SSE response via http.NewResponseController.
type Hub struct {
	mu        sync.RWMutex
	clients   map[*hubClient]struct{}
	keepAlive time.Duration
	bufSize   int
	closed    bool
}

// NewHub creates a new shared SSE broadcast Hub.
func NewHub(opts ...HubOptions) *Hub {
	var o HubOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	if o.KeepAlive <= 0 {
		o.KeepAlive = 25 * time.Second
	}
	if o.Buffer <= 0 {
		o.Buffer = 16
	}
	return &Hub{
		clients:   make(map[*hubClient]struct{}),
		keepAlive: o.KeepAlive,
		bufSize:   o.Buffer,
	}
}

// ClientCount returns the number of currently connected SSE clients.
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// Broadcast sends a named SSE event to all connected clients without blocking.
// Slow clients whose bounded queue is full drop the oldest/latest message safely.
func (h *Hub) Broadcast(event, data string) {
	msg := sseMsg{event: event, data: data}
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.closed {
		return
	}
	for c := range h.clients {
		select {
		case c.ch <- msg:
		default:
		}
	}
}

// BroadcastNode renders node per connected client (honoring each client's locale/digits)
// and pushes it over SSE without blocking.
func (h *Hub) BroadcastNode(event string, node core.Node) {
	if node == nil {
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.closed {
		return
	}
	for c := range h.clients {
		msg := sseMsg{event: event, data: node.Render(c.ctx)}
		select {
		case c.ch <- msg:
		default:
		}
	}
}

// Close disconnects all connected SSE clients gracefully.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.closed = true
	for c := range h.clients {
		close(c.ch)
		delete(h.clients, c)
	}
}

// Handler returns an http.HandlerFunc that subscribes each browser tab to the Hub.
func (h *Hub) Handler(r *Renderer) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		// Clear WriteTimeout so long-lived SSE streams aren't terminated mid-flight.
		_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
		stream, ok := r.NewStream(w, req)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}
		client := &hubClient{
			ch:  make(chan sseMsg, h.bufSize),
			ctx: stream.Context(),
		}
		h.mu.Lock()
		if h.closed {
			h.mu.Unlock()
			return
		}
		h.clients[client] = struct{}{}
		h.mu.Unlock()

		defer func() {
			h.mu.Lock()
			if _, exists := h.clients[client]; exists {
				delete(h.clients, client)
				close(client.ch)
			}
			h.mu.Unlock()
		}()

		ticker := time.NewTicker(h.keepAlive)
		defer ticker.Stop()

		for {
			select {
			case <-req.Context().Done():
				return
			case msg, open := <-client.ch:
				if !open {
					return
				}
				if err := stream.SendEvent(msg.event, msg.data); err != nil {
					return
				}
			case <-ticker.C:
				if err := stream.KeepAlive(); err != nil {
					return
				}
			}
		}
	}
}

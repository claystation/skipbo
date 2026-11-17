package server

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/claystation/skipbo/internal/protocol"
)

// client is one WebSocket connection: a read loop in the HTTP handler
// goroutine, a writer draining the send queue, and a heartbeat pinger.
type client struct {
	srv    *Server
	ws     *websocket.Conn
	send   chan []byte
	ctx    context.Context
	cancel context.CancelFunc
	once   sync.Once
	closed chan struct{} // closed once the connection has been shut down
}

func (s *Server) serveWS(w http.ResponseWriter, r *http.Request) {
	if status := s.admit(); status != 0 {
		http.Error(w, "server busy", status)
		return
	}
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: s.cfg.AllowedOrigins})
	if err != nil {
		s.release(nil)
		return // Accept has already written the HTTP error
	}
	if s.cfg.MaxMessageBytes > 0 {
		ws.SetReadLimit(int64(s.cfg.MaxMessageBytes))
	}
	ctx, cancel := context.WithCancel(r.Context())
	c := &client{srv: s, ws: ws, send: make(chan []byte, s.cfg.SendBuffer), ctx: ctx, cancel: cancel,
		closed: make(chan struct{})}
	if !s.register(c) {
		cancel()
		_ = ws.Close(websocket.StatusTryAgainLater, "server shutting down")
		s.release(c)
		return
	}
	defer s.release(c)
	defer cancel()

	var loops sync.WaitGroup
	loops.Add(2)
	go func() { defer loops.Done(); c.writeLoop() }()
	go func() { defer loops.Done(); c.pingLoop() }()

	c.Send(protocol.NewHello())
	session := s.hub.Connect(c)
	c.readLoop(session)
	session.Close()

	c.closeWith(websocket.StatusNormalClosure, "") // no-op if already closing
	<-c.closed
	loops.Wait()
}

// maxStrikes is how many rate-limited messages a connection may send before it is dropped.
const maxStrikes = 10

func (c *client) readLoop(session Session) {
	limit := newLimiter(c.srv.cfg.RatePerSecond, c.srv.cfg.RateBurst, time.Now())
	strikes := 0
	for {
		typ, data, err := c.ws.Read(c.ctx)
		if err != nil {
			return
		}
		if typ != websocket.MessageText {
			c.closeWith(websocket.StatusUnsupportedData, "text frames only")
			return
		}
		if !limit.allow(time.Now()) {
			if strikes++; strikes >= maxStrikes {
				c.closeWith(websocket.StatusPolicyViolation, "rate limit exceeded")
				return
			}
			c.Send(protocol.NewError(protocol.ErrRateLimited, "too many messages, slow down"))
			continue
		}
		msg, err := protocol.ParseClient(data)
		if err != nil {
			c.Send(protocol.NewError(protocol.ErrBadRequest, err.Error()))
			continue
		}
		session.Handle(msg)
	}
}

func (c *client) writeLoop() {
	for {
		select {
		case <-c.ctx.Done():
			return
		case data := <-c.send:
			ctx, cancel := context.WithTimeout(c.ctx, c.srv.cfg.WriteTimeout)
			err := c.ws.Write(ctx, websocket.MessageText, data)
			cancel()
			if err != nil {
				c.drop()
				return
			}
		}
	}
}

// pingLoop drops connections that stop answering pings.
func (c *client) pingLoop() {
	t := time.NewTicker(c.srv.cfg.PingInterval)
	defer t.Stop()
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-t.C:
			ctx, cancel := context.WithTimeout(c.ctx, c.srv.cfg.PongTimeout)
			err := c.ws.Ping(ctx)
			cancel()
			if err != nil && c.ctx.Err() == nil {
				c.srv.log.Debug("ping failed", "err", err)
				c.drop()
				return
			}
		}
	}
}

// Send queues msg as a JSON text frame. It never blocks: a connection whose
// queue is full cannot keep up and is closed.
func (c *client) Send(msg any) {
	data, err := json.Marshal(msg)
	if err != nil {
		c.srv.log.Error("marshal message", "err", err)
		return
	}
	select {
	case c.send <- data:
	default:
		c.drop()
	}
}

// closeWith closes the connection with a close frame, once; later calls are
// no-ops. The handshake runs in the background so callers never wait on a peer.
func (c *client) closeWith(code websocket.StatusCode, reason string) {
	c.once.Do(func() {
		go func() {
			_ = c.ws.Close(code, reason)
			c.finish()
		}()
	})
}

// drop tears the connection down without a handshake, for peers that have
// stopped answering (failed pings or writes, a full send queue).
func (c *client) drop() {
	c.once.Do(func() {
		_ = c.ws.CloseNow()
		c.finish()
	})
}

func (c *client) finish() {
	c.cancel()
	close(c.closed)
}

// shutdown closes the connection because the server is stopping.
func (c *client) shutdown() { c.closeWith(websocket.StatusGoingAway, "server shutting down") }

// Close ends the connection, e.g. because a newer one took over its seat.
func (c *client) Close() {
	c.closeWith(websocket.StatusNormalClosure, "replaced by a newer connection")
}

package tunnel

import (
	"bufio"
	"context"
	"crypto/subtle"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Relay struct {
	domain, token string
	mu sync.Mutex
	sites map[string]*site
	pending map[string]*request
}

type site struct {
	ctx context.Context
	open chan string
	slots chan struct{}
	proxy *httputil.ReverseProxy
}

type request struct {
	conn chan net.Conn
	done chan struct{}
}

func NewRelay(domain, token string) *Relay {
	return &Relay{
		domain: strings.ToLower(domain), token: token,
		sites: make(map[string]*site), pending: make(map[string]*request),
	}
}

func (s *Relay) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(r.Host)
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	if host == "relay."+s.domain {
		if r.Method != "GET" || !upgraded(r.Header) || r.Header.Get("Origin") != "" ||
			r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
			http.Error(w, "ShareLocal CLI required", 400)
			return
		}
		if s.token != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+s.token)) != 1 {
			http.Error(w, "invalid credentials", 401)
			return
		}
		switch r.URL.Path {
		case controlPath:
			s.register(w, r)
		case streamPath:
			s.attach(w, r)
		default:
			http.NotFound(w, r)
		}
		return
	}

	s.mu.Lock()
	t := s.sites[host]
	s.mu.Unlock()
	if t == nil {
		http.Error(w, "ShareLocal link is offline", 404)
		return
	}
	if r.Method == "CONNECT" || r.URL.IsAbs() || !strings.HasPrefix(r.URL.Path, "/") ||
		(r.Header.Get("Upgrade") != "" && !strings.EqualFold(r.Header.Get("Upgrade"), "websocket")) {
		http.Error(w, "only HTTP and WebSocket requests are supported", 400)
		return
	}
	select {
	case t.slots <- struct{}{}:
		defer func() { <-t.slots }()
	default:
		http.Error(w, "tunnel busy", 503)
		return
	}
	t.proxy.ServeHTTP(w, r)
}

func (s *Relay) register(w http.ResponseWriter, r *http.Request) {
	port, err := strconv.Atoi(r.URL.Query().Get("port"))
	if err != nil || port < 1 || port > 65535 {
		http.Error(w, "invalid port", 400)
		return
	}
	host := nonce()[:24]+"."+s.domain
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	t := &site{ctx: ctx, open: make(chan string), slots: make(chan struct{}, 48)}
	t.proxy = s.proxy(t, host, "localhost:"+strconv.Itoa(port))
	s.mu.Lock()
	if len(s.sites) >= 1024 || s.sites[host] != nil {
		s.mu.Unlock()
		http.Error(w, "relay busy", 503)
		return
	}
	s.sites[host] = t
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.sites, host)
		s.mu.Unlock()
	}()
	c := accept(w)
	if c == nil {
		return
	}
	defer c.Close()
	go func() {
		defer cancel()
		scan := bufio.NewScanner(c)
		scan.Buffer(make([]byte, 64), 64)
		for {
			c.SetReadDeadline(time.Now().Add(3*heartbeat))
			if !scan.Scan() || scan.Text() != "pong" {
				return
			}
		}
	}()
	tick := time.NewTicker(heartbeat)
	defer tick.Stop()
	line := "https://"+host
	for {
		c.SetWriteDeadline(time.Now().Add(handshake))
		if _, err := io.WriteString(c, line+"\n"); err != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			line = "ping"
		case id := <-t.open:
			line = "open "+id
		}
	}
}

// A ticket is consumed atomically and never appears in the request URL.
func (s *Relay) attach(w http.ResponseWriter, r *http.Request) {
	id := r.Header.Get("Sharelocal-Ticket")
	s.mu.Lock()
	p := s.pending[id]
	delete(s.pending, id)
	s.mu.Unlock()
	if p == nil {
		http.NotFound(w, r)
		return
	}
	c := accept(w)
	if c == nil {
		return
	}
	select {
	case p.conn <- c:
	case <-p.done:
		c.Close()
	}
}

func (s *Relay) dial(ctx context.Context, t *site) (net.Conn, error) {
	id := nonce()
	p := &request{make(chan net.Conn), make(chan struct{})}
	s.mu.Lock()
	s.pending[id] = p
	s.mu.Unlock()
	defer func() {
		close(p.done)
		s.mu.Lock()
		delete(s.pending, id)
		s.mu.Unlock()
	}()
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	select {
	case t.open <- id:
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-t.ctx.Done():
		return nil, t.ctx.Err()
	}
	select {
	case c := <-p.conn:
		return &tracked{c, context.AfterFunc(t.ctx, func() { c.Close() })}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-t.ctx.Done():
		return nil, t.ctx.Err()
	}
}

type tracked struct {
	net.Conn
	stop func() bool
}

func (c *tracked) Close() error {
	c.stop()
	return c.Conn.Close()
}

func (s *Relay) proxy(t *site, host, local string) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return s.dial(ctx, t)
			},
			DisableKeepAlives: true,
			ResponseHeaderTimeout: 60*time.Second,
		},
		Rewrite: func(p *httputil.ProxyRequest) {
			p.Out.URL.Scheme = "http"
			p.Out.URL.Host = local
			p.Out.Host = local
			p.Out.Header.Set("X-Forwarded-Host", host)
			p.Out.Header.Set("X-Forwarded-Proto", "https")
			if p.In.Header.Get("Origin") == "https://"+host {
				p.Out.Header.Set("Origin", "http://"+local)
			}
		},
		ModifyResponse: func(r *http.Response) error {
			if u, err := r.Location(); err == nil && u.Scheme == "http" && u.Host == local {
				u.Scheme, u.Host = "https", host
				r.Header.Set("Location", u.String())
			}
			r.Header.Set("Cache-Control", "no-store")
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			http.Error(w, "Local app unavailable", 502)
		},
	}
}

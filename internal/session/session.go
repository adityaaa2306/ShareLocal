// Package session serves a single local app through a loopback HTTP proxy.
// The tunnel connects only to this listener. Inspection uses a separate listener.
package session

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed review.js
var reviewJS []byte

//go:embed dashboard.html
var dashboard []byte

const prefix = "/.sharelocal/"
const visitorCookie = "__Host-sharelocal-viewer"

type Options struct {
	Review, Inspect bool
	Password        string
	Log             io.Writer
}
type Request struct {
	Time         time.Time
	Method, Path string
	Status       int
	Millis       int64
}
type Note struct {
	Path, Element, Text string
	Width, Height, X, Y int
}
type state struct {
	Visitors int
	Requests []Request
	Notes    []Note
}
type Session struct {
	Options
	proxy  *httputil.ReverseProxy
	mu     sync.Mutex
	public string
	active map[string]time.Time
	state  state
}

func ID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}

func (s *Session) SetLink(link string) {
	s.mu.Lock()
	s.public = link
	s.mu.Unlock()
}

func New(addr string, port int, o Options) *Session {
	if o.Log == nil {
		o.Log = io.Discard
	}
	s := &Session{Options: o, active: map[string]time.Time{}}
	local := "localhost:" + strconv.Itoa(port)
	target := &url.URL{Scheme: "http", Host: addr}
	s.proxy = &httputil.ReverseProxy{
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(target)
			p.Out.Host = local
			s.mu.Lock()
			link := s.public
			s.mu.Unlock()
			if link != "" {
				p.Out.Header.Set("X-Forwarded-Host", strings.TrimPrefix(link, "https://"))
				p.Out.Header.Set("X-Forwarded-Proto", "https")
				if p.In.Header.Get("Origin") == link {
					p.Out.Header.Set("Origin", "http://"+local)
				}
			}
			if o.Review && strings.Contains(p.In.Header.Get("Accept"), "text/html") {
				p.Out.Header.Set("Accept-Encoding", "identity")
				p.Out.Header.Del("If-None-Match")
				p.Out.Header.Del("If-Modified-Since")
			}
		},
		ModifyResponse: func(res *http.Response) error {
			if u, err := url.Parse(res.Header.Get("Location")); err == nil && u.Scheme == "http" && (u.Host == local || u.Host == addr) {
				s.mu.Lock()
				link := s.public
				s.mu.Unlock()
				if link != "" {
					res.Header.Set("Location", link+u.RequestURI())
					if u.Fragment != "" {
						res.Header.Set("Location", link+u.RequestURI()+"#"+u.EscapedFragment())
					}
				}
			}
			if o.Review {
				return inject(res)
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) { http.Error(w, "Local app unavailable", 502) },
	}
	return s
}

// Preserve streaming for non-HTML responses, large pages and upgrades.
func inject(res *http.Response) error {
	const limit = 8 << 20
	kind, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if res.StatusCode != 200 || res.Request.Method != "GET" || kind != "text/html" || res.Header.Get("Content-Encoding") != "" || res.ContentLength > limit || res.Header.Get("Content-Disposition") != "" {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return err
	}
	if len(data) > limit {
		res.Body = struct {
			io.Reader
			io.Closer
		}{io.MultiReader(bytes.NewReader(data), res.Body), res.Body}
		return nil
	}
	res.Body.Close()
	script := []byte(`<script defer src="/.sharelocal/review.js"></script>`)
	at := len(data)
	for i := len(data) - 7; i >= 0; i-- {
		if data[i] == '<' && bytes.EqualFold(data[i:i+7], []byte("</body>")) {
			at = i
			break
		}
	}

	res.Body = io.NopCloser(io.MultiReader(bytes.NewReader(data[:at]), bytes.NewReader(script), bytes.NewReader(data[at:])))
	res.ContentLength = int64(len(data) + len(script))
	res.Header.Set("Content-Length", strconv.FormatInt(res.ContentLength, 10))
	for _, name := range []string{"ETag", "Last-Modified", "Content-MD5", "Accept-Ranges", "Digest"} {
		res.Header.Del(name)
	}
	res.Header.Set("Cache-Control", "no-store")
	return nil
}

type recorder struct {
	http.ResponseWriter
	status int
}

func (w *recorder) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *recorder) WriteHeader(status int) {
	if status >= 200 || status == 101 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}
func (w *recorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	c, rw, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err == nil {
		w.status = 101
	}
	return c, rw, err
}

func (s *Session) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == "CONNECT" || r.URL.IsAbs() || !strings.HasPrefix(r.URL.Path, "/") {
		http.Error(w, "invalid request", 400)
		return
	}
	if s.Password != "" {
		w.Header().Set("Cache-Control", "private, no-store")
		user, pass, ok := r.BasicAuth()
		if !ok || user != "sharelocal" || subtle.ConstantTimeCompare([]byte(pass), []byte(s.Password)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="ShareLocal", charset="UTF-8"`)
			http.Error(w, "Password required", 401)
			return
		}
		r.Header.Del("Authorization")
	}
	cookie, _ := r.Cookie(visitorCookie)
	if cookie != nil {
		cookies := r.Cookies()
		r.Header.Del("Cookie")
		for _, c := range cookies {
			if c.Name != visitorCookie {
				r.AddCookie(c)
			}
		}
	}
	if s.Review && strings.HasPrefix(r.URL.Path, prefix) {
		s.review(w, r, cookie)
		return
	}
	if r.Method == "GET" && (r.Header.Get("Sec-Fetch-Dest") == "document" || strings.Contains(r.Header.Get("Accept"), "text/html")) {
		s.visit(w, cookie, time.Now())
	}
	if !s.Inspect {
		s.proxy.ServeHTTP(w, r)
		return
	}
	start := time.Now()
	rec := &recorder{w, 200}
	s.proxy.ServeHTTP(rec, r)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Requests = keep(s.state.Requests, Request{start, clip(r.Method, 32), clip(r.URL.EscapedPath(), 512), rec.status, time.Since(start).Milliseconds()})
}

func keep[T any](entries []T, entry T) []T {
	if len(entries) == 100 {
		copy(entries, entries[1:])
		entries = entries[:99]
	}
	return append(entries, entry)
}
func clip(text string, n int) string {
	if len(text) > n {
		return text[:n]
	}
	return text
}

func (s *Session) count(now time.Time) {
	for k, last := range s.active {
		if now.Sub(last) >= time.Minute {
			delete(s.active, k)
		}
	}
	if len(s.active) != s.state.Visitors {
		s.state.Visitors = len(s.active)
		fmt.Fprintf(s.Log, "Active visitors (last 60s): %d\n", s.state.Visitors)
	}
}
func (s *Session) visit(w http.ResponseWriter, c *http.Cookie, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c != nil {
		if _, ok := s.active[c.Value]; ok {
			s.active[c.Value] = now
			return
		}
	}
	if len(s.active) >= 4096 {
		return
	}
	id := ID()
	http.SetCookie(w, &http.Cookie{Name: visitorCookie, Value: id, Secure: true, HttpOnly: true, Path: "/", SameSite: http.SameSiteLaxMode})
	s.active[id] = now
	s.count(now)
}
func (s *Session) review(w http.ResponseWriter, r *http.Request, c *http.Cookie) {
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Path == prefix+"review.js" && r.Method == "GET" {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(reviewJS)
		return
	}
	if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		http.Error(w, "invalid review request", 400)
		return
	}
	if r.URL.Path == prefix+"visit" {
		s.visit(w, c, time.Now())
		w.WriteHeader(204)
		return
	}
	if r.URL.Path != prefix+"notes" {
		http.NotFound(w, r)
		return
	}
	var note Note
	body := http.MaxBytesReader(w, r.Body, 8192)
	if json.NewDecoder(body).Decode(&note) != nil || strings.TrimSpace(note.Text) == "" || len(note.Text) > 2000 || len(note.Element) > 120 || !strings.HasPrefix(note.Path, "/") || len(note.Path) > 1024 || strings.ContainsAny(note.Path, "?#") || note.Width < 1 || note.Width > 50000 || note.Height < 1 || note.Height > 50000 || note.X < 0 || note.Y < 0 || note.X > note.Width || note.Y > note.Height {
		http.Error(w, "invalid feedback", 400)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Notes = keep(s.state.Notes, note)
	fmt.Fprintf(s.Log, "Feedback %q · %dx%d at (%d,%d) · %q: %q\n", note.Path, note.Width, note.Height, note.X, note.Y, note.Element, note.Text)
	w.WriteHeader(204)
}

func (s *Session) dashboard(host, key string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || r.Method != "GET" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		switch r.URL.Path {
		case "/" + key + "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(dashboard)
		case "/" + key + "/data":
			w.Header().Set("Content-Type", "application/json")
			s.mu.Lock()
			snapshot := s.state
			snapshot.Requests = append([]Request(nil), snapshot.Requests...)
			snapshot.Notes = append([]Note(nil), snapshot.Notes...)
			s.mu.Unlock()
			json.NewEncoder(w).Encode(snapshot)
		default:
			http.NotFound(w, r)
		}
	})
}

func serve(ctx context.Context, l net.Listener, h http.Handler) {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 90 * time.Second, BaseContext: func(net.Listener) context.Context { return ctx }}
	context.AfterFunc(ctx, func() { srv.Close() })
	go srv.Serve(l)
}
func (s *Session) Start(ctx context.Context) (*net.TCPAddr, string, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, "", err
	}
	var dashboardURL string
	if s.Inspect || s.Review {
		local, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			listener.Close()
			return nil, "", err
		}
		host, key := local.Addr().String(), ID()
		serve(ctx, local, s.dashboard(host, key))
		dashboardURL = "http://" + host + "/" + key + "/"
	}
	serve(ctx, listener, s)
	go func() {
		tick := time.NewTicker(5 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-tick.C:
				s.mu.Lock()
				s.count(now)
				s.mu.Unlock()
			}
		}
	}()
	return listener.Addr().(*net.TCPAddr), dashboardURL, nil
}

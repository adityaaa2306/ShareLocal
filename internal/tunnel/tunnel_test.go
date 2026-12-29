package tunnel

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/adityaaa2306/ShareLocal/internal/session"
)

func TestShare(t *testing.T) {
	t.Run("direct", func(t *testing.T) { testShare(t, false) })
	t.Run("review and inspect", func(t *testing.T) { testShare(t, true) })
}

func testShare(t *testing.T, withProxy bool) {
	var version atomic.Int32
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ws" {
			c, rw, err := http.NewResponseController(w).Hijack()
			if err != nil {
				t.Error(err)
				return
			}
			defer c.Close()
			fmt.Fprint(rw, "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Accept: s3pPLMBiTxaQ9kYGzzhZRbK+xOo=\r\n\r\n")
			rw.Flush()
			io.CopyN(c, rw, 4)
			return
		}
		body, _ := io.ReadAll(r.Body)
		fmt.Fprintf(w, "%d %s %s %s %s %s", version.Load(), r.Method, r.RequestURI, body, r.Host, r.Header.Get("X-Forwarded-Proto"))
	}))
	defer app.Close()
	port := app.Listener.Addr().(*net.TCPAddr).Port
	relay := NewRelay("example.com", "secret")
	edge := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host == r.TLS.ServerName || r.Host == r.Context().Value(http.LocalAddrContextKey).(net.Addr).String() {
			r.Host = "relay.example.com"
		}
		relay.ServeHTTP(w, r)
	}))
	defer edge.Close()
	roots := x509.NewCertPool()
	roots.AddCert(edge.Certificate())
	cli := Client{Relay: edge.Listener.Addr().String(), TLS: &tls.Config{RootCAs: roots}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if c, err := cli.connect(ctx, controlPath+"?port=3000", ""); err == nil {
		c.Close()
		t.Fatal("missing token accepted")
	}
	cli.Token = "secret"
	if c, err := cli.connect(ctx, streamPath, "invalid"); err == nil {
		c.Close()
		t.Fatal("unknown ticket accepted")
	}
	ready := make(chan string, 1)
	done := make(chan error, 1)
	if withProxy {
		proxy := session.New(app.Listener.Addr().String(), port, session.Options{Review: true, Inspect: true})
		addr, _, err := proxy.Start(ctx)
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			done <- cli.ShareProxy(ctx, port, addr, func(link string) { proxy.SetLink(link); ready <- link })
		}()
	} else {
		go func() { done <- cli.Share(ctx, port, func(link string) { ready <- link }) }()
	}
	var host string
	select {
	case link := <-ready:
		host = strings.TrimPrefix(link, "https://")
		if !strings.HasSuffix(host, ".example.com") || host == "relay.example.com" {
			t.Fatal(link)
		}
	case err := <-done:
		t.Fatal(err)
	case <-time.After(10 * time.Second):
		t.Fatal("no link")
	}
	visitor := edge.Client()
	visitor.Timeout = 5 * time.Second
	visit := func() (int, string) {
		req, _ := http.NewRequest("POST", edge.URL+"/demo?x=1", strings.NewReader("hello"))
		req.Host = host
		res, err := visitor.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, string(data)
	}
	for i := 1; i <= 2; i++ {
		version.Store(int32(i))
		code, body := visit()
		if code != 200 || body != fmt.Sprintf("%d POST /demo?x=1 hello localhost:%d https", i, port) {
			t.Fatalf("visit: %d %q", code, body)
		}
	}

	// Exercise the bidirectional byte stream after a WebSocket handshake.
	ws, err := tls.Dial("tcp", cli.Relay, cli.TLS)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	ws.SetDeadline(time.Now().Add(5 * time.Second))
	fmt.Fprintf(ws, "GET /ws HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\nSec-WebSocket-Version: 13\r\n\r\n", host)
	br := bufio.NewReader(ws)
	resp, err := http.ReadResponse(br, nil)
	if err != nil || resp.StatusCode != 101 {
		t.Fatalf("upgrade: %v %v", resp, err)
	}
	io.WriteString(ws, "data")
	buf := make([]byte, 4)
	if _, err := io.ReadFull(br, buf); err != nil || string(buf) != "data" {
		t.Fatalf("echo: %q %v", buf, err)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("client did not disconnect")
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		if code, _ := visit(); code == 404 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("stale link remained live")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestInvalidPort(t *testing.T) {
	for _, n := range []int{-1, 0, 65536} {
		if _, err := Probe(context.Background(), n); err == nil {
			t.Fatal(n)
		}
	}
}

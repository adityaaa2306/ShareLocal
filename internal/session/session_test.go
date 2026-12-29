package session

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestReview(t *testing.T) {
	var log strings.Builder
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || strings.Contains(r.Header.Get("Cookie"), visitorCookie) || r.Host != "localhost:3000" {
			t.Errorf("leaked credentials or wrong host %v", r)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("ETag", "old")
		fmt.Fprint(w, "<body>Demo</body>")
	}))
	defer app.Close()
	s := New(app.Listener.Addr().String(), 3000, Options{Password: "example", Review: true, Inspect: true, Log: &log})
	get := func(pass, path, cookie string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Accept", "text/html")
		r.Header.Set("Cookie", cookie)
		r.SetBasicAuth("sharelocal", pass)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		return w
	}
	for _, path := range []string{"/", "/.sharelocal/review.js", "/.sharelocal/notes"} {
		if got := get("bad", path, ""); got.Code != 401 {
			t.Fatal(got.Code)
		}
	}
	result := get("example", "/cart?secret=123", "")
	if result.Code != 200 || !strings.Contains(result.Body.String(), "review.js") || result.Header().Get("ETag") != "" {
		t.Fatal(result)
	}
	c := result.Result().Cookies()[0]
	get("example", "/cart", c.Name+"="+c.Value)
	if s.state.Visitors != 1 || len(s.state.Requests) != 2 || s.state.Requests[0].Path != "/cart" {
		t.Fatal(s.state)
	}
	req := httptest.NewRequest("POST", "/.sharelocal/notes", strings.NewReader(`{"Path":"/cart","Element":"button#buy","Width":390,"Height":844,"X":7,"Y":3,"Text":"Align me\n\u001b"}`))
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("sharelocal", "example")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)
	if w.Code != 204 || len(s.state.Notes) != 1 || strings.Contains(log.String(), "\x1b") || !strings.Contains(log.String(), "390x844") {
		t.Fatal(log.String())
	}
	s.count(time.Now().Add(time.Minute))
	if s.state.Visitors != 0 {
		t.Fatal("stale visitors")
	}
}
func TestLocalOnly(t *testing.T) {
	s := New("127.0.0.1:1", 1, Options{Inspect: true})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	proxy, dash, err := s.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer http.DefaultClient.CloseIdleConnections()
	for _, item := range []struct {
		url, host string
		code      int
	}{{dash + "data", "", 200}, {dash, "evil.example", 404}, {"http://" + proxy.String() + "/.sharelocal/data", "", 502}} {
		r, _ := http.NewRequest("GET", item.url, nil)
		if item.host != "" {
			r.Host = item.host
		}
		resp, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != item.code {
			t.Fatal(resp.Status)
		}
	}
	cancel()
	until := time.Now().Add(2 * time.Second)
	for {
		c, err := net.DialTimeout("tcp", proxy.String(), 100*time.Millisecond)
		if err != nil {
			break
		}
		c.Close()
		if time.Now().After(until) {
			t.Fatal("listener still open")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
func TestDefaultUnmodified(t *testing.T) {
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "<body>Hello</body>") }))
	defer app.Close()
	s := New(app.Listener.Addr().String(), 3000, Options{})
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Body.String() != "<body>Hello</body>" || len(s.state.Requests) > 0 {
		t.Fatal(w.Body.String())
	}
}

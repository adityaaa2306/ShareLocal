package main

import (
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Only fixed event names leave the machine. Local markers never become identifiers.
func metricsEnabled() bool {
	for _, k := range []string{"SHARELOCAL_NO_ANALYTICS", "DO_NOT_TRACK", "HOMEBREW_NO_ANALYTICS", "CI", "SHARELOCAL_RELAY"} {
		if os.Getenv(k) != "" {
			return false
		}
	}
	return true
}
func report(event string) bool {
	c := http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := c.Post("https://sharelocal-xi.vercel.app/api/metrics?event="+event, "text/plain", nil)
	if err != nil {
		return false
	}
	res.Body.Close()
	return res.StatusCode == 204
}
func recordUsage(event string, send func(string) bool) {
	if !metricsEnabled() {
		return
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	dir = filepath.Join(dir, "sharelocal", "counts")
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	once := func(name string, value string) {
		p := filepath.Join(dir, name)
		if data, err := os.ReadFile(p); err == nil && string(data) == value {
			return
		}
		lock := p + ".lock"
		if os.Mkdir(lock, 0700) != nil {
			if info, e := os.Stat(lock); e == nil && time.Since(info.ModTime()) > time.Minute {
				os.Remove(lock)
			}
			return
		}
		defer os.Remove(lock)
		if data, _ := os.ReadFile(p); string(data) != value && send(name) {
			_ = os.WriteFile(p, []byte(value), 0600)
		}
	}
	if !send(event) {
		return
	}
	switch event {
	case "launch":
		once("first", "1")
	case "ready":
		once("firstLink", "1")
		once("active", time.Now().UTC().Format(time.DateOnly))
	}
}

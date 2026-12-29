package main

import "testing"

func TestPreviewLink(t *testing.T) {
	line := "INF |  https://morning-local-demo.trycloudflare.com   |"
	if got := previewLink(line); got != "https://morning-local-demo.trycloudflare.com" {
		t.Fatal(got)
	}
	for _, line := range []string{"https://www.cloudflare.com/terms", "https://api.trycloudflare.com", `failed to request tunnel: Post "https://api.trycloudflare.com/tunnel"`, "https://test.trycloudflare.com.other.com"} {
		if link := previewLink(line); link != "" {
			t.Errorf("unexpected share link %q", link)
		}
	}
}

package main

import "testing"

func TestPreviewLink(t *testing.T) {
	line := "INF |  https://morning-local-demo.trycloudflare.com   |"
	if got := quickURL.FindString(line); got != "https://morning-local-demo.trycloudflare.com" {
		t.Fatal(got)
	}
	if quickURL.MatchString("https://www.cloudflare.com/terms") {
		t.Fatal("matched an unrelated log line")
	}
}

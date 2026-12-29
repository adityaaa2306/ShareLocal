package main

import (
	"fmt"
	"testing"
)

func TestUsage(t *testing.T) {
	for _, k := range []string{"CI", "SHARELOCAL_RELAY", "DO_NOT_TRACK", "HOMEBREW_NO_ANALYTICS", "SHARELOCAL_NO_ANALYTICS"} {
		t.Setenv(k, "")
	}
	d := t.TempDir()
	t.Setenv("HOME", d)
	t.Setenv("XDG_CONFIG_HOME", d)
	var events []string
	send := func(s string) bool { events = append(events, s); return true }
	for i := 0; i < 2; i++ {
		recordUsage("launch", send)
		recordUsage("ready", send)
	}
	t.Setenv("SHARELOCAL_NO_ANALYTICS", "1")
	recordUsage("ready", send)
	if fmt.Sprint(events) != "[launch first ready firstLink active launch ready]" {
		t.Fatal(events)
	}
}

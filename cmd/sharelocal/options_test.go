package main

import (
	"io"
	"strings"
	"testing"
	"time"
)

func TestOptions(t *testing.T) {
	for _, args := range [][]string{{"--review", "--inspect", "--password", "--expires", "5m", "--no-copy", "3000"}, {"3000", "--expires=5m", "--review", "--inspect", "--password", "--no-copy"}} {
		o, err := parse(args, io.Discard)
		if err != nil || o.port != 3000 || !o.review || !o.inspect || !o.protect || !o.noCopy || o.lifetime != 5*time.Minute {
			t.Fatalf("%+v: %v", o, err)
		}
	}
	for _, args := range [][]string{{"--expires", "0s"}, {"--expires=-2m"}, {"--expires", "30"}, {"--password=secret"}, {"--review", "99999"}, {"3000", "8080"}} {
		if _, err := parse(args, io.Discard); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}
func TestChoose(t *testing.T) {
	for input, want := range map[string]int{"2\n": 5173, "3000\n": 3000, "\n": 0, "3\n": 0, "4000\n": 0} {
		port, err := choose([]int{3000, 5173}, strings.NewReader(input), io.Discard)
		if port != want || (err != nil) != (want == 0) {
			t.Fatalf("%s: %d %v", input, port, err)
		}
	}
}

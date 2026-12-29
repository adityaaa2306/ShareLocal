package main

import (
	"errors"
	"net"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestParsePort(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want int
	}{
		{nil, 0}, {[]string{"1"}, 1}, {[]string{"3000"}, 3000},
		{[]string{"0090"}, 90}, {[]string{"65535"}, 65535},
	} {
		got, err := parsePort(tc.args)
		if err != nil || got != tc.want {
			t.Errorf("parsePort(%q) = %d, %v; want %d", tc.args, got, err, tc.want)
		}
	}
	for _, args := range [][]string{{""}, {"0"}, {"-1"}, {"65536"}, {"99999999999999999999999"}, {"abc"}, {"3000.0"}, {" 80"}, {"3000", "8080"}} {
		if _, err := parsePort(args); err == nil {
			t.Errorf("accepted invalid arguments %q", args)
		}
	}
}

func TestDetectPortsConcurrent(t *testing.T) {
	ports := []int{3000, 3001, 5173, 5174, 8000, 8080, 4200, 5000}
	if !slices.Equal(devPorts, ports) {
		t.Fatalf("unexpected candidates: %v", devPorts)
	}
	want := make(map[string]bool)
	for _, port := range ports {
		for _, host := range []string{"127.0.0.1", "::1"} {
			want[net.JoinHostPort(host, strconv.Itoa(port))] = true
		}
	}
	started := make(chan string, len(want))
	release := make(chan struct{})
	defer func() {
		if release != nil {
			close(release)
		}
	}()
	dial := func(network, addr string, timeout time.Duration) (net.Conn, error) {
		if network != "tcp" || timeout != 100*time.Millisecond {
			t.Errorf("unexpected dial: %s %s", network, timeout)
		}
		started <- addr
		<-release
		switch addr {
		case "127.0.0.1:3000", "[::1]:3000", "[::1]:8080", "127.0.0.1:4200":
			a, b := net.Pipe()
			b.Close()
			return a, nil
		}
		return nil, errors.New("closed")
	}
	done := make(chan []int, 1)
	go func() { done <- detectPorts(devPorts, dial) }()
	// Every probe must be in flight before any of them can finish.
	deadline := time.After(3 * time.Second)
	for len(want) > 0 {
		select {
		case addr := <-started:
			if !want[addr] {
				t.Fatalf("unexpected probe %s", addr)
			}
			delete(want, addr)
		case <-deadline:
			t.Fatal("not all addresses were probed concurrently")
		}
	}
	close(release)
	got := <-done
	release = nil
	if !slices.Equal(got, []int{3000, 8080, 4200}) {
		t.Fatalf("unexpected active ports: %v", got)
	}
}

func TestDetectLoopback(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:0", "[::1]:0"} {
		t.Run(addr, func(t *testing.T) {
			ln, err := net.Listen("tcp", addr)
			if err != nil {
				if addr == "[::1]:0" {
					t.Skipf("IPv6 unavailable: %v", err)
				}
				t.Fatal(err)
			}
			defer ln.Close()
			port := ln.Addr().(*net.TCPAddr).Port
			if got := detectPorts([]int{port}, net.DialTimeout); !slices.Equal(got, []int{port}) {
				t.Fatalf("expected %d, got %v", port, got)
			}
		})
	}
}

func TestSelectPort(t *testing.T) {
	var stderr strings.Builder
	if _, err := selectPort(nil, &stderr); err == nil || !strings.Contains(err.Error(), "no running local server") {
		t.Fatalf("no listeners: %v", err)
	}
	if port, err := selectPort([]int{5173}, &stderr); err != nil || port != 5173 || !strings.Contains(stderr.String(), "5173") {
		t.Fatalf("one listener: %d %v %q", port, err, stderr.String())
	}
	if port, err := selectPort([]int{3000, 8080}, &stderr); port != 0 || err == nil ||
		!strings.Contains(err.Error(), "3000, 8080") || !strings.Contains(err.Error(), "sharelocal <port>") {
		t.Fatalf("multiple listeners: %d %v", port, err)
	}
}

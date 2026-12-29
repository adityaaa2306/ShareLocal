package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

const usage = "Usage: sharelocal [port]"

var devPorts = []int{3000, 3001, 5173, 5174, 8000, 8080, 4200, 5000}

// A zero port requests discovery. An explicit zero is invalid.
func parsePort(args []string) (int, error) {
	switch len(args) {
	case 0:
		return 0, nil
	case 1:
		n, err := strconv.ParseUint(args[0], 10, 16)
		if err != nil || n == 0 {
			return 0, errors.New("Expected a port between 1 and 65535")
		}
		return int(n), nil
	default:
		return 0, errors.New(usage)
	}
}

func detectPorts(ports []int, dial func(string, string, time.Duration) (net.Conn, error)) []int {
	hosts := [...]string{"127.0.0.1", "::1"}
	results := make(chan int, len(ports)*len(hosts))
	for _, port := range ports {
		for _, host := range hosts {
			go func() {
				addr := net.JoinHostPort(host, strconv.Itoa(port))
				conn, err := dial("tcp", addr, 100*time.Millisecond)
				if err != nil {
					results <- 0
					return
				}
				conn.Close()
				results <- port
			}()
		}
	}

	// Count dual-stack listeners once and report ports in a stable order.
	active := make(map[int]bool)
	for range len(ports) * len(hosts) {
		if port := <-results; port != 0 {
			active[port] = true
		}
	}
	var found []int
	for _, port := range ports {
		if active[port] {
			found = append(found, port)
		}
	}
	return found
}

func selectPort(ports []int, stderr io.Writer) (int, error) {
	switch len(ports) {
	case 0:
		return 0, errors.New("no running local server was found")
	case 1:
		fmt.Fprintf(stderr, "Detected local server on port %d\n", ports[0])
		return ports[0], nil
	default:
		var names []string
		for _, port := range ports {
			names = append(names, strconv.Itoa(port))
		}
		return 0, fmt.Errorf("multiple active ports: %s. Run sharelocal <port> to choose one", strings.Join(names, ", "))
	}
}

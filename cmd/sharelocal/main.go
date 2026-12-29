package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/adityaaa2306/ShareLocal/internal/tunnel"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] == "--help" || os.Args[1] == "-h" {
		fmt.Println("Usage: sharelocal <port>\nShare a local HTTP app over public HTTPS. Press Ctrl+C to stop.")
		if len(os.Args) != 2 {
			os.Exit(2)
		}
		return
	}
	port, err := strconv.Atoi(os.Args[1])
	if err != nil || port < 1 || port > 65535 {
		fmt.Fprintln(os.Stderr, "Expected a port between 1 and 65535")
		os.Exit(2)
	}
	relay := os.Getenv("SHARELOCAL_RELAY")
	if relay != "" && !strings.Contains(relay, ":") {
		relay = net.JoinHostPort(relay, "443")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	client := tunnel.Client{Relay: relay, Token: os.Getenv("SHARELOCAL_TOKEN")}
	ready := func(link string) {
		fmt.Println(link)
		fmt.Fprintf(os.Stderr, "Public access to http://localhost:%d • Press Ctrl+C to disconnect\n", port)
	}
	switch {
	case relay != "":
		err = client.Share(ctx, port, ready)
	case client.Token != "":
		err = fmt.Errorf("set SHARELOCAL_RELAY when using SHARELOCAL_TOKEN")
	default:
		err = preview(ctx, port, ready)
	}
	if ctx.Err() == nil && err != nil {
		fmt.Fprintln(os.Stderr, "sharelocal:", err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "Disconnected")
}

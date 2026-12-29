package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/adityaaa2306/ShareLocal/internal/qr"
	"github.com/adityaaa2306/ShareLocal/internal/tunnel"
)

func main() {
	args := os.Args[1:]
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Println(usage)
		fmt.Println("Omit the port to detect a local dev server. Scan the terminal QR code to open the link on your phone. Press Ctrl+C to stop sharing.")
		return
	}
	port, err := parsePort(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if port == 0 {
		port, err = selectPort(detectPorts(devPorts, net.DialTimeout), os.Stderr)
		if err != nil {
			fmt.Fprintln(os.Stderr, "sharelocal:", err)
			os.Exit(1)
		}
	}
	relay := os.Getenv("SHARELOCAL_RELAY")
	if relay != "" && !strings.Contains(relay, ":") {
		relay = net.JoinHostPort(relay, "443")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	client := tunnel.Client{Relay: relay, Token: os.Getenv("SHARELOCAL_TOKEN")}
	ready := func(link string) {
		// Keep stdout script-friendly and omit terminal graphics from redirected logs.
		if info, err := os.Stderr.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != "dumb" {
			if code, err := qr.Terminal(link); err == nil {
				fmt.Fprint(os.Stderr, code)
			} else {
				fmt.Fprintln(os.Stderr, "QR code unavailable:", err)
			}
		}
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

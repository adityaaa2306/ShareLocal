// Package tunnel connects the ShareLocal CLI and the HTTPS relay.
package tunnel

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	protocol = "sharelocal-v1"
	controlPath = "/v1/control"
	streamPath = "/v1/stream"
	handshake = 10 * time.Second
	heartbeat = 15 * time.Second
)

func nonce() string {
	var b [20]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}

// Preserve bytes that arrived in the same packet as the Upgrade headers.
type buffered struct {
	net.Conn
	reader *bufio.Reader
}

func (c *buffered) Read(b []byte) (int, error) { return c.reader.Read(b) }

func upgraded(h http.Header) bool {
	for _, item := range strings.Split(h.Get("Connection"), ",") {
		if strings.EqualFold(strings.TrimSpace(item), "upgrade") &&
			strings.EqualFold(h.Get("Upgrade"), protocol) {
			return true
		}
	}
	return false
}

func accept(w http.ResponseWriter) net.Conn {
	c, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		http.Error(w, "upgrade unavailable", http.StatusBadGateway)
		return nil
	}
	c.SetDeadline(time.Now().Add(handshake))
	_, err = fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: %s\r\n\r\n", protocol)
	if err != nil || rw.Flush() != nil {
		c.Close()
		return nil
	}
	c.SetDeadline(time.Time{})
	return &buffered{c, rw.Reader}
}

type Client struct {
	Relay string // HTTPS host:port
	Token string
	TLS *tls.Config
}

func (cli Client) connect(ctx context.Context, path, ticket string) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, handshake)
	defer cancel()
	d := tls.Dialer{Config: cli.TLS}
	c, err := d.DialContext(ctx, "tcp", cli.Relay)
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	req, err := http.NewRequest("GET", "https://"+cli.Relay+path, nil)
	if err != nil {
		c.Close()
		return nil, err
	}
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", protocol)
	if ticket != "" {
		req.Header.Set("Sharelocal-Ticket", ticket)
	}
	if cli.Token != "" {
		req.Header.Set("Authorization", "Bearer "+cli.Token)
	}
	if err := req.Write(c); err != nil {
		c.Close()
		return nil, err
	}
	br := bufio.NewReader(c)
	resp, err := http.ReadResponse(br, req)
	if err != nil {
		c.Close()
		return nil, err
	}
	if resp.StatusCode != 101 || !upgraded(resp.Header) {
		c.Close()
		return nil, fmt.Errorf("relay rejected upgrade (%s)", resp.Status)
	}
	if !stop() {
		c.Close()
		return nil, errors.New("relay handshake timed out")
	}
	return &buffered{c, br}, nil
}

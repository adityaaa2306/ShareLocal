package tunnel

import (
	"bufio"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Probe pins the tunnel to the loopback address that answered an HTTP request.
func Probe(ctx context.Context, port int) (string, error) {
	if port < 1 || port > 65535 {
		return "", errors.New("port must be between 1 and 65535")
	}
	for _, ip := range []string{"127.0.0.1", "::1"} {
		addr := net.JoinHostPort(ip, strconv.Itoa(port))
		tr := &http.Transport{DisableKeepAlives: true}
		probe, cancel := context.WithTimeout(ctx, 4*time.Second)
		req, _ := http.NewRequestWithContext(probe, "HEAD", "http://"+addr+"/", nil)
		req.Host = "localhost:" + strconv.Itoa(port)
		resp, err := tr.RoundTrip(req)
		if err == nil {
			resp.Body.Close()
			cancel()
			return addr, nil
		}
		cancel()
	}
	return "", fmt.Errorf("no HTTP app answered on localhost:%d; start your dev server first", port)
}

// Share blocks until the control connection closes or ctx is canceled.
func (cli Client) Share(ctx context.Context, port int, ready func(string)) error {
	addr, err := Probe(ctx, port)
	if err != nil {
		return err
	}
	return cli.share(ctx, port, addr, ready)
}

// ShareProxy connects the tunnel to a local session proxy while preserving
// the application's original port for Host and Origin rewriting at the relay.
func (cli Client) ShareProxy(ctx context.Context, port int, proxy *net.TCPAddr, ready func(string)) error {
	if proxy == nil || !proxy.IP.IsLoopback() {
		return errors.New("expected a loopback proxy")
	}
	return cli.share(ctx, port, proxy.String(), ready)
}

func (cli Client) share(ctx context.Context, port int, addr string, ready func(string)) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	c, err := cli.connect(ctx, controlPath+"?port="+strconv.Itoa(port), "")
	if err != nil {
		return err
	}
	defer c.Close()
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	scanner := bufio.NewScanner(c)
	scanner.Buffer(make([]byte, 512), 512)
	c.SetReadDeadline(time.Now().Add(handshake))
	if !scanner.Scan() {
		return errors.New("no link received from relay")
	}
	link, err := url.Parse(scanner.Text())
	if err != nil || link.Scheme != "https" || link.Hostname() == "" || link.User != nil || link.Path != "" || link.RawQuery != "" || link.Fragment != "" {
		return errors.New("invalid link from relay")
	}
	ready(link.String())
	slots := make(chan struct{}, 64)
	for {
		c.SetReadDeadline(time.Now().Add(3 * heartbeat))
		if !scanner.Scan() {
			return errors.New("relay disconnected")
		}
		msg := scanner.Text()
		if msg == "ping" {
			c.SetWriteDeadline(time.Now().Add(handshake))
			if _, err := io.WriteString(c, "pong\n"); err != nil {
				return err
			}
			continue
		}
		ticket, ok := strings.CutPrefix(msg, "open ")
		if _, err := hex.DecodeString(ticket); !ok || err != nil || len(ticket) != 40 {
			return errors.New("invalid stream request")
		}
		select {
		case slots <- struct{}{}:
			go func(id string) {
				defer func() { <-slots }()
				cli.bridge(ctx, addr, id)
			}(ticket)
		default:
			return errors.New("relay exceeded connection limit")
		}
	}
}

func (cli Client) bridge(ctx context.Context, addr, ticket string) {
	remote, err := cli.connect(ctx, streamPath, ticket)
	if err != nil {
		return
	}
	defer remote.Close()
	d := net.Dialer{Timeout: 5 * time.Second}
	local, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return
	}
	defer local.Close()
	done := make(chan struct{}, 2)
	pump := func(dst, src net.Conn) {
		io.Copy(dst, src)
		done <- struct{}{}
	}
	go pump(local, remote)
	go pump(remote, local)
	select {
	case <-done:
	case <-ctx.Done():
	}
}

package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
)

// Match a complete URL in cloudflared's success banner. Error messages can
// contain the provisioning API URL, which must never be advertised as a tunnel.
var quickURL = regexp.MustCompile(`(?:^|[|\s])(https://[a-z0-9-]+[.]trycloudflare[.]com)(?:[|\s]|$)`)

func previewLink(line string) string {
	m := quickURL.FindStringSubmatch(line)
	if len(m) < 2 || m[1] == "https://api.trycloudflare.com" {
		return ""
	}
	return m[1]
}

// During preview, use a temporary public hostname without relying on an
// unprovisioned ShareLocal domain. Never fall back from a configured relay.
func preview(ctx context.Context, port int, addr string, ready func(string)) error {
	path, err := exec.LookPath("cloudflared")
	if err != nil {
		return errors.New("preview requires cloudflared (brew install cloudflared) or set SHARELOCAL_RELAY")
	}
	fmt.Fprintln(os.Stderr, "Preview via Cloudflare Quick Tunnels")
	cmd := exec.CommandContext(ctx, path, "tunnel", "--no-autoupdate",
		"--http-host-header", fmt.Sprintf("localhost:%d", port), "--url", "http://"+addr)
	reader, writer := io.Pipe()
	cmd.Stdout, cmd.Stderr = writer, writer
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
		writer.Close()
	}()
	scan := bufio.NewScanner(reader)
	shown := false
	for scan.Scan() {
		line := scan.Text()
		if !shown {
			if link := previewLink(line); link != "" {
				shown = true
				ready(link)
			}
		}
		if os.Getenv("SHARELOCAL_DEBUG") == "1" {
			fmt.Fprintln(os.Stderr, line)
		}
	}
	reader.Close()
	if err := scan.Err(); err != nil {
		cmd.Process.Kill()
		<-done
		return err
	}
	if err := <-done; err != nil {
		return fmt.Errorf("preview stopped (%w); set SHARELOCAL_DEBUG=1 for details", err)
	}
	if !shown {
		return errors.New("cloudflared exited without a link")
	}
	return nil
}

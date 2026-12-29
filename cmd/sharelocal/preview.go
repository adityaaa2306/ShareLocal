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

	"github.com/adityaaa2306/ShareLocal/internal/tunnel"
)

var quickURL = regexp.MustCompile("https://[a-z0-9-]+[.]trycloudflare[.]com")

// During preview, use a temporary public hostname without relying on an
// unprovisioned ShareLocal domain. Never fall back from a configured relay.
func preview(ctx context.Context, port int, ready func(string)) error {
	addr, err := tunnel.Probe(ctx, port)
	if err != nil {
		return err
	}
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
			if link := quickURL.FindString(line); link != "" {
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

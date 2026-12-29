package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/adityaaa2306/ShareLocal/internal/qr"
	"github.com/adityaaa2306/ShareLocal/internal/session"
	"github.com/adityaaa2306/ShareLocal/internal/tunnel"
)

type options struct {
	port                             int
	review, inspect, protect, noCopy bool
	lifetime                         time.Duration
}

func parse(args []string, w io.Writer) (options, error) {
	var o options
	f := flag.NewFlagSet("sharelocal", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	f.BoolVar(&o.review, "review", false, "")
	f.BoolVar(&o.inspect, "inspect", false, "")
	f.BoolVar(&o.protect, "password", false, "")
	f.BoolVar(&o.noCopy, "no-copy", false, "")
	f.DurationVar(&o.lifetime, "expires", 0, "")
	// Accept a port before or after the options.
	if len(args) > 1 && !strings.HasPrefix(args[0], "-") {
		args = append(append([]string{}, args[1:]...), args[0])
	}
	if err := f.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(w, usage+`
Omit the port to detect a local server. Scan the QR code or share the copied URL.
  --review       Enable on-page feedback and local dashboard
  --inspect      Show recent request metadata on the local dashboard
  --password     Require user sharelocal and a generated password (or SHARELOCAL_PASSWORD)
  --expires 30m  Disconnect after a positive duration, starting when the link is ready
  --no-copy      Leave the clipboard unchanged
Anonymous usage counts: set SHARELOCAL_NO_ANALYTICS=1 to disable.
Press Ctrl+C to stop sharing.`)
		}
		return o, err
	}
	var invalid bool
	f.Visit(func(f *flag.Flag) {
		if f.Name == "expires" && o.lifetime <= 0 {
			invalid = true
		}
	})
	if invalid {
		return o, errors.New("--expires must be positive, e.g. 30m")
	}
	var err error
	o.port, err = parsePort(f.Args())
	return o, err
}

func interactive(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != "dumb"
}
func choose(ports []int, input io.Reader, out io.Writer) (int, error) {
	fmt.Fprintln(out, "Choose a running app:")
	for i, port := range ports {
		fmt.Fprintf(out, "  %d. http://localhost:%d\n", i+1, port)
	}
	fmt.Fprint(out, "Number or port (Enter cancels): ")
	line, _ := bufio.NewReader(input).ReadString('\n')
	value, err := strconv.Atoi(strings.TrimSpace(line))
	if err == nil {
		if value >= 1 && value <= len(ports) {
			return ports[value-1], nil
		}
		for _, port := range ports {
			if port == value {
				return port, nil
			}
		}
	}
	return 0, errors.New("no app selected; run sharelocal <port> to choose one")
}

func copyURL(ctx context.Context, link string) bool {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	tools := [][]string{{"wl-copy"}, {"xclip", "-selection", "clipboard"}, {"xsel", "--clipboard", "--input"}}
	switch runtime.GOOS {
	case "darwin":
		tools = [][]string{{"/usr/bin/pbcopy"}}
	case "windows":
		tools = [][]string{{"clip.exe"}}
	}
	for _, tool := range tools {
		cmd := exec.CommandContext(ctx, tool[0], tool[1:]...)
		cmd.Stdin = strings.NewReader(link)
		if cmd.Run() == nil {
			return true
		}
	}
	return false
}

func main() {
	o, err := parse(os.Args[1:], os.Stdout)
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := run(o); err != nil {
		fmt.Fprintln(os.Stderr, "sharelocal:", err)
		os.Exit(1)
	}
}
func run(o options) error {
	go recordUsage("launch", report)
	port := o.port
	terminal := interactive(os.Stderr)
	if port == 0 {
		ports := detectPorts(devPorts, net.DialTimeout)
		var err error
		if len(ports) > 1 && terminal && interactive(os.Stdin) {
			port, err = choose(ports, os.Stdin, os.Stderr)
		} else {
			port, err = selectPort(ports, os.Stderr)
		}
		if err != nil {
			return err
		}
	}
	relay := os.Getenv("SHARELOCAL_RELAY")
	if relay != "" && !strings.Contains(relay, ":") {
		relay = net.JoinHostPort(relay, "443")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	client := tunnel.Client{Relay: relay, Token: os.Getenv("SHARELOCAL_TOKEN")}
	if relay == "" && client.Token != "" {
		return errors.New("set SHARELOCAL_RELAY when using SHARELOCAL_TOKEN")
	}
	addr, err := tunnel.Probe(ctx, port)
	if err != nil {
		return err
	}
	opts := session.Options{Review: o.review, Inspect: o.inspect, Log: os.Stderr}
	if o.protect {
		opts.Password = os.Getenv("SHARELOCAL_PASSWORD")
		if opts.Password == "" {
			if !terminal {
				return errors.New("set SHARELOCAL_PASSWORD for non-interactive password protection")
			}
			opts.Password = session.ID()[:20]
			fmt.Fprintln(os.Stderr, "Username: sharelocal • Password:", opts.Password)
		} else if len(opts.Password) < 12 || strings.ContainsAny(opts.Password, "\r\n") {
			return errors.New("SHARELOCAL_PASSWORD must be at least 12 characters on one line")
		}
	}
	// Limit relay credentials and link passwords to this process.
	os.Unsetenv("SHARELOCAL_TOKEN")
	os.Unsetenv("SHARELOCAL_PASSWORD")
	s := session.New(addr, port, opts)
	local, dashboard, err := s.Start(ctx)
	if err != nil {
		return err
	}
	var timer *time.Timer
	ready := func(link string) {
		s.SetLink(link)
		go recordUsage("ready", report)
		if o.review {
			go recordUsage("review", report)
		}
		if o.lifetime > 0 {
			timer = time.AfterFunc(o.lifetime, func() { cancel(); fmt.Fprintln(os.Stderr, "Link expired") })
			fmt.Fprintln(os.Stderr, "Expires in", o.lifetime)
		}
		if terminal {
			if code, err := qr.Terminal(link); err == nil {
				fmt.Fprint(os.Stderr, code)
			} else {
				fmt.Fprintln(os.Stderr, "QR code unavailable:", err)
			}
		}
		fmt.Println(link)
		if dashboard != "" {
			fmt.Fprintln(os.Stderr, "Local dashboard:", dashboard)
		}
		fmt.Fprintf(os.Stderr, "Sharing http://localhost:%d • Press Ctrl+C to disconnect\n", port)
		if !o.noCopy && terminal && interactive(os.Stdout) && copyURL(ctx, link) {
			fmt.Fprintln(os.Stderr, "Link copied")
		}
	}
	if relay != "" {
		err = client.ShareProxy(ctx, port, local, ready)
	} else {
		err = preview(ctx, port, local.String(), ready)
	}
	if timer != nil {
		timer.Stop()
	}
	if ctx.Err() == nil && err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Disconnected")
	return nil
}

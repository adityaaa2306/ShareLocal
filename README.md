# ShareLocal

**Share your localhost with anyone, instantly.**

Run `sharelocal 3000` while your HTTP development server is running. Share the HTTPS link or scan the terminal QR code with your phone. Keep working, then press **Ctrl+C** to close the tunnel. Visitors need only a browser.

## Install the preview

Add this repository as a Homebrew tap once. The formula is not in Homebrew Core.

```sh
brew tap adityaaa2306/sharelocal https://github.com/adityaaa2306/ShareLocal.git
brew install sharelocal
```

With your app running in another terminal:

```sh
sharelocal 3000
```

The QR code is generated locally from the live HTTPS link. It appears automatically in an interactive terminal and expires with the tunnel. Anyone who scans it can access the shared app. Redirecting stderr hides the code, and stdout contains only the URL.

You can also run `sharelocal` without a port. It checks ports 3000, 3001, 5173, 5174, 8000, 8080, 4200 and 5000 on both IPv4 and IPv6 loopback. One active port is selected automatically. If several are active, choose one with `sharelocal <port>`. An explicit port skips discovery.

The preview uses [Cloudflare Quick Tunnels](https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/do-more-with-tunnels/trycloudflare/) via the bundled Homebrew dependency `cloudflared`. Expect a random **https://….trycloudflare.com** link. Cloudflare processes the traffic. No Cloudflare account is required. Quick Tunnels have service limits, including no server-sent events. If startup fails, try `SHARELOCAL_DEBUG=1 sharelocal 3000` and check for conflicting cloudflared configuration.

**Managed hosting is pending.** The native relay is included here. Use [the operator guide](deploy/README.md) for a domain you control. Once provisioned, set `SHARELOCAL_RELAY` to the trusted relay hostname in your shell profile. For example, with a relay at `relay.example.org`:

```sh
export SHARELOCAL_RELAY=relay.example.org
sharelocal 3000
```

The link will look like `https://99e5474a2c096471cad39f23.example.org`. A configured relay never falls back to Cloudflare. Both modes print the URL to stdout and status messages to stderr.

## Before sharing

- **Anyone with the link can reach the entire port**, including APIs, debug panels and state-changing routes. Use test data and application authentication. Never expose admin tools, secrets or a service you don't intend to make public.
- Use a trusted operator. HTTPS ends at the operator, who can see requests and send traffic to the selected local port.
- The CLI checks HTTP on IPv4 and IPv6 loopback. Local HTTPS-only servers are unsupported. Requests go to the live server. Refresh to see changes, or use your framework's live reload. Use relative URLs and same-origin WebSockets. Hardcoded localhost URLs point to the visitor's computer.
- Ctrl+C closes active connections. A network outage can take time to detect. Restarting creates a new URL.

## Build and test

Go 1.23 or newer. The Go code uses only the standard library. Running the default preview also requires `cloudflared` on PATH.

```sh
go vet ./...
go test -race ./...
go build -o sharelocal ./cmd/sharelocal
go build -o sharelocal-relay ./cmd/relay
```

The integration test starts a local app and TLS relay, checks authorization, forwards POST requests across live changes, exercises a WebSocket upgrade, then checks that a disconnected link returns 404. No public tunnel is opened by the tests.

**One command. One link. Zero deployment.**

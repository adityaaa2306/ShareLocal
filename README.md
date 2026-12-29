# ShareLocal

Share your localhost over HTTPS with one command. Automatic port detection, account-free previews and a self-hostable Go relay.

![Illustrated demo of sharelocal 3000, a QR code, a browser reflecting a local edit and Ctrl+C closing the link](docs/demo.gif)

*The demo uses an example URL. Your terminal prints a new link and QR code for each session.*

[Website](https://sharelocal-xi.vercel.app) · [Releases](https://github.com/adityaaa2306/ShareLocal/releases) · [Self-hosting](deploy/README.md) · [Contributing](CONTRIBUTING.md)

## Install once

```sh
brew tap adityaaa2306/sharelocal https://github.com/adityaaa2306/ShareLocal.git
brew install sharelocal
```

The formula installs `cloudflared` for Quick Tunnels. If you prefer a standalone binary, download a [release archive](https://github.com/adityaaa2306/ShareLocal/releases/latest), verify the build provenance using the release notes, and put `sharelocal` on PATH. Standalone users need [cloudflared](https://developers.cloudflare.com/tunnel/downloads/) for the default preview.

## Run to share

Start your local HTTP app, then open another terminal and run the following command with your port.

```sh
sharelocal 3000
```

Send the public HTTPS link or scan the QR code with your phone. Visitors just need a browser. Refresh to see edits or use your framework's live reload. Press **Ctrl+C** to disconnect.

Run `sharelocal` without arguments to check ports 3000, 3001, 5173, 5174, 8000, 8080, 4200 and 5000 on both IPv4 and IPv6 loopback. A single active port is selected automatically. If several respond, choose one with `sharelocal <port>`. An explicit port skips discovery.

The QR code is generated locally and appears when stderr is an interactive terminal. The URL alone goes to stdout.

## How it compares

| Tool | Example command | Setup for a temporary link |
| --- | --- | --- |
| ShareLocal | `sharelocal` | No account. Detects a single common dev port and shows a QR code. |
| [Cloudflare Quick Tunnels](https://developers.cloudflare.com/tunnel/get-started/quick-tunnels/) | `cloudflared tunnel --url http://localhost:3000` | No account. Pass the local URL directly to cloudflared. |
| [ngrok](https://ngrok.com/docs/getting-started/) | `ngrok http 3000` | Configure the agent with an account authtoken. |
| [LocalTunnel](https://github.com/localtunnel/localtunnel#readme) | `npx localtunnel --port 3000` | Use Node.js and npx to specify a port. |

ShareLocal uses Cloudflare Quick Tunnels by default. Expect a random `*.trycloudflare.com` URL. Cloudflare handles the traffic. These previews have service limits, including no server-sent events.

For your own domain, follow the [relay guide](deploy/README.md) and set `SHARELOCAL_RELAY` to the trusted relay hostname, such as `relay.example.org`. A configured relay never falls back to Cloudflare.

## Installation and troubleshooting

| Symptom | What to check |
| --- | --- |
| `brew: command not found` | [Install Homebrew](https://brew.sh/) and follow its shell setup instructions. Reopen your terminal. |
| Formula unavailable or ambiguous | Run the tap command above, then `brew update` and `brew install adityaaa2306/sharelocal/sharelocal`. |
| Installed but `sharelocal` is missing | Run `brew list --versions sharelocal`. Ensure `$(brew --prefix)/bin` is on PATH. For an older version run `brew upgrade sharelocal`. |
| Missing cloudflared or preview fails | Check `cloudflared --version`. Install it with `brew install cloudflared` if absent. Check for a conflicting cloudflared config and try `SHARELOCAL_DEBUG=1 sharelocal 3000`. Redact live URLs and secrets before sharing logs. |
| No server found | Check `curl -I http://localhost:3000` using your actual port. Start your app first and pass the port explicitly if it is outside the detection list. Local HTTPS-only servers are unsupported. |
| No QR code | Run in an interactive terminal with stderr attached and a terminal type other than `dumb`. |

## Before sharing

**Anyone with the link or QR code can reach the entire port**, including APIs, debug panels and state-changing routes. Use test data and application authentication. Never expose admin tools or secrets. HTTPS ends at the tunnel operator, so use a trusted provider.

Use relative paths and same-origin WebSockets. A hardcoded localhost URL points to the visitor's computer. Network outages can take time to detect.

## Development and license

See [CONTRIBUTING.md](CONTRIBUTING.md) for local builds, tests and pull requests. The Go code uses only the standard library.

ShareLocal is available under the [MIT License](LICENSE). The bundled Inter font retains its [SIL Open Font License](public/fonts/LICENSE.txt).

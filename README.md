# ShareLocal

**Your localhost. On anyone’s screen. One command.**

Share an HTTPS preview, scan a QR code on your phone or let a teammate click a page element and send feedback.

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

Start your local HTTP app. In another terminal, run

```sh
sharelocal
```

ShareLocal checks ports 3000, 3001, 5173, 5174, 8000, 8080, 4200 and 5000 on IPv4 and IPv6 loopback. One active port is selected automatically. If several are open, choose a number or port in the terminal. In scripts, multiple matches cause a nonzero exit. Use `sharelocal 3000` to skip discovery.

The terminal shows a QR code and copies the URL using an available clipboard helper such as pbcopy, wl-copy, xclip or xsel. Use `--no-copy` to leave the clipboard unchanged. Only the URL goes to stdout. Redirecting stderr hides the QR code. Press **Ctrl+C** to stop.

## Review an unfinished site

```sh
sharelocal --review
```

Send your teammate the public URL. They select **Leave feedback**, click an element, type a comment and send it. The terminal and local dashboard show the page path, element tag and optional ID, viewport size and click coordinates. For example, a reviewer can flag a button on `/cart` at 390 × 844 without having to explain which screen they used.

| Command | What it does |
| --- | --- |
| `sharelocal --review --inspect` | Collect notes and see completed requests, paths, HTTP status and duration in the local dashboard. |
| `sharelocal --password --expires 30m` | Require HTTP Basic authentication, then close the tunnel 30 minutes after the link is issued. |
| `sharelocal --review --password --expires 1h 5173` | Run a protected review on a specific port for one hour. |

Use username `sharelocal` and send the generated password separately. For unattended use, supply at least 12 characters in `SHARELOCAL_PASSWORD` together with `--password`. This mode consumes the Authorization header, so avoid it if your app needs that header.

- **Visitors** count browser sessions active in the last 60 seconds, using a temporary cookie on page visits. Visible review pages refresh the count every 20 seconds. This is an estimate, not a count of unique people.
- **Privacy**. The local-only dashboard keeps up to 100 notes and 100 requests in memory. The inspector omits query strings, headers and bodies. Paths, IDs and comments can still contain sensitive data. Closing the session clears the dashboard. Terminal output may remain in scrollback.
- **Compatibility**. Review mode injects a same-origin script into uncompressed HTML pages up to 8 MiB. Strict content security policies may block it. Review mode reserves `/.sharelocal/` and preserves the app's security policy.
- **VS Code**. Install the [VSIX from the latest release](https://github.com/adityaaa2306/ShareLocal/releases/latest) alongside the CLI, then choose **ShareLocal: Start Review** in the Command Palette. [Extension guide](vscode/README.md).

## How it compares

| Feature | ShareLocal | [ngrok Free](https://ngrok.com/docs/pricing-limits/free-plan-limits/) | [Cloudflare Quick Tunnels](https://developers.cloudflare.com/tunnel/get-started/quick-tunnels/) | [LocalToLink](https://localtolink.com/docs/) |
| --- | --- | --- | --- | --- |
| Account-free preview | Yes | No | Yes | Yes |
| Automatic port detection | Yes | — | — | Yes |
| HTTPS tunnel | Yes | Yes | Yes | Yes |
| Persistent free address | No | Yes | No | — |
| Terminal QR code | Yes | — | — | Yes |
| Self-hostable relay included | Yes | — | — | — |
| Request inspection | Metadata | Yes | — | — |
| Request replay | No | Yes | — | — |
| Click-to-comment reviews | Yes | — | — | — |

A dash means the reviewed documentation did not establish that capability. To create a Quick Tunnel directly, run `cloudflared tunnel --url http://localhost:3000`.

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

**Anyone with an unprotected link or QR code can reach the entire port**, including APIs, debug panels and state-changing routes. Use test data and application authentication. Never expose admin tools or secrets. HTTPS ends at the tunnel operator, so use a trusted provider.

Use relative paths and same-origin WebSockets. A hardcoded localhost URL points to the visitor's computer. Network outages can take time to detect.

## Development and license

See [CONTRIBUTING.md](CONTRIBUTING.md) for local builds, tests and pull requests. The Go code uses only the standard library.

ShareLocal is available under the [MIT License](LICENSE). The bundled Inter font retains its [SIL Open Font License](public/fonts/LICENSE.txt).

## Usage counts

The website records page loads, command copies, demo interactions and outbound GitHub clicks. It keeps the last visit date locally to estimate new and daily browsers. Do Not Track and Global Privacy Control disable these events.

Starting with v0.4.1, the tap reports Homebrew post-install runs (including upgrades). The CLI reports starts, issued links and review links. Local markers under the user configuration directory count first starts, first links and daily active profiles. Self-hosted relay sessions and CI skip CLI reporting. To disable counts before installation or use, export `SHARELOCAL_NO_ANALYTICS=1`. Nonempty `DO_NOT_TRACK` or `HOMEBREW_NO_ANALYTICS` also disables CLI counts.

Only fixed event names are sent to ShareLocal's Vercel endpoint. Vercel receives normal connection metadata such as IP address. The private counter store records dated events without IPs, user IDs, ports, preview URLs, comments, secrets or application traffic. Reports are best effort, unauthenticated and cannot establish exact people or individual conversion paths.

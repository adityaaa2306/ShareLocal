# Operating the native ShareLocal relay

These steps are for the service operator. Developers using an existing service do not need a domain or inbound ports.

## Single Linux host

Use a **dedicated domain** you control. Do not host sensitive sites or share parent-domain cookies with public tunnels. The examples use `sharelocal.dev` as the intended production domain. Substitute your own domain throughout if needed.

1. Provision a Linux host with a public IP, systemd, Go 1.23+ and Caddy 2. Allow inbound TCP 80 and 443. Keep port 8080 private. Point a wildcard DNS record `*.sharelocal.dev` at that IP. Ensure `relay.sharelocal.dev` resolves there too. Use DNS-only records so the custom Upgrade protocol reaches Caddy.
2. Issue a wildcard TLS certificate for `*.sharelocal.dev` via your DNS provider's ACME DNS-01 integration. Install the full chain and private key at the paths in [Caddyfile](Caddyfile), readable by Caddy. Automate renewal with a Caddy reload. Keep private keys and DNS credentials outside Git.
3. Create a root-owned `/etc/sharelocal.env` with mode 0600 containing `SHARELOCAL_DOMAIN=sharelocal.dev` and `SHARELOCAL_TOKEN=<random-secret>`. Generate the secret separately with `openssl rand -hex 32`. Use the same domain for Caddy by replacing the domain in the example Caddyfile or setting its service environment.
4. From the checkout, install the relay. The included unit runs as an unprivileged dynamic user.

```sh
go build -trimpath -o sharelocal-relay ./cmd/relay
sudo install -m 0755 sharelocal-relay /usr/local/bin/
sudo install -m 0644 deploy/sharelocal.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now sharelocal.service
```

5. Merge the [example site block](Caddyfile) into your Caddy configuration. Validate with `sudo caddy validate --config /etc/caddy/Caddyfile` and run `sudo systemctl reload caddy`. Caddy must forward the original Host and allow HTTP/1.1 Upgrade. The Go listener on 127.0.0.1 speaks cleartext only.
6. On a developer machine, set `SHARELOCAL_RELAY=relay.sharelocal.dev` and `SHARELOCAL_TOKEN` in the environment using your secret manager. Run `sharelocal 3000`, open the URL from a second network, confirm a local edit, then press Ctrl+C and verify a fresh GET returns 404.

## How it works

The CLI probes a loopback HTTP server and pins the answering address. It opens an outbound TLS connection to the relay with an HTTP/1.1 upgrade. The relay assigns a random 96-bit hostname. For each visitor request the relay sends a single-use 160-bit ticket down the control channel. The CLI makes another outbound TLS connection with that ticket, then bridges the stream to the pinned address. The relay uses Go's reverse proxy to stream HTTP and WebSocket traffic. Closing control removes the hostname and closes attached streams. No application build or upload occurs.

## Production boundary

This is a single-node implementation with in-memory routing. Restarting the relay disconnects sessions. A second instance would need routing that keeps control, stream and visitor connections together. There is a limit of 1,024 sessions and 48 concurrent requests per session. Protect the edge with connection limits, abuse prevention and monitoring. Avoid request logs containing credentials or link identifiers.

`SHARELOCAL_TOKEN` controls **tunnel creation**, not visitor access. Omitting it permits anonymous tunnel creation. Keep it enabled for a private pilot. Before offering anonymous public service, add per-source quotas, abuse reporting and takedown processes, and isolate tenant cookies using a dedicated suffix registered on the Public Suffix List. Do not ship a shared secret in the CLI.

After domain ownership, certificate renewal and the live tunnel are verified, a managed release can set the CLI's default relay to `relay.sharelocal.dev` and remove the preview dependency. Update the formula's pinned revision and version with each release. Homebrew Core distribution is a separate submission and review.

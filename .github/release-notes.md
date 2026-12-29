Share a local HTTP app over HTTPS. Run `sharelocal` to detect a single running dev server or `sharelocal 3000` to select one. Share the link or scan the terminal QR code. Ctrl+C disconnects the tunnel.

### Install once

```sh
brew tap adityaaa2306/sharelocal https://github.com/adityaaa2306/ShareLocal.git
brew install sharelocal
```

Homebrew installs cloudflared for account-free previews. Each standalone archive contains the CLI and the optional self-hosted relay. Standalone users need [cloudflared](https://developers.cloudflare.com/tunnel/downloads/) on PATH for previews. Anyone with the link can access the selected app.

### Verify your download

Use a current GitHub CLI. Replace the filename with your downloaded archive and keep the accompanying provenance.jsonl in the same directory.

```sh
gh attestation verify sharelocal-@VERSION@-darwin-arm64.tar.gz --repo adityaaa2306/ShareLocal --bundle provenance.jsonl --source-ref refs/tags/@VERSION@
```

The release includes SHA256SUMS for all four archives. The build workflow verifies GitHub's signed provenance before publishing. The macOS binaries are not Apple-notarized.

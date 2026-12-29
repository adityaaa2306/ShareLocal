# Contributing to ShareLocal

For a bug, [open an issue](https://github.com/adityaaa2306/ShareLocal/issues/new) with your OS, Go version, installation method, exact command and expected and observed behavior. Remove live URLs, QR codes, authorization headers and secrets from logs and images. Report security problems privately to the maintainer.

## Run locally

Fork the repository, clone your fork, then create a branch for one change. Use Go 1.23 or newer and keep the Go modules standard-library only.

```sh
git switch -c fix/short-description
go build -o sharelocal ./cmd/sharelocal
go build -o sharelocal-relay ./cmd/relay
./sharelocal --help
```

The tests use loopback servers and do not open a public tunnel. Manual Quick Tunnel tests require cloudflared on PATH. Use a throwaway HTTP site with no secrets. Check the link, change the site, refresh the visitor browser and stop the CLI with Ctrl+C. Never include the live URL in a PR.

## Before opening a pull request

- Add a regression test for behavior changes. Format changed Go files with `gofmt -w`.
- Run the checks below from the repository root. Race detection requires a supported platform and a C toolchain.
- For site changes, run `python3 -m http.server 9000 --bind 127.0.0.1 --directory public`. Check both copy buttons at localhost:9000 on mobile and desktop layouts.
- Describe the problem, the change and the tests you ran. Include screenshots for visual changes and update the README for command changes.

```sh
go vet ./...
go test -race -timeout 90s ./...
go build ./...
```

By contributing, you agree to license your contribution under the [MIT license](LICENSE). Keep third-party asset notices intact.

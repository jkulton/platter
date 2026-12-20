![Platter](./platter.png)

# Platter

[![Go Report Card](https://goreportcard.com/badge/github.com/jkulton/platter)](https://goreportcard.com/report/github.com/jkulton/platter)

Create a file server from a directory, fast.

Platter is a simple wrapper around the Go standard library [`net/http` `FileServer`](https://golang.org/pkg/net/http/#FileServer).

## Install

Before installing please have Go installed and `$GOPATH/bin` in your `$PATH`. ([More info here](https://golang.org/doc/install#install))

```sh
go install github.com/jkulton/platter/cmd/platter@latest
```

## Usage

```sh
platter
```

Once you've installed, just run `platter` to serve the files in your current directory over HTTP.

By default Platter only listens on `127.0.0.1`, so the files are reachable from your own machine only. Pass `-a 0.0.0.0` to serve them to your network.

## Options/Flags

(all options are as their name implies optional)

| Flag | Default | Description |
|------|---------|-------------|
| `-p 8080` | `8000`  | Port to bind to |
| `-d ./files` | `.` | Local directory of files to serve |
| `-a 192.168.1.2` | `127.0.0.1` | Address to serve on (`0.0.0.0` serves to your network) |
| `-auth username:password` | No default | `user:pass` formatted authorization (for HTTP basic auth). Can also be set with the `PLATTER_AUTH` environment variable, which keeps it out of your shell history and the process list |
| `-hidden` | Off | Serve dotfiles and dot-directories such as `.git` and `.env`, which are hidden by default |
| `-cert cert.pem -key key.pem` | No default | Serve over HTTPS using this PEM certificate and private key. Both must be given together |

## HTTPS

Pass a certificate and key to serve over HTTPS instead of HTTP:

```sh
platter -cert cert.pem -key key.pem
```

For local use you can make a self-signed certificate with `openssl`:

```sh
openssl req -x509 -newkey rsa:2048 -nodes -days 365 \
  -keyout key.pem -out cert.pem \
  -subj "/CN=localhost" -addext "subjectAltName=DNS:localhost,IP:127.0.0.1"
```

Browsers will warn that a self-signed certificate isn't trusted. [mkcert](https://github.com/FiloSottile/mkcert) makes certificates your own machine trusts.

## Security notes

- Basic auth sends credentials unencrypted over plain HTTP, where anyone on the same network can read them. Use `-cert` and `-key` to serve over HTTPS when using `-auth`.
- Symbolic links inside the served directory are followed, even when they point outside it.

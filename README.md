# openresourcebuild
openresourcebuild - Store, orchestrate, automate

## Running

```sh
go run ./cmd/openresourcebuild
```

Requires cgo and PAM development headers (see `internal/pkg/pam`'s doc
for platform-specific packages) and a PAM service file matching
`OPENRESOURCEBUILD_PAM_SERVICE` under `/etc/pam.d/`.

Configuration is via environment variables (see `config/config.go`):

| Variable | Default | Purpose |
|---|---|---|
| `OPENRESOURCEBUILD_LISTEN_ADDR` | `:8080` | Address the HTTP server binds to |
| `OPENRESOURCEBUILD_PAM_SERVICE` | `openresourcebuild` | PAM service name to authenticate against |
| `OPENRESOURCEBUILD_COOKIE_SECRET` | *(ephemeral)* | Base64 32-byte key encrypting session cookies; set this in production so sessions survive a restart |

## Testing

```sh
go test ./...
```

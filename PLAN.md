# share_box — Plan

Read-only, internet-facing file sharing from a Synology NAS. Security is the primary goal.

## Decisions

- **Access**: per-share secret links (`/s/<token>`), optional expiry, revocable. No accounts.
- **Ingress**: DSM reverse proxy terminates TLS (Let's Encrypt); container listens on HTTP at `127.0.0.1` only.
- **Stack**: Go, stdlib only (+ `golang.org/x/image` for webp if needed), static binary, distroless image.
- **Features (v1)**: listing, download, image preview, video streaming (Range), thumbnails, folder-as-ZIP.
- **Frontend**: vanilla HTML/CSS/JS, embedded via `go:embed`, no CDN, no framework, no inline scripts.

## Architecture

- Single binary `sharebox`, two modes:
  - `sharebox serve` — HTTP server.
  - `sharebox share add|list|revoke` — manages `shares.json` (run as one-off container).
- Server mounts:
  - `/data` — NAS folder, **read-only**.
  - `/config/shares.json` — **read-only**; reloaded on file change.
  - `/cache` — tmpfs (size-capped) for thumbnails. Only writable path.
- Share record: `id`, `name`, `path` (relative to `/data`), `token_sha256`, `created_at`, `expires_at`, `allow_zip`.
  - Plain token is printed once by the CLI, never stored.

## HTTP API

- `GET /s/{token}/` — app shell (static HTML).
- `GET /api/s/{token}/list?path=` — JSON directory listing.
- `GET /api/s/{token}/file?path=[&dl=1]` — file via `http.ServeContent` (Range support).
- `GET /api/s/{token}/thumb?path=` — JPEG thumbnail.
- `GET /api/s/{token}/zip?path=` — streamed ZIP (store, no compression).
- `GET /healthz`.
- Everything else → 404. Invalid / expired / revoked token → identical 404 (no oracle).

## Security controls

### Filesystem
- All access via `os.Root` opened at the share's directory → traversal and symlink escape blocked by the runtime.
- Additional path validation: reject `..`, absolute paths, NUL, non-UTF-8, backslashes.
- Hide: dotfiles, `@eaDir`, `#recycle`, `#snapshot`, `@tmp` (Synology metadata).
- Only regular files and directories are served; no device files, FIFOs, sockets.

### Tokens
- 256-bit random, base64url. Compare via SHA-256 lookup + `subtle.ConstantTimeCompare`.
- Logs record share `id` only, never the token.
- Rate-limit failed lookups per client IP (trust `X-Forwarded-For` only from the configured proxy IP).

### Response hardening
- Headers on all responses:
  - `Content-Security-Policy: default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; media-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'`
  - `Referrer-Policy: no-referrer` (keeps token out of Referer)
  - `X-Content-Type-Options: nosniff`, `X-Robots-Tag: noindex, nofollow`
  - `Cache-Control: private, no-store` (except static assets)
  - `Cross-Origin-Opener-Policy` / `Cross-Origin-Resource-Policy: same-origin`
- Inline preview only for an allowlist of MIME types (jpeg, png, gif, webp, mp4, webm). Everything else forced `Content-Disposition: attachment` + `application/octet-stream`.
  - HTML, SVG, XML, PDF never rendered inline (XSS vectors).
- Filenames in `Content-Disposition` encoded per RFC 6266/5987.

### Resource limits
- Server timeouts: `ReadHeaderTimeout`, `IdleTimeout`, `MaxHeaderBytes`; only GET/HEAD accepted.
- Thumbnails: `DecodeConfig` first, reject > N megapixels or > M MB; global concurrency semaphore; per-decode timeout; cache keyed by path+mtime+size.
  - No ffmpeg / video thumbnails (avoids a large native parser surface).
- ZIP: per-share toggle, max total bytes and file count, concurrency limit; skips hidden/special files.
- Listing: cap entries per directory.

### Container
- Multi-stage build → `gcr.io/distroless/static:nonroot`, base pinned by digest. No shell, no package manager.
- Compose settings:
  - `read_only: true`, `cap_drop: [ALL]`, `security_opt: [no-new-privileges:true]`
  - `user: <UID of dedicated DSM user>` with read-only permission on the shared folder (defence in depth with `:ro`).
  - `mem_limit`, `cpus`, `pids_limit`, tmpfs for `/cache`.
  - Port bound to `127.0.0.1:8080` only.

### Supply chain / CI (GitHub Actions)
- `go vet`, `staticcheck`, `govulncheck`, `go test -race`, fuzz tests on path validation.
- Image scan (Trivy), SBOM, reproducible build flags (`-trimpath`, `CGO_ENABLED=0`).

## Deployment guide (README)
- Create a DSM user `sharebox` with read-only access to the target folder; note UID/GID.
- `docker compose up -d` in Container Manager.
- DSM → Login Portal → Reverse Proxy: `https://share.example.com` → `http://127.0.0.1:8080`; enable HSTS; Let's Encrypt cert.
- Optional: disable reverse-proxy access logs (they contain tokens), enable DSM auto-block.
- Create a share: `docker run --rm -v ./config:/config -v /volume1/share:/data:ro sharebox share add --path clients/acme --expires 14d`.

## Milestones (→ GitHub issues)
1. Skeleton: Go module, `serve` cmd, config, slog, healthz, security headers middleware, Dockerfile, compose.
2. Shares: `shares.json` model, CLI `add/list/revoke`, token hashing, hot reload, rate limiting.
3. Safe FS layer: `os.Root` wrapper, path validation, hidden-file filtering + fuzz tests.
4. Listing + download API (Range, Content-Disposition, MIME allowlist).
5. Frontend: listing UI, breadcrumbs, download, image lightbox, video player.
6. Thumbnails with limits + tmpfs cache.
7. Folder ZIP streaming with limits.
8. CI: lint, vuln scan, tests, image build + Trivy.
9. README: Synology deployment + hardening guide.

## Out of scope (v1)
- Uploads, accounts, admin web UI, search, video transcoding.

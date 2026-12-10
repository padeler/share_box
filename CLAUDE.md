# share_box

Read-only, internet-facing file sharing from a Synology NAS via secret per-share links. **Security is the primary goal.**

## Stack

- Go (stdlib only), static binary, `CGO_ENABLED=0`.
- Image: distroless `static-debian13:nonroot`, base images pinned by digest.
- Deployed with docker compose behind the DSM reverse proxy (TLS there; container on loopback HTTP).
- Frontend (planned): vanilla HTML/CSS/JS via `go:embed`, strict CSP, no inline code.

## Layout

- `cmd/sharebox/` — entrypoint; subcommands `serve`, `healthcheck`.
- `internal/config/` — env config (`SHAREBOX_*`); refuses a writable data dir.
- `internal/server/` — routes, middleware (security headers, GET/HEAD only, panic recovery, access log by route pattern).
- `Dockerfile`, `docker-compose.yml`, `.env.example` — hardened container setup.

## Pointers

- `PLAN.md` — design, security controls, milestones.
- GitHub issues #1–#9 — one per milestone.
- No local Go toolchain; test via `docker run --rm -v "$PWD":/src -w /src golang:1-alpine go test ./...`.

## Invariants

- Never log raw URLs or tokens (log `r.Pattern`).
- `/data` must stay read-only; server needs no writable paths except future `/cache` tmpfs.
- Unknown/invalid → 404; only GET/HEAD.

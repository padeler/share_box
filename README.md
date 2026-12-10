# share_box

Hardened, read-only file sharing for a Synology NAS, via secret per-share links.

> Work in progress — see `PLAN.md` and the GitHub issues. Full Synology deployment guide: issue #9.

## Configuration

| Env var | Default | Notes |
|---|---|---|
| `SHAREBOX_LISTEN` | `:8080` | host:port inside the container |
| `SHAREBOX_DATA_DIR` | `/data` | must be read-only, else startup fails |
| `SHAREBOX_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |

Compose variables (`.env`, see `.env.example`): `SHAREBOX_UID`, `SHAREBOX_GID`, `SHAREBOX_DATA`, `SHAREBOX_PORT`.

## Run

```sh
cp .env.example .env   # edit values
docker compose up -d --build
curl http://127.0.0.1:8080/healthz
```

## Test

```sh
docker run --rm -v "$PWD":/src -w /src golang:1-alpine sh -c 'go vet ./... && go test ./...'
```

# Activate

a KMS activation server for Windows and Office volume licences, with its web interface built in.

[![Test](https://github.com/goactivate/activate/actions/workflows/test.yml/badge.svg?branch=develop)](https://github.com/goactivate/activate/actions/workflows/test.yml)
[![Docker Pulls](https://img.shields.io/docker/pulls/goactivate/activate)](https://hub.docker.com/r/goactivate/activate)

One static binary.
It keeps its state in a single SQLite file, so it needs no configuration and
nothing else installed.

## Install

### Docker

```bash
docker run -d --name activate -p 1688:1688 -p 8080:8080 -v activate-data:/data goactivate/activate:latest
```

### Binary

Download an archive for your platform from the
[releases page](https://github.com/goactivate/activate/releases), verify it against `sha256sums.txt`,
and run `./activate`. Each archive includes a hardened systemd unit and an
annotated `.env.example`.

Then open <http://localhost:8080/health>.

## Configuration

Everything is read from the environment, or from a `.env` file in the working
directory. [`.env.example`](.env.example) lists every variable with its default.

| Variable | Default | Purpose |
|---|---|---|
| `KMS_ADDR` | `:1688` | Where machines ask for activation: port 1688 on every interface |
| `ADDR` | `:8080` | Listen address: port 8080 on every interface |
| `TZ` | `UTC` | Time zone the server's times are given in |
| `APP_ENV` | `development` | `development` or `production` |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `LOG_FORMAT` | `text` | `text` or `json` |
| `DB_NAME` | `activate.db` | Path to the SQLite database file |
| `METRICS_TOKEN` | *(empty)* | Bearer token required on `/metrics` |

## Endpoints

| Path | Purpose |
|---|---|
| `/health` | Health check (no credential, never cached) |
| `/metrics` | Prometheus metrics |

## Development

```bash
make build      # build the binary
make run        # run from source
make test       # tests; need nothing installed
make check      # everything CI runs
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for the branching model, commit rules
and release process.

## License

Apache-2.0. See [LICENSE](LICENSE).

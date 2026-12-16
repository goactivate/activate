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

## Asking it as a machine does

`activate ask` asks a KMS server for activation the way Windows does, and says
what it answered, from any machine, Windows or not. Nothing on the machine it
runs on changes. It is how to check that a KMS server, this one or another,
answers.

```console
$ activate ask kms.lan
kms.lan:1688 answered Windows 10/11 Pro, v6, in 1ms
  Machine        DESKTOP-01, 7c2d1e4a-…
  Host ePID      03612-00206-…
  Client count   50, and it needs 25
  Renew every    10080 minutes
  Retry every    120 minutes
  Hardware ID    364F463A8863D35F
```

It exits 0 when the answer is one a machine would accept, and 1 otherwise.
`activate ask -h` lists its flags: the product, the version of the protocol,
the machine's name and ID, and how far off its clock is.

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

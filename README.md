# Activate

a KMS activation server for Windows and Office volume licences, with its web interface built in.

[![Test](https://github.com/goactivate/activate/actions/workflows/test.yml/badge.svg?branch=develop)](https://github.com/goactivate/activate/actions/workflows/test.yml)
[![Docker Pulls](https://img.shields.io/docker/pulls/goactivate/activate)](https://hub.docker.com/r/goactivate/activate)

One static binary. Machines ask it for activation on port 1688, and people
use its web interface on port 8080: the machines it has activated, each
request they made, the products and keys it knows, and how to point a machine
at it. It keeps its state in a single SQLite file, so it needs no
configuration and nothing else installed.

The web interface has no sign-in. Anyone who can reach port 8080 can change
what Activate tells machines and forget the ones it knows, so run it on a
network you trust.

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

Then open <http://localhost:8080>, and follow **Connect** to point a machine at
it.

## The web interface

| Page | What it is for |
|---|---|
| Overview | Whether Activate is answering and where, today's requests, and what needs a look: a machine whose clock is off, machines gone quiet, connections that were not KMS |
| Machines | Every machine that has asked, with its products, when it was last seen and when its activation runs out. A note on each, and forgetting the ones that are gone |
| Activity | Every request, as it comes in, and what Activate answered |
| Products | Every Windows and Office edition Activate activates, with its public client key |
| Connect | One PowerShell command that activates a machine, the same by hand, the DNS record that lets machines find Activate themselves, and what each activation error means |
| Settings | The address machines are told, the identity Activate gives, what it tells machines, how long it keeps requests, and backups |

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
| `DB_SLOW_QUERY_THRESHOLD` | `200ms` | A query slower than this is logged at warn, with its SQL; `0` turns it off |
| `METRICS_TOKEN` | *(empty)* | Bearer token required on `/metrics` |
| `TRUSTED_PROXIES` | *(empty)* | Comma-separated CIDRs of the proxies in front of port 8080, whose `X-Forwarded-For` gives a client's own address. Empty trusts none |
| `HSTS_ENABLED` | `false` | Sends `Strict-Transport-Security`, which browsers remember: turn it on only once TLS in front of Activate is staying |
| `SERVER_READ_HEADER_TIMEOUT` | `10s` | How long a connection to port 8080 may take to send a request's headers |
| `SERVER_READ_TIMEOUT` | `30s` | How long a request to port 8080 may take to arrive |
| `SERVER_WRITE_TIMEOUT` | `60s` | How long an answer may take to send. Live updates have no limit, and backups and exports have ten minutes |
| `SERVER_IDLE_TIMEOUT` | `120s` | How long an idle connection is kept open |
| `SERVER_SHUTDOWN_TIMEOUT` | `20s` | How long Activate, told to stop, waits for what it is serving before it cuts it off |

## Endpoints

| Path | Purpose |
|---|---|
| `/` | The web interface |
| `/api/v1/…` | The JSON API the web interface is built on |
| `/activate.ps1` | The script Connect's one command runs, filled in with this server's address |
| `/health` | Health check (no credential, never cached) |
| `/metrics` | Prometheus metrics |

## Development

Building needs Go and Node (the version in `frontend/.nvmrc`). The web
interface is Vue, in `frontend/`, and is built into `build/spa`, which the
binary embeds.

```bash
make build      # the web interface, then the binary that embeds it
make run        # run from source, building the web interface first
make test       # the Go tests; need nothing installed
make typecheck  # the web interface's checks and unit tests
make e2e        # the web interface in Chromium and Firefox, against the built binary
make check      # everything CI runs but make e2e
```

To work on the web interface, run the Go server (`make run-bin`) and, beside
it, `make ui-dev`: Vite's development server on <http://127.0.0.1:18081>, which
passes the API through to the Go server on port 8080. `ACTIVATE_DEV_API` points
it at another, such as `http://127.0.0.1:8081`.

The end-to-end tests need Playwright's browsers, once:
`cd frontend && npx playwright install chromium firefox`.

### Held back

Two packages are kept below their latest version, and Dependabot is told to
leave them there:

| Package | Held at | Why |
|---|---|---|
| `typescript` | `~6.0` | typescript-eslint supports TypeScript below 6.1 only |
| `sass` | `^1` | Sass 2 cannot compile Bootstrap 5.3, whose colour functions it no longer has |

See [CONTRIBUTING.md](CONTRIBUTING.md) for the branching model, commit rules
and release process.

## License

Apache-2.0. See [LICENSE](LICENSE).

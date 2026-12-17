# Contributing

Reviews happen as pull requests on GitHub.

* If you have a trivial fix or improvement, go ahead and create a pull request,
  addressing (with `@...`) the maintainer of this repository (see
  [MAINTAINERS.md](MAINTAINERS.md)) in the description of the pull request.

* Relevant coding style guidelines are the [Go Code Review
  Comments](https://go.dev/wiki/CodeReviewComments). Beyond that, follow the
  code around your change: its comments say why the conventions are what they
  are.

* Sign your work to certify that your changes were created by yourself, or you
  have the right to submit it under our license. Read
  https://developercertificate.org/ for all details and append your sign-off to
  every commit message like this:

        Signed-off-by: Random J Developer <example@example.com>

  Commits must also be GPG-signed. `git commit -s -S` does both.

## Branching

`develop` is the default branch and is where pull requests are opened. Nobody
pushes to it directly. `master` only ever receives a merge from `develop` at
release time, and a merge to `master` is what cuts a release, so a pull request
against `master` from any other branch is rejected by CI.

Work happens on `feature/<short-description>` branches taken from `develop`.
That includes fixes and documentation.

## Commit messages

A plain, imperative subject line ("Add the token endpoint", not "added" or
"feat: token endpoint"). The body says why the change is needed, wrapped at
about 80 columns; what changed is in the diff.

Pull requests are merged with a merge commit, so the commits on the branch are
kept as written.

## Building

Building needs Go and Node (the version in `frontend/.nvmrc`).

```bash
make build          # the web interface, then the binary that embeds it
make run            # run from source, building the web interface first
make check          # everything CI runs but e2e: fmt, vet, tidy, licence headers, lint, coverage floor, the web interface's checks
```

## Testing

`make test` runs the Go suite, which needs nothing installed. Every test that
touches the database gets its own SQLite file in a temporary directory, so no
test can see another's data and nothing has to be started first.

`make typecheck` runs the web interface's checks and its unit tests (Vitest).
`make e2e` builds the binary and runs the web interface in Chromium and
Firefox against it (Playwright). Those tests start their own servers on
127.0.0.1 and give them machines by asking over the KMS port, with
`activate ask`, as Windows does.

## The web interface

It is Vue 3 with TypeScript, in `frontend/`, styled with Bootstrap built from
Sass, and built by Vite into `build/spa`, which `build/embed.go` embeds.
`frontend/scripts/check-structure.mjs` says where each kind of file belongs,
and `make typecheck` fails when one is elsewhere. Components carry no
`<style>`: styles live in `frontend/src/styles/`.

A space between two elements on separate lines does not survive the template
compiler, which drops whitespace that holds a line break. Where a space must
show, write it as `{{ " " }}`.

## Adding a route

Every route is registered from `api/routes.go`, directly or through the package
that owns it, and `api/routes_test.go` asserts the complete route table, so a
new route needs a line there too.

## Changing the database schema

Never edit a migration that has shipped. Add a new one in `migrations/` named
`NNNN_short_description.go`, guard it so it is safe to re-run, and write the
`Rollback`. Declare new model columns at the end of the struct.

## Releasing

1. On a `feature/release-x.y.z` branch, set `VERSION` to `x.y.z` and rename
   `## main / unreleased` in `CHANGELOG.md` to `## x.y.z / YYYY-MM-DD` (then add
   a fresh `## main / unreleased` above it). Merge to `develop`.
2. Open a pull request from `develop` to `master` and merge it.
3. CI tags `vx.y.z` on `master`, and the tag builds the binaries, the image and
   the GitHub release. Nobody tags by hand.

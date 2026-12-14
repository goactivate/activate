<!--
Keep this short — the checklist matters more than the prose. See CONTRIBUTING.md.
Pull requests go feature/<name> -> develop. Only develop is ever merged into master.
-->

## Summary

<!-- What does this change, and why? Link the issue it closes. -->

Closes #

## Type of change

- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation
- [ ] Build, CI or tooling

## Checklist

- [ ] Every commit has a plain imperative subject and a body that says why
- [ ] Every commit is signed off and GPG-signed (`git commit -s -S`)
- [ ] `make check` passes (fmt, vet, tidy, licence headers, lint, coverage floor)
- [ ] New behaviour has tests; `api/routes_test.go` updated if a route was added
- [ ] **If users will notice this change**, an entry under `## main / unreleased`
      in `CHANGELOG.md` (`[CHANGE]`, `[FEATURE]`, `[ENHANCEMENT]` or `[BUGFIX]`)
- [ ] `.env.example` and the README updated for any new setting

### If this touches `db/`, `models/` or `migrations/`

- [ ] No shipped migration was edited; the new one has a working `Rollback`
- [ ] Anything that works around SQLite's behaviour lives in `db/`, not in callers

### If this is a release (develop -> master)

- [ ] `VERSION` bumped and `CHANGELOG.md` has `## <VERSION> / <YYYY-MM-DD>`

## Notes for the reviewer

<!-- Trade-offs taken, alternatives rejected, follow-up work. -->

# Changelog

Entries use the Prometheus format. Each release heading is `## <version> / <date>`
and must match the VERSION file when develop is merged into master.

Each entry is one line, starting with one of these tags:
- `[CHANGE]` is anything a user must act on (breaking).
- `[FEATURE]` is new capability.
- `[ENHANCEMENT]` improves existing capability.
- `[BUGFIX]` fixes a bug.

Only write changes a user will notice. Internal changes appear in the generated
release notes from pull request labels, not here.

## 1.0.0 / 2026-12-17

* [FEATURE] Answers Windows and Office volume editions asking for activation on port 1688, in versions 4, 5 and 6 of the KMS protocol, with an identity of its own that it keeps. A port that is taken is retried until it is free.
* [FEATURE] Keeps a record of every machine that asks, the products it activated and every request, and deletes requests after 90 days.
* [FEATURE] A web interface on port 8080: the machines Activate has activated and what needs a look, every request as it comes in, the products it activates with their keys, how to connect a machine (one PowerShell command, by hand, or by DNS), and its settings, with backups and CSV exports.
* [FEATURE] `activate ask` asks a KMS server for activation as a machine does, and says what it answered, to check a server from any machine without changing it.

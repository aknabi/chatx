# Roadmap

The roadmap lists work the project intends to pursue. Uncommitted possibilities belong in `IDEAS.md`.

## 1.0 — Foundation

- [x] ZIP, directory, and JSON input
- [x] title and project discovery
- [x] message-content search
- [x] Markdown and JSON export
- [x] bulk export
- [x] deterministic bootstrap bundle
- [x] agent-ready bootstrap package
- [x] automated tests
- [x] cross-platform release automation
- [x] contributor and agent documentation

## 1.1 — Schema and reliability

- [ ] add fixtures for additional real-world export schema variants
- [ ] improve diagnostics for partially malformed split exports
- [ ] add an explicit `validate` command
- [ ] stabilize documented JSON output contracts
- [ ] add end-to-end release artifact smoke tests

## 1.2 — Attachments

Subject to real export samples:

- [ ] inventory attachment metadata
- [ ] report unsupported attachment records clearly
- [ ] extract attachments without filename collisions
- [ ] include selected attachments in bootstrap packages

## 1.3 — Search ergonomics

Without SQLite:

- [ ] role filters
- [ ] date-range filters
- [ ] context-line controls
- [ ] consistent JSON schemas across inspection commands
- [ ] shell completion

## Later

- optional local indexing;
- additional deterministic output formats;
- package manager distribution;
- optional synthesis integration outside the core CLI.

## Related documents

- [IDEAS.md](IDEAS.md)
- [PRODUCT.md](PRODUCT.md)
- [ARCHITECTURE.md](ARCHITECTURE.md)

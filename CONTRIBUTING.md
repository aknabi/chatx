# Contributing

## Setup

Install Go 1.23 or newer.

```bash
go test ./...
go vet ./...
go build ./cmd/chatx
```

Or run:

```bash
make check
```

## Change expectations

A feature or bug fix should include:

- focused implementation;
- automated tests;
- updated user documentation when behavior changes;
- updated schema notes when new export structures are observed.

Keep pull requests small enough to review.

## Fixtures

Never commit a personal ChatGPT export.

Fixtures must be:

- synthetic; or
- rigorously anonymized and reduced to the minimum needed for a regression.

A good fixture captures a schema or behavior edge case without including a real project, person, account, or private conversation.

## Coding style

- follow standard Go formatting and idioms;
- keep packages focused;
- return errors rather than panicking on user data;
- avoid global mutable state;
- prefer the standard library;
- comment intent and invariants, not obvious syntax.

## CLI changes

Public command names and flags are an API. Explain breaking changes and update:

- root help;
- subcommand help;
- README examples;
- tests;
- changelog.

## Testing

Before opening a pull request:

```bash
gofmt -w .
go vet ./...
go test ./...
go test -race ./...
go build ./cmd/chatx
```

Cross-platform behavior should be considered for paths, filenames, and line endings.

## Releases

Releases use semantic versioning and GoReleaser.

A maintainer should:

1. update `CHANGELOG.md`;
2. run the full check suite;
3. create and push a signed or annotated version tag;
4. verify generated archives and checksums;
5. smoke-test representative binaries.

## AI-assisted contributions

AI-generated changes are welcome when the contributor understands and reviews them. Coding agents should follow `AGENTS.md`.

The contributor remains responsible for correctness, tests, licensing, and removal of private data.

## Repository examples

Keep examples under `examples/` runnable and consistent with CLI help. When a command changes, update its help, README usage, and relevant example scripts together.

## Related documents

- [AGENTS.md](AGENTS.md)
- [ARCHITECTURE.md](ARCHITECTURE.md)
- [SECURITY.md](SECURITY.md)

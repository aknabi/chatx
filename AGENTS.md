# AGENTS.md

This file guides Codex, Claude Code, and other coding agents working in this repository.

## Read before editing

Read these files in order:

1. `README.md`
2. `PRODUCT.md`
3. `ARCHITECTURE.md`
4. `ROADMAP.md`
5. `CONTRIBUTING.md`

Treat them as the current project contract. When code and documentation disagree, identify the conflict before choosing a side.

## Repository purpose

`chatx` is a local CLI for inspecting, searching, exporting, and deterministically packaging ChatGPT account exports.

It is not a general LLM client, hosted service, or AI summarization platform.

## Non-negotiable behavior

Do not change these casually:

- normal commands make no network calls;
- single-conversation export never silently guesses;
- `find` searches titles and metadata;
- `search` searches message bodies for people;
- `grep` searches message bodies for scripts;
- bootstrap packaging is deterministic and credential-free;
- project metadata is reported only when actually present;
- real user exports never enter the repository.

## Before making a change

1. Run:
   ```bash
   go test ./...
   go vet ./...
   go build ./cmd/chatx
   ```
2. Identify the package that owns the behavior.
3. Check whether the change alters public CLI behavior.
4. Check whether documentation or examples must change.
5. Add or update tests before considering the work complete.

## Package boundaries

- `internal/exportdata`: input reading and schema normalization only.
- `internal/conversation`: conversation selection and branch behavior.
- `internal/search`: message-content search.
- `internal/render`: output rendering and filename/timestamp formatting.
- `internal/bootstrap`: manifests and deterministic packaging.
- `internal/app`: CLI parsing and filesystem orchestration.
- `internal/model`: shared data types with minimal behavior.

Do not move all behavior into `internal/app`. Do not create a second parser for a new command.

## Adding a command

A new top-level command needs a distinct user problem. Do not add aliases that merely encode a format or duplicate an existing command.

Before adding a command, answer:

- Why is this not an option on an existing command?
- Is the name consistent with established vocabulary?
- Does it need text and JSON output?
- What are its ambiguity and exit-code rules?
- Which package owns the reusable logic?
- What tests and documentation are required?

## Error handling

Return errors with enough context to act on them. Avoid:

- swallowing malformed selected input;
- printing inside reusable packages;
- panic for user-controlled data;
- vague errors such as “failed.”

The executable prints the final error and exits non-zero.

## Comments

Comments should explain:

- undocumented export quirks;
- invariants;
- non-obvious fallbacks;
- why a design is intentionally conservative.

Do not comment obvious control flow.

## Tests and fixtures

Use synthetic fixtures with realistic edge cases:

- overlapping titles;
- active and inactive branches;
- project metadata present and absent;
- system messages;
- malformed or partial records;
- split files.

Every bug fix should include a regression test.

Do not optimize for a coverage percentage. Test externally meaningful behavior.

## Documentation changes

Update documentation in the same change when behavior changes.

At minimum check:

- `README.md` for user-visible behavior;
- `ARCHITECTURE.md` for package or pipeline changes;
- `SCHEMA_NOTES.md` for newly observed export fields;
- `ROADMAP.md` when committed scope changes;
- `CHANGELOG.md` for releases.

## Dependencies

Prefer the Go standard library. Add a dependency only when it clearly reduces complexity or risk and the trade-off is documented.

SQLite-based indexing is intentionally deferred. Do not add it incidentally.

## Deferred scope

Do not implement these without an explicit product decision:

- API-backed synthesis;
- provider credentials;
- hosted services;
- GUI or TUI;
- SQLite indexing;
- attachment extraction;
- import into ChatGPT.

You may document or prototype an approach in a separate branch, but do not quietly merge it into the core.

## Definition of done

A change is done when:

- code is formatted;
- tests pass;
- vet passes;
- the binary builds;
- relevant docs and examples are updated;
- no personal data or generated exports are committed;
- behavior remains deterministic unless explicitly documented otherwise.

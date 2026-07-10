# Changelog

All notable changes are documented here.

The project follows semantic versioning.

## 1.0.0 — Foundation — 2026-07-10

### Stage 2 code hardening

- Reject unsupported output formats instead of silently falling back to text.
- Prevent duplicate-title bulk exports from overwriting files.
- Make case-insensitive search and snippets Unicode-safe.
- Restrict explicit bootstrap selections by the manifest project when both are supplied.
- Reject stale non-empty prompt-package directories and included-file name collisions.
- Add regression coverage for split exports, malformed selected files, collisions, and Unicode search.


- Added local reading of ChatGPT export ZIPs, directories, and JSON files.
- Added conversation listing, title discovery, content search, statistics, project views, and timelines.
- Added unambiguous Markdown and JSON export.
- Added bulk export.
- Added deterministic bootstrap bundle and prompt-package modes.
- Added synthetic fixtures and automated tests.
- Added CI, GoReleaser, VS Code configuration, examples, and contributor guidance.
- Established the public product, architecture, roadmap, schema, and coding-agent documentation.
- Finalized the module path and repository metadata for `github.com/aknabi/chatx`.
- Split CLI orchestration into focused command-family files.
- Added full invalid-format coverage and binary-level end-to-end tests.
- Clarified that project output represents detected project values.
- Added publication-ready command help, runnable examples, issue templates, and a release checklist.

# Architecture

## Overview

`chatx` is a local file-processing CLI written in Go. The architecture separates input parsing, normalized conversation behavior, content search, rendering, bootstrap packaging, and command orchestration.

```text
CLI
 ↓
input reader → normalized conversations
                  ↓
        selection / branch handling
          ↓         ↓          ↓
       search     rendering   bootstrap
```

## Package layout

```text
cmd/chatx/                 executable entry point
internal/app/              command dispatch, help, command wiring, and output orchestration
internal/exportdata/       ZIP, directory, and JSON input parsing
internal/model/            shared normalized types
internal/conversation/     selection and active-branch reconstruction
internal/search/           message-content search
internal/render/           Markdown, timestamps, and filenames
internal/bootstrap/        manifest selection and source packaging
internal/testutil/         test fixture helpers
```

The entry point should remain thin. The app package is split by command family so contributors can change inspection, search, export, or bootstrap wiring without editing one monolithic file. Reusable domain behavior belongs in focused packages.

## Input pipeline

`exportdata.Read` accepts:

- an export ZIP;
- an extracted directory;
- a JSON file.

The reader searches for conversation-shaped records rather than assuming one top-level JSON wrapper. When conventional conversation filenames are present, directory and ZIP readers prefer them over unrelated account-data JSON files.

The raw conversation object is retained for JSON export.

## Schema tolerance

OpenAI does not publish a stable field-level schema for every export detail. The parser therefore:

- uses only the fields needed by current features;
- keeps unknown fields intact in raw JSON;
- treats missing optional fields as normal;
- records observed variants in `SCHEMA_NOTES.md`;
- avoids guessing project membership.

Schema tolerance is not permission to swallow all errors. A malformed file selected as conversation data should produce a useful error.

## Conversation selection

Title matching is case-insensitive substring matching by default. Exact matching is available explicitly.

Single-conversation operations use `RequireOne`:

- no matches: error;
- one match: continue;
- multiple matches: show candidates and fail.

This invariant is central to the CLI and should not be bypassed.

## Branch reconstruction

ChatGPT conversations may contain alternate branches. Markdown output follows the parent chain ending at `current_node`, which normally represents the branch active when the export was created.

When branch links are absent, the renderer falls back to timestamp ordering.

System and tool messages are excluded from Markdown by default and can be included explicitly.

## Search model

The command vocabulary is intentionally strict:

- `find` searches conversation titles and metadata;
- `search` searches message bodies and prints readable snippets;
- `grep` searches message bodies for scripting and defaults to JSON.

Literal search is case-insensitive by default. Regex and case-sensitive modes are explicit.

A future local index may accelerate repeated searches, but it must preserve the same query semantics.

## Rendering

Markdown rendering includes:

- title;
- available conversation metadata;
- role headings;
- timestamps;
- active-branch message text.

JSON export writes the raw selected conversation object in indented form.

Output filenames are sanitized for common operating systems. Bulk export performs a collision preflight so duplicate titles cannot silently overwrite each other.

## Bootstrap pipeline

Bootstrap is a deterministic pipeline:

```text
manifest
  ↓
conversation selection
  ↓
stable ordering
  ↓
bundle or prompt package
```

### Bundle mode

Produces one Markdown corpus with an index and complete selected conversations.

### Prompt-package mode

Produces:

```text
INSTRUCTIONS.md
manifest.json
source-index.json
conversations/
files/
```

The package is designed to be consumed by Codex, Claude Code, ChatGPT, or another agent. `chatx` does not perform synthesis itself. Prompt-package output must be absent or empty so stale files cannot contaminate deterministic output.

## CLI conventions

Data commands use `--input PATH`.

Commands that support structured output use `--format text|json`. Conversation export uses `--format md|json`.

Errors go to stderr through the executable entry point and produce a non-zero exit status.

Subcommands must support `--help`.

## Testing strategy

Tests cover behavior rather than implementation details:

- input readers;
- matching and ambiguity;
- project filtering;
- active-branch reconstruction;
- content search;
- rendering;
- bootstrap output;
- CLI help and critical command workflows.

Fixtures must be synthetic or rigorously anonymized.

## Extension points

Likely extensions include:

- attachment inventory and extraction;
- additional renderers;
- export validation;
- local indexing;
- richer schema adapters.

New features should reuse the normalized conversation model rather than introducing parallel parsing paths.

## Related documents

- [PRODUCT.md](PRODUCT.md)
- [AGENTS.md](AGENTS.md)
- [SCHEMA_NOTES.md](SCHEMA_NOTES.md)
- [CONTRIBUTING.md](CONTRIBUTING.md)

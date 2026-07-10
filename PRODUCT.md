# Product

## Mission

Make ChatGPT exports useful as local project assets instead of leaving them as opaque archives.

## The problem

ChatGPT can become part of a real working process, but the accumulated knowledge remains trapped in conversation history. The account export solves data access, not usability.

People need to:

- locate a conversation without knowing its exact title;
- search across message bodies;
- extract one conversation without hundreds of copy-and-paste operations;
- export selected conversations in stable formats;
- package project context for another tool or coding agent;
- do this locally without sending the archive to another service.

## Intended users

`chatx` is for developers, researchers, writers, founders, and other power users whose ChatGPT history has become valuable project material.

It is especially useful when:

- a project spans many conversations;
- individual conversations are very large;
- the user wants to continue in Codex or Claude Code;
- the user needs scriptable access to exported history;
- privacy makes uploading the archive undesirable.

## Product principles

### Local first

Normal commands operate entirely on local files.

### Explicit over implicit

Inputs and important behavior use named flags. Commands should be understandable from the invocation alone.

### Never silently guess

A command that promises one conversation must fail when multiple conversations match.

### Deterministic by default

Parsing, selection, rendering, and bootstrap packaging should produce repeatable output from the same input.

### Honest about incomplete metadata

Project membership and other undocumented fields are used only when found in the export. `chatx` does not infer missing facts from conversation text.

### Human-readable and machine-readable

Interactive commands should be pleasant for people. Automation should have stable JSON output.

### Stable command vocabulary

- `find` means titles and metadata;
- `search` means human-readable message search;
- `grep` means script-oriented message search;
- `export` means one conversation;
- `export-all` means bulk export;
- `bootstrap` means deterministic source packaging.

## Goals

- Parse current ChatGPT exports defensively.
- Make individual conversations easy to find and export.
- Support repeatable project bootstrap workflows.
- Remain easy to install as a native executable.
- Keep dependencies and operational complexity low.
- Provide a clear foundation for community extensions.

## Non-goals

`chatx` is not:

- a ChatGPT client;
- an OpenAI API wrapper;
- a conversation editor;
- an import tool for restoring conversations into ChatGPT;
- a hosted search service;
- an AI summarizer in its deterministic core.

## Why not use ChatGPT directly?

The ChatGPT interface is optimized for having conversations, not treating hundreds of historical conversations as a local dataset. Very large conversations can also be awkward to copy as a whole.

## Why not search the JSON manually?

You can. That is reasonable for a one-off task. `chatx` adds schema handling, active-branch reconstruction, project-value filtering, safe matching behavior, rendering, and repeatable automation.

## Why not put AI inside bootstrap?

Selecting and packaging sources is deterministic. Synthesis is not. Synthesis also introduces credentials, cost, privacy choices, model-specific behavior, and token management.

Keeping those steps separate makes the core tool predictable and lets users choose their own agent or provider.

## Scope boundary

A feature belongs in `chatx` when it primarily works with local ChatGPT export data and can be described as inspection, search, export, validation, or deterministic packaging.

A feature probably belongs elsewhere when it:

- requires ongoing hosted infrastructure;
- acts as a general LLM client;
- manages provider credentials as its main concern;
- turns `chatx` into a project-management platform.

## Related documents

- [README.md](README.md)
- [ARCHITECTURE.md](ARCHITECTURE.md)
- [ROADMAP.md](ROADMAP.md)
- [AGENTS.md](AGENTS.md)

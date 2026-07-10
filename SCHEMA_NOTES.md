# Schema Notes

This document records observed ChatGPT export structures and known uncertainties. It is not an official OpenAI schema.

## Conversation records

Common fields observed or supported:

- `title`
- `conversation_id` or `id`
- `create_time`
- `update_time`
- `current_node`
- `mapping`

`mapping` is typically keyed by node ID. Each node may contain:

- `parent`
- `children`
- `message`

Messages commonly contain:

- `author.role`
- `create_time`
- `content`

Text content is commonly found in `content.parts`.

## Branches

A conversation may contain multiple assistant responses branching from the same parent. `current_node` is used to reconstruct the active branch.

When `current_node` or usable parent links are missing, `chatx` falls back to chronological message ordering.

## Project metadata

Project membership has not been treated as a stable documented field-level contract. The current model stores detected project values rather than claiming to normalize one logical project entity.

Current behavior searches narrowly under project-related keys and reports values such as:

- project name;
- project title;
- project ID;
- project slug.

When no project metadata is present, project filtering returns no match. `chatx` does not infer project membership from titles or message content.

## Split exports

Large exports may contain multiple conversation JSON files. Directory and ZIP readers recognize conventional names such as:

- `conversations.json`
- `conversations-1.json`
- `conversation_2.json`
- `chat_history.json`

When conventional conversation files exist, unrelated JSON account-data files are not parsed as conversation sources.

## Unsupported content

Non-text content structures may be represented conservatively or omitted from Markdown rendering. Raw JSON export preserves unknown fields.

Attachment handling is not part of version 1.0.

## Adding a schema variant

When supporting a newly observed variant:

1. reduce it to a synthetic or anonymized fixture;
2. add a regression test;
3. document the observed fields here;
4. avoid breaking previously supported shapes;
5. distinguish observation from assumption.

## Related documents

- [ARCHITECTURE.md](ARCHITECTURE.md)
- [CONTRIBUTING.md](CONTRIBUTING.md)
- [SECURITY.md](SECURITY.md)

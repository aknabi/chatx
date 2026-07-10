# Security

## Sensitive data

ChatGPT exports can contain private conversations, source code, credentials pasted into chats, personal data, and confidential project material.

Treat exports and generated files as sensitive.

## Project behavior

Normal `chatx` commands:

- process files locally;
- do not make network requests;
- do not require credentials;
- do not collect telemetry.

## Reporting a vulnerability

Use GitHub private vulnerability reporting when it is enabled for the repository. Do not include a real export or private conversation in a public issue.

When a minimal reproduction requires export data, create a synthetic fixture that preserves only the relevant structure.

## Generated output

Review Markdown, JSON, bootstrap packages, logs, and terminal output before sharing them.

## Related documents

- [CONTRIBUTING.md](CONTRIBUTING.md)
- [AGENTS.md](AGENTS.md)

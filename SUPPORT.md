# Support

## Supported platforms

Official release artifacts are built for:

| Operating system | AMD64 | ARM64 |
|---|---:|---:|
| macOS | Yes | Yes |
| Linux | Yes | Yes |
| Windows | Yes | Yes |

A build target is not the same as hardware-level verification. Release notes should identify any platform that has not yet been manually smoke-tested.

## Supported inputs

Version 1.0 supports:

- ChatGPT account export ZIP files;
- extracted export directories;
- conversation JSON files;
- split or numbered conversation JSON files.

Because the export schema is not a stable public contract, support is based on observed structures documented in `SCHEMA_NOTES.md`.

## Getting help

Use GitHub Issues for reproducible bugs and focused feature requests.

Do not post private exports or private conversation content. Reduce problems to synthetic fixtures whenever possible.

## Related documents

- [README.md](README.md)
- [SCHEMA_NOTES.md](SCHEMA_NOTES.md)
- [SECURITY.md](SECURITY.md)

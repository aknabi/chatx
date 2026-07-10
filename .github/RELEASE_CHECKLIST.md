# Release checklist

- [ ] Update `CHANGELOG.md`.
- [ ] Confirm version and tag follow semantic versioning.
- [ ] Run `make check`.
- [ ] Run `make build-all`.
- [ ] Run a GoReleaser snapshot.
- [ ] Review generated archive names and checksums.
- [ ] Smoke-test at least one macOS, Linux, and Windows artifact when available.
- [ ] Verify `chatx --help` and all subcommand help.
- [ ] Confirm no personal exports or generated bootstrap packages are committed.
- [ ] Create and push the release tag.
- [ ] Review the generated GitHub release.

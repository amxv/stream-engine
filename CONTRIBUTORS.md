# Contributing to Stream Engine

## Local development

Use Go 1.26 or later. Node and Bun are required only for documentation and tooling.

```sh
make check
make build
./dist/stream-engine --help
make install-local
```

Keep the ranking engine deterministic and add synthetic regression fixtures for
behavior changes. Update schemas, SPEC.md and docs alongside interface changes.
Do not commit credentials, private upstream URLs or live playback links.

## Documentation

```sh
make docs-install
make docs-test
make docs-check
```

## Releases

Maintainers validate the Go and docs checks, update
`docs/src/content/docs/changelog.md`, commit and push the changelog, then tag the
release with `make release-tag VERSION=0.1.0` (using the intended version).
The release workflow builds five platform binaries, generates SHA256SUMS and
publishes the assets on GitHub. No npm publishing is required.

See [LICENSE](LICENSE) for the Apache 2.0 license.

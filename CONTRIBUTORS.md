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

The optional docs deployment uses a separate Vercel project with root directory
`docs`. Git auto-deployment is disabled. The docs workflow deploys only when
`DOCS_DEPLOY_ENABLED=true` on main. Configure `VERCEL_TOKEN` as an Actions secret
and `VERCEL_ORG_ID` and `VERCEL_PROJECT_ID` as Actions variables.

## Releases

Maintainers validate the Go and docs checks, update
`docs/src/content/docs/changelog.md`, commit and push the changelog, then tag the
release with `make release-tag VERSION=0.1.0` (using the intended version).
The release workflow builds six platform binaries, generates SHA256SUMS and
publishes the assets on GitHub. No npm publishing is required.

See [LICENSE](LICENSE) for the Apache 2.0 license.

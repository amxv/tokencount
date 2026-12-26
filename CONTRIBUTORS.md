# Contributing to tokencount

## What you need

- Go 1.26 or newer
- [Bun](https://bun.sh), only for the website

## Build and test

```bash
make check          # format, tests and go vet
make build
./dist/tokencount --help
make install-local  # put it in ~/.local/bin
```

The tests need no API key and never contact a provider. `make help` lists every command.

For the website:

```bash
make docs-install   # once
make docs-dev       # preview it locally
make docs-check     # run this before you commit
```

[AGENTS.md](AGENTS.md) explains where things are and the rules to keep.

## Release

The [release checklist](.agents/skills/release/SKILL.md) covers all of it. In short: add the new version to `docs/src/content/docs/changelog.md`, push it, then run `make release-tag VERSION=x.y.z`. GitHub Actions tests and builds the programs and creates the GitHub Release.

A release needs no secrets. The website needs the `VERCEL_TOKEN` secret and the `VERCEL_ORG_ID` and `VERCEL_PROJECT_ID` variables, which are already set. Never commit or print the token.

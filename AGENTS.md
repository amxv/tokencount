# AGENTS.md

`tokencount` counts the input tokens of a file, a pipe or a string. It sends the text to the model provider's own counting endpoint and prints the answer. [README.md](README.md) shows how it's used.

## Where things are

| Path | What it holds |
| --- | --- |
| `cmd/tokencount/` | Entry point |
| `internal/app/app.go` | Commands, options and help text |
| `internal/app/count.go` | The supported models and the request to each provider |
| `internal/app/auth.go` | API keys, saved in the system's credential store |
| `internal/upgrade/`, `internal/autoupdate/` | `upgrade` and the daily `auto-update` |
| `internal/buildinfo/` | The version. Release builds fill it in from the tag |
| `docs/` | The website, and the install scripts in `docs/public/` |
| `.github/workflows/` | `release.yml` for tags, `docs.yml` for the website |

## Commands

```bash
make check          # format, tests and go vet; run before you commit
make build          # dist/tokencount
make docs-check     # after changing the website
make docs-test      # after changing its deployment
```

## Code

- The default output is exactly one integer, so scripts can use it. Errors go to stderr and exit nonzero.
- Send the input unchanged, including whitespace and the last newline. Anything else changes the count.
- An API key in the environment wins over a saved one. Never print or log a key.
- Tests never contact a provider. They use a stand-in credential store, except in the release workflow, which also tests each system's real one.
- When you add or remove a model, change `count.go`, `docs/src/content/docs/command-reference.md` and the examples in the README and quickstart together.

## Updates

- Automatic updates stay off until the user turns them on. A failed check never changes that setting.
- Tests use a temporary home folder and never register real jobs with the system's scheduler.
- `upgrade` downloads the install script from https://tokencount.ashray.xyz, so the website has to be online.

## Releases

- For any request to release, follow `.agents/skills/release/SKILL.md`.
- Releases have five programs, named `tokencount_<system>_<processor>`, and `SHA256SUMS`. The workflow and both install scripts rely on those names, so change them together or not at all.
- Mac builds are for Apple silicon only.
- There is no npm package.

## Website

- Everything for it is in `docs/`, including its dependencies. Shared layouts and styles come from the `zuedocs` package, so don't copy them here.
- `docs.yml` runs only when something in `docs/` changes. On `main` it builds the site and sends the finished files to Vercel with a token that works only for this project.
- Keep `git.deploymentEnabled: false` in `docs/vercel.json` and add no `ignoreCommand`. Otherwise Vercel deploys on every push, or counts canceled deployments.
- The workflow builds in `docs/` but deploys from the repository root, because Vercel's Root Directory is already `docs`.

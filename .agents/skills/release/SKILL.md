---
name: release
description: Prepare the tokencount changelog and push a tag for the GitHub Actions release workflow.
allowed-tools: Bash, Read, Write, Edit
---

# Release tokencount

Use this skill when cutting a release. The release is intentionally controlled by the repository:
edit the changelog, commit it, and push a `v*` tag. GitHub Actions builds the
native binaries and creates a GitHub Release. There is no npm package.

## Preconditions

- You are on `main` and synced with `origin/main`.
- The working tree is clean except intentional release edits.
- The website serves the current `docs/public/install.sh` and `install.ps1`.

## Changelog first

Before tagging, manually update `docs/src/content/docs/changelog.md`:

- prepend a section for the exact version being released
- keep the newest version at the top
- summarize code and product changes since the previous version tag
- rewrite technical commit subjects into clear release notes
- omit docs-site-only changes such as styling, layout, and navigation changes
- if the release contains only tag/version plumbing, write: `Maintenance release. No direct code behavior changes beyond release preparation.`

Do not use a script or release target to generate the changelog. The release
notes are part of the normal project work and should be reviewed with the
other changes.

## Validate and tag

Run the checks from the repository root. Astro's check is sufficient for local
documentation validation; the deployment platform performs the production build:

```bash
make check
make docs-check
```

Commit and push the changelog, then push the tag:

```bash
git add docs/src/content/docs/changelog.md
git commit -m "docs: update changelog for v${VERSION}"
git push origin HEAD
make release-tag VERSION=${VERSION}
```

`make release-tag` only creates and pushes `v${VERSION}`. Use the equivalent
Git commands when you need different tag or remote control.

## Verify

```bash
gh run list --limit 5 --json databaseId,displayTitle,headBranch,headSha,status,conclusion,url,workflowName
gh run watch <run-id>
gh release view "v${VERSION}" --json tagName,name,url,assets
```

Verify the GitHub Release has five native binaries and `SHA256SUMS`,
the website serves both installers, and `tokencount upgrade --check` works without
modifying the installed CLI. Verify the CLI's opt-in daily auto-update controls
in a sandbox before publication, without registering a real scheduler on the
maintainer's machine.

Report the tag, workflow URL, release URL, asset names, and what the installer check showed.

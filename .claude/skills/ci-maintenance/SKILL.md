---
name: ci-maintenance
description: >-
  Maintain this repo's GitHub Actions CI: edit and validate .github/workflows
  (ci.yml, release.yml), manage the version-bump gate, debug red runs, bump
  action/tool versions, and cut releases. Use whenever touching the workflows,
  internal/version/version.go, scripts/version.sh, or .golangci.yml, or when a
  CI run is red and needs fixing — even if the user just says "the build is
  broken" or "bump the version".
---

# CI Maintenance

This repo's CI is two GitHub Actions workflows plus a single shared version
source. This skill covers changing, validating, and debugging all of it.

## Layout

| Path | Role |
| --- | --- |
| `.github/workflows/ci.yml` | PR gate: `check` job (gofmt/vet/build/test/lint, run inside the CI image via `docker run`) + `version-bump` job (base-vs-head version compare, on the host) |
| `.github/workflows/release.yml` | on push to `main`: version gate vs the latest tag, cross-build six targets, publish a GitHub release |
| `.github/workflows/publish-ci-image.yml` | builds and pushes the CI toolchain image to GHCR on `main`, tags, and manual dispatch |
| `ci/Dockerfile` | the CI image: Go base pinned to the go.mod line + golangci-lint pinned to one version |
| `internal/version/version.go` | single source of truth: `const Version = "x.y.z"`, no leading `v` |
| `scripts/version.sh` | the parser both gates use to read that constant |
| `.golangci.yml` | lint config (v2 schema: `standard` set plus errorlint/misspell/revive) |

The `check` job does **not** install a toolchain on the runner. It pulls (or,
on a miss, builds) the CI image and runs each step as
`docker run --rm -v "$PWD":/w -w /w <image> <cmd>`, so the gate is identical on
every machine that carries the label. Actions (`uses:`) run on the runner host,
never in the image — a Node action such as `actions/checkout` would fail
inside a Go-based image that has no Node, which is why the toolchain is invoked
through `docker run` instead of a job-level `container:`.

`runs-on` decides *which* machine runs the gate. `ubuntu-latest` means a
GitHub-hosted machine; `[self-hosted, linux]` means your own runner (e.g. the
home server). A self-hosted runner matches on the labels it registered with
(`self-hosted`, the OS, the arch, plus anything passed to `config.sh --labels`),
so pin a custom label if you run more than one machine. Note the trade-off: a
self-hosted-only `runs-on` has no GitHub-hosted fallback, so if that machine is
offline the gate simply does not run.

## The two version gates

Both workflows refuse to proceed when the version did not move, and both read
the version through `scripts/version.sh`. Keep that script as the single
parser; never re-implement its `sed` inline in a workflow, or the two gates
can drift apart.

- **CI `version-bump`** compares the version declared on the **base branch**
  (`git show "FETCH_HEAD:internal/version/version.go"`) against the version on
  the **PR head**. Equal means the PR changed behavior without a bump, so it
  fails the PR.
- **Release** compares the current version against the **latest `v*` tag**
  (`git tag --list 'v*' --sort=-v:refname | head -1`, then strip the `v`).
  Equal means the release would re-cut an existing tag, so it fails.

Why the gates exist: a merge to `main` with an unchanged version would either
overwrite a published tag or produce a release whose version lies about what
changed. Catching it at PR time is cheaper than catching it at release time.

Parser subtlety worth knowing: the `sed` in `version.sh` matches
`Version = "..."` only when a **non-letter character** precedes `Version`
(the pattern is `.*[^A-Za-z]Version[[:space:]]*=[[:space:]]*"..."`). An
indented `const Version = "x"` matches; a bare `Version` at column zero after
a newline would not. Keep the constant indented inside a `const`/`var` block.

## Changing a workflow

1. Edit the YAML. Keep `permissions` minimal (`contents: read` for ci.yml,
   `contents: write` for release.yml) and leave the `concurrency` groups alone
   unless you have a specific reason — they exist to cancel stale runs.
2. Validate it parses:
   `python3 -c "import yaml,sys; yaml.safe_load(open(sys.argv[1]))" <file>`
3. Preview the version-gate logic locally with the bundled script (below)
   before pushing, so you know what CI will decide.
4. Run the local gate the same way CI does — `docker run` on the CI image, or
   the `check` skill on the host — so you do not push an already-red `check`
   job.

## Debugging a red run

Reproduce the failing step locally before guessing. The `check` job is exactly:

```sh
gofmt -l .          # any output is a failure; fix with gofmt -w <file>
go vet ./...
go build ./...
go test ./...
golangci-lint run ./...
```

Traps that bite people:

- `gofmt -l` prints the unformatted paths but **exits 0** either way. The
  workflow treats *any* output as a failure, so a "clean" exit code is not a
  pass.
- `golangci-lint` cannot analyze a package that does not compile, so a lint
  failure right after a build failure is usually the build failure, not lint.
- The `version-bump` job reads the base branch via `FETCH_HEAD`. If you change
  how it reads the version, test it against a real ref locally first
  (`preview-version-gate.sh origin/main`).

## Updating an action or tool version

Actions are pinned by major tag in the workflows (`actions/checkout@v7`). The
**toolchain** is pinned in the CI image, not by an action: `ci/Dockerfile` has
`ARG GO_VERSION` (the Go line from go.mod) and
`ARG GOLANGCI_LINT_VERSION` (the golangci-lint release the gate uses). To move
the gate to a new linter or Go version, edit those two args and rebuild the
image; the workflows keep referencing the same image tag.

To find the current release of an action, query its tags:

```sh
git ls-remote --tags https://github.com/actions/checkout | tail -5
```

## Cutting a release

Releases are produced by `release.yml` on push to `main`; there is no manual
tag step. The workflow builds six targets (linux/darwin/windows × amd64/arm64)
into `dist/` as `.tar.gz`/`.zip` plus a `SHA256SUMS`, then runs
`gh release create "v$VERSION" dist/* --generate-notes`. It uses
`fetch-depth: 0` so the version gate can see tags. To verify a release locally
without publishing, run the build loop by hand and inspect `dist/`.

## Conventions

Conventional Commits (`feat:`, `fix:`, `chore:`), feature branch, PR to
`main`. The version constant is bumped in the same PR that changes behavior,
because the `version-bump` job fails the PR otherwise.
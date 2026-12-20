# Contributing

Everyone here follows the [Code of Conduct](.github/CODE_OF_CONDUCT.md).

## How to contribute

### Issues

- Ask questions with the Question form.
- Report security issues privately, as [SECURITY.md](.github/SECURITY.md) describes.
- Read the [decisions](docs/decisions/README.md) before you propose a change.
- Bigger changes, new features and anything that touches a decision start as an issue. Wait for the maintainer's go-ahead there before you open a pull request.
- A declined request is closed as not planned. It gets a row in the decisions if others would likely propose it again.

### Pull requests

- Small fixes go straight to a pull request.
- One concern per pull request, with tests and a changelog entry for behavior changes.
- At most five open pull requests per person. Drafts don't count.
- Only the author of a pull request and the maintainer commit to it.
- `gofmt`, `go vet`, `go test -race ./...` and `shellcheck` must pass.
- Fill in the pull request template. The test plan names the case and whether `go test`, the image test or a real Proton account covers it.
- Pull requests are squash-merged. The title becomes the commit subject, so it follows [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).
- Tick the [Contributor License Agreement](.github/CLA.md) box in the pull request description.

### AI tools

- AI tools are fine.
- You understand the problem, what your change does and why it's built that way.
- Read and correct everything a tool wrote before you submit it.
- No autonomous agents. Every issue, pull request and comment is posted by a person, or by a tool that person told to post it.
- Fill in "AI assistance" in the pull request template, with "None" if you used no AI.
- Commits name no co-authors besides the author of the pull request and the maintainer.

## Development

### Build

Go as pinned in the `toolchain` line of `go.mod`:

```bash
go build -o proton_mail_forwarder ./src
```

The image, from binaries for amd64 and arm64:

```bash
sh .github/scripts/build-binaries.sh dev dist
docker build -t proton_mail_forwarder:test .
```

### Tests

- The Go tests run against the fake Proton API from go-proton-api and a fake Proton Mail SMTP server. They need no Proton account:

```bash
go test -race ./...
```

- The image test starts the container without a session and checks that it listens, refuses mail for now, reports itself unhealthy and stops cleanly:

```bash
sh tests/image_test.sh proton_mail_forwarder:test
```

- Lint and known vulnerabilities:

```bash
gofmt -l .
go vet ./...
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

- CI runs all of it, the tests also on Windows and the image test on amd64 and arm64, before anything is published.

### Code style

- `gofmt`, standard library first.
- Formatters run with their defaults and `.editorconfig`, and CI checks the formatting.
- Shell scripts pass [ShellCheck](https://www.shellcheck.net/) and [shfmt](https://github.com/mvdan/sh): `bash .github/scripts/shell-scripts.sh | xargs -0 shellcheck -S warning` and `bash .github/scripts/shell-scripts.sh | xargs -0 shfmt -d`.
- American English in code, comments, tests and docs.
- A comment records only what the code can't show, in one or two lines.
- Scripts that a workflow or the maintainer runs live in `.github/scripts/`.
- Nothing logs message content or addresses.

### Docs

- Write for someone who uses the project. Every sentence helps them install, use or configure it.
- The README covers what the project does, how to install it and how to use it. The full reference, such as every option or the API, lives in `docs/<topic>.md`, and the README links it. A reference that is short and is the usage itself stays in the README.
- The reference describes what each option does, without recommendations or claims like "better". The feature list may name what the project can do.
- Short bullets in plain words, one fact each. No subordinate clauses and no comparisons with other software.
- A rule is stated once, without its reasons.
- A pull request changes only the docs its change makes wrong or incomplete. Rewording and new sections go in pull requests of their own.
- One line per paragraph or list item, no hard wraps.
- Links to files in this repository and image paths are relative.
- Link a project or tool at its first mention on each page.

### Environment variables

- A new variable touches `loadConfig` in `src/main.go`, a case in `TestLoadConfig` and a row in the README table.
- A variable that is not in the README does not exist.

### Proton Mail Bridge

- The app version sent to Proton is `linux-bridge@` plus `bridgeVersion` in `src/main.go`.
- The Proton modules, and the replacements Bridge puts on modules they use, carry the versions of that Bridge release. Other modules both use go up to Bridge's version, never down.
- `.github/scripts/bridge-sync.sh [tag]` sets all of it from a Bridge release and adds the changelog line. Never change them by hand.
- It stops when Bridge replaces a module the forwarder uses with one outside `github.com/ProtonMail`.
- The Follow Proton Mail Bridge workflow runs it every day, commits to the `bridge-sync` branch, runs the tests there, moves `main` to it and starts a release.

### Commits

- Conventional Commits with a short imperative subject.
- A commit that does more than one thing lists its changes in the body, under the changelog section names as plain words. Changes to CI and tests are listed there too:

```
Added
- logout revokes the session at Proton

Changed
- CI runs the image test on arm64

Fixed
- A refreshed session was not saved
```

### Changelog

- `CHANGELOG.md` follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), with the sections in the order Security, Removed, Changed, Deprecated, Fixed, Added.
- Every commit that changes something for users adds its entry under `Unreleased`. CI, tests and refactoring stay out.
- The `Unreleased` heading can name the next version, such as `## [Unreleased] (1.2.0)`. It is higher than the last release. A release then takes only that version or a prerelease of it.
- An entry is one short sentence in plain words that anyone understands. Details belong in the README.
- What users have to act on after an update starts with `**Breaking:**` and goes under `Changed` or `Removed`.
- An entry that goes back to an issue or a pull request ends with its number: `(#12)`. The release turns the numbers into links.
- No emojis or arrow characters. Versions are joined with `->`.
- `sh .github/scripts/changelog.sh check` checks the format.

### Coding agents

- AGENTS.md is this file. Don't add CLAUDE.md, GEMINI.md or agent skills to the repository.
- Read the [decisions](docs/decisions/README.md) first, and the linked file of each decision your change touches.
- If your task goes against a decision, tell the user which one and check whether you bring a case or finding it doesn't cover. Name that case in the pull request.
- Run the commands under Tests. Report what failed or didn't run.
- Fill in "AI assistance" with the tool, the model and what you wrote. The user checks it before submitting.
- Leave the boxes under Checklist and Contributor License Agreement to the user.
- Open a pull request only when the user asks, and as a draft.

## Maintenance

### Decisions

- Every decision is a row in [docs/decisions/README.md](docs/decisions/README.md). IDs count up from ADR-0001.
- A row records a decision that rules out a change someone would likely propose. What the code, the README or the docs already show gets no row.
- A decision with weighed options or consequences for the design also gets a file `NNNN-title-with-dashes.md` in the [MADR 4.0.0 minimal format](https://github.com/adr/madr/blob/4.0.0/template/adr-template-minimal.md). Its row links the file, with the file's title as link text.
- A row that gets a file keeps its ID.
- Decisions aren't rewritten. A change of course gets a new ID, and the old row reads `Replaced by ADR-NNNN. ~~old decision~~`.
- A decision is discussed in its issue and lands with the pull request that implements it.
- A decision that goes back to an issue or a pull request ends with its number, linked with the full URL: `([#12](https://github.com/ivenos/proton_mail_forwarder/issues/12))`.
- `sh .github/scripts/decisions.sh` checks the table against the files.

### Releases

- Run the Release workflow with the new version, such as `1.5.0`, or leave it empty to take the version that the `Unreleased` heading names. It runs the tests, turns `Unreleased` into that version, tags the commit, publishes the image and builds a draft release with the notes from `CHANGELOG.md`.
- A prerelease such as `2.0.0-beta.1` or `2.0.0-rc.1` tags the commit without a section of its own. Its notes come from `Unreleased`, which the next release turns into its version.
- A tag pushed by hand builds the draft too, from the section of its version.
- `main` is always ready for a release. Work that shouldn't ship yet stays on a branch.
- An update of Alpine, Go or Proton Mail Bridge releases `main` on its own, without a draft.
- The Vulnerabilities workflow runs govulncheck on the last release every day. It releases `main` when the code of that release reaches a known vulnerability that `main` has fixed, even if `Unreleased` lists no dependency update. The run fails if `main` is affected too.
- These releases take the version that the `Unreleased` heading names, or the next patch version.
- If `Unreleased` has a `**Breaking:**` entry but names no version, or a prerelease is out, they wait for a release by hand and the run fails.
- Every release and every tag pushed by hand publishes the image to GHCR and Docker Hub, for amd64 and arm64. A release moves `latest`, a prerelease such as `v2.0.0-rc.1` does not. Commits on `main` publish `dev`.
- Every image carries an SBOM and a build provenance, and GitHub keeps a signed build provenance of it.
- A release updates the description on Docker Hub. The Docker Hub workflow updates it in between.
- Images build in this repository's own jobs, not with docker/github-builder.
- A published release is final. Its tag and files can't change.

### Dependencies

- [Renovate](https://docs.renovatebot.com/) opens the bumps and the fixes for known vulnerabilities. [Dependabot](https://docs.github.com/en/code-security/dependabot) stays off.
- Renovate merges every update on its own once CI passes, except for these, which the maintainer merges:
  - major updates, other than those of [GitHub Actions](https://docs.github.com/en/actions) and of tools that only build or test
  - minor updates of the base image, other than those of `alpine`
  - updates of `actions/attest`, `peter-evans/dockerhub-description` and `softprops/action-gh-release`
  - a package that replaces another
- Renovate opens lock file maintenance and updates of test tools only on Saturdays and Sundays.
- From the first release on, Renovate adds the bumps that reach users to the changelog under `Changed`, not GitHub Actions, test tools or lock file refreshes. The release adds the numbers of their pull requests. Other pull requests don't bump dependencies.
- GitHub Actions and base images stay on version tags, not commit SHAs or digests.
- A dependency that Renovate doesn't track goes into the changelog with `sh .github/scripts/changelog.sh dependency NAME FROM TO`.
- Renovate leaves the Proton modules alone, they follow Proton Mail Bridge.

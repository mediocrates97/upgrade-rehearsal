# Releasing

GitHub [Releases](https://github.com/mediocrates97/upgrade-rehearsal/releases)
are the changelog. GoReleaser generates notes from Conventional Commits,
grouped as Features, Fixes and Other. `docs`, `test`, `ci` and `chore`
commits are excluded from those notes.

## Versioning policy

The binary follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
Before 1.0, a minor release may break compatibility; the release notes must
call out each such change. Fixes to an existing release use the next patch
version. The manifest `apiVersion` and result `reportVersion` are separate
format versions. Changing the binary version does not automatically change
either format, and changing a format requires its own migration and notes.

## Before creating a tag

1. Merge all release changes through PRs. Switch to a clean `main` and run
   `git pull --ff-only`. Record `git rev-parse HEAD` in the release issue.
2. Confirm the latest CI run on that exact `main` commit is green, including
   `e2e`, `release-check` and `ci-ok`. Check the Actions run and paste its
   link and job results into the issue.
3. Run `make e2e` locally. If local Docker is unavailable, use the passing
   `e2e` job on that exact commit and record why local testing was skipped.
4. Read the README as a new user. Confirm every described command, target,
   report and installation method exists at that commit.
5. Run `gh issue list --state open --label blocked` and confirm there are no
   open blocked issues. Confirm the intended tag is absent locally and on
   GitHub. Paste all acceptance evidence into the release issue **before**
   tagging. Stop if any check fails.

For `v0.1.0`, create an annotated tag at the checked tip of `main`:

```sh
git switch main
git pull --ff-only
git tag -a v0.1.0 -m "Upgrade Rehearsal v0.1.0"
git push origin v0.1.0
```

The active `protect-release-tags` ruleset allows a new `v*` tag but blocks
updates and deletion. Never retag an existing version.

## What the tag workflow does

Only a `v*.*.*` tag push triggers `.github/workflows/release.yml`. Its single
job checks out full history, requires the tagged commit to be on `main`
history, runs unit, Docker integration and demo e2e tests, and runs the free
open-source GoReleaser. GoReleaser uploads six Linux, macOS and Windows
archives and `checksums.txt` to GitHub Releases. The workflow then uses
GitHub artifact attestations to sign provenance for the archive hashes.
It uses the built-in workflow token; no long-lived release secret is needed.

Watch the run with `gh run watch <run-id>`. After it succeeds, inspect
`gh release view v0.1.0` and verify a downloaded archive. This macOS arm64
example selects one line from the six-entry checksum file:

```sh
mkdir -p /tmp/rehearse-v0.1.0
gh release download v0.1.0 -R mediocrates97/upgrade-rehearsal \
  -p checksums.txt -p rehearse_0.1.0_darwin_arm64.tar.gz \
  -D /tmp/rehearse-v0.1.0
cd /tmp/rehearse-v0.1.0
grep '  rehearse_0.1.0_darwin_arm64.tar.gz$' checksums.txt | shasum -a 256 -c -
gh attestation verify rehearse_0.1.0_darwin_arm64.tar.gz \
  --repo mediocrates97/upgrade-rehearsal \
  --signer-workflow mediocrates97/upgrade-rehearsal/.github/workflows/release.yml
tar -xzf rehearse_0.1.0_darwin_arm64.tar.gz
./rehearse version
```

The checksum proves the download matches the published manifest. The
attestation verifies its digest and the named release workflow's identity.
Check that the release page lists all six archives and `checksums.txt`.

## If a release is bad

Do not delete or move the tag. File an issue, fix the cause through a PR,
and publish a new patch release such as `v0.1.1`. State the problem and the
replacement version in the new release notes, and point users to the new
release. A failed tag workflow follows the same patch-release path.

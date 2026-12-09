# Install Upgrade Rehearsal

rehearse is a single binary. Download the archive for your system from the [latest release](https://github.com/mediocrates97/upgrade-rehearsal/releases/latest), or install it with Go. The download commands below use the GitHub CLI. `uname -m` reports `x86_64` for `amd64` and `arm64` or `aarch64`
for `arm64` on macOS and Linux.

| System | Architecture | Archive |
|---|---|---|
| Linux | amd64 | `rehearse_${VERSION#v}_linux_amd64.tar.gz` |
| Linux | arm64 | `rehearse_${VERSION#v}_linux_arm64.tar.gz` |
| macOS | amd64 | `rehearse_${VERSION#v}_darwin_amd64.tar.gz` |
| macOS | arm64 | `rehearse_${VERSION#v}_darwin_arm64.tar.gz` |
| Windows | amd64 | `rehearse_<version>_windows_amd64.zip` |
| Windows | arm64 | `rehearse_<version>_windows_arm64.zip` |

## Download and verify an archive

Download the selected archive and `checksums.txt` from the release page, or
use the GitHub CLI. This example is for macOS arm64; substitute another
archive name from the table when needed:

```sh
VERSION=$(gh release view -R mediocrates97/upgrade-rehearsal --json tagName --jq .tagName)
ARCHIVE="rehearse_${VERSION#v}_darwin_arm64.tar.gz"
mkdir rehearse-install && cd rehearse-install
gh release download "$VERSION" -R mediocrates97/upgrade-rehearsal \
  -p checksums.txt -p "$ARCHIVE"
awk -v name="$ARCHIVE" '$2 == name { print }' checksums.txt | shasum -a 256 -c -
gh attestation verify "$ARCHIVE" \
  --repo mediocrates97/upgrade-rehearsal \
  --signer-workflow mediocrates97/upgrade-rehearsal/.github/workflows/release.yml
tar -xzf "$ARCHIVE"
./rehearse version
```

The checksum must say `OK`; stop if it does not. The attestation command
must exit successfully. On Linux, use `sha256sum -c -` instead of
`shasum -a 256 -c -`. After verification, copy `rehearse` to a directory
on your `PATH`, or invoke it from the extracted directory.

On Windows, download the selected ZIP and `checksums.txt` from the release
page. In PowerShell, substitute `arm64` if needed:

```powershell
$version = gh release view -R mediocrates97/upgrade-rehearsal --json tagName --jq .tagName
$archive = "rehearse_$($version.TrimStart('v'))_windows_amd64.zip"
gh release download $version -R mediocrates97/upgrade-rehearsal -p checksums.txt -p $archive
$checksumLines = @(Get-Content checksums.txt | Where-Object { ($_ -split '\s+', 3)[1] -eq $archive })
if ($checksumLines.Count -ne 1) { throw 'Archive is absent from checksums.txt' }
$expected = ($checksumLines[0] -split '\s+', 3)[0]
$actual = (Get-FileHash $archive -Algorithm SHA256).Hash
if ($actual -ine $expected) { throw 'Checksum mismatch' }
gh attestation verify $archive --repo mediocrates97/upgrade-rehearsal --signer-workflow mediocrates97/upgrade-rehearsal/.github/workflows/release.yml
Expand-Archive $archive -DestinationPath .
.\rehearse.exe version
```

Add the extracted binary's directory to your `PATH` if you want to run it
from elsewhere.

## Install with Go

With Go 1.27.4 or newer, install the latest published module from any
directory, including one without a checkout:

```sh
go install github.com/mediocrates97/upgrade-rehearsal/cmd/rehearse@latest
```

Go writes `rehearse` to `GOBIN` if set, otherwise to `$(go env GOPATH)/bin`.
Add that directory to `PATH` and run `rehearse version`. Use a release tag
instead of `@latest` to pin the exact version. This method compiles the
module locally; the release archive's checksum and attestation apply to the
downloaded archive, not to your local Go build. A `go install` binary can
show `unknown` for commit and build date because it was built outside the
release workflow.

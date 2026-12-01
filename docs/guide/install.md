# Install

Install the chart at each site, then the CLI on the operator's machine. [Requirements](#requirements) are below. The chart install is step 2 of [Getting started](../getting-started.md#2-install-the-chart).

## What a release publishes

| Artifact | Where |
|---|---|
| Helm chart | `oci://ghcr.io/takodotid/charts/strait` |
| Image, linux/amd64 and linux/arm64 | `ghcr.io/takodotid/strait` |
| CLI archives for Linux, macOS and Windows, amd64 and arm64, with `SHA256SUMS` | [GitHub releases](https://github.com/takodotid/strait/releases) |
| The CRDs, in one file: `strait-crds.yaml` | [GitHub releases](https://github.com/takodotid/strait/releases) |

## The latest release

The commands on these pages take the release from the variable `v`. This sets it to the latest release's tag, `vX.Y.Z`:

```sh
v=$(curl -fsSLo /dev/null -w '%{url_effective}' https://github.com/takodotid/strait/releases/latest)
v=${v##*/}
```

## Requirements

Each site needs Kubernetes 1.31 or later.

## The chart

Every value of the chart is in [values.yaml](../../deploy/helm/strait/values.yaml). The controller's memory is in [Sizing the controller](../sizing.md).

### Which image the chart runs

| Value | Effect on the image |
|---|---|
| `image.tag` and `image.digest` empty | The image that the chart's release pushed: `ghcr.io/takodotid/strait:X.Y.Z@sha256:...`. |
| `image.tag` set | That tag, without a digest. |
| `image.digest` set | That digest. |
| `image.repository` set, for a mirror | The mirror, with the release's digest while `image.tag` and `image.digest` are empty. Copy the image with its digest, for example with `crane copy` or `skopeo copy --all`. |

## The CLI

On Linux, here on amd64, with `v` set as in [The latest release](#the-latest-release):

```sh
base=https://github.com/takodotid/strait/releases/download/$v
f="strait_${v}_linux_amd64"
curl -fsSLO "$base/$f.tar.gz"
curl -fsSLO "$base/SHA256SUMS"
sha256sum --ignore-missing -c SHA256SUMS
tar -xzf "$f.tar.gz"
sudo install "$f/strait" "$f/kubectl-strait" /usr/local/bin/
```

The archive also holds the man pages in `man/man1/` and the skill document `SKILL.md`. Shell completion is in [The strait command](../reference/cli.md#shell-completion).

### On Windows

The Windows archive is a `.zip` with `strait.exe` and `kubectl-strait.exe`. Install it in PowerShell, here on amd64:

```powershell
$v = (Invoke-RestMethod https://api.github.com/repos/takodotid/strait/releases/latest).tag_name
$a = "strait_${v}_windows_amd64"
$url = "https://github.com/takodotid/strait/releases/download/$v"
Invoke-WebRequest "$url/$a.zip" -OutFile "$a.zip" -UseBasicParsing
Invoke-WebRequest "$url/SHA256SUMS" -OutFile SHA256SUMS -UseBasicParsing
$sum = (Get-Content SHA256SUMS | Where-Object { $_.EndsWith("  $a.zip") }).Split(" ")[0]
if ((Get-FileHash "$a.zip" -Algorithm SHA256).Hash -ne $sum) { throw "$a.zip does not match SHA256SUMS" }
Expand-Archive "$a.zip" -DestinationPath .
$bin = "$env:LOCALAPPDATA\Programs\strait"
New-Item -ItemType Directory -Force $bin | Out-Null
Copy-Item "$a\strait.exe", "$a\kubectl-strait.exe" $bin
```

Add that folder to `Path` once, then open a new terminal. Flags go after `strait`:

```powershell
strait version
kubectl plugin list
kubectl strait --context site-a status
```

How the CLI differs on Windows is in [The strait command](../reference/cli.md#on-windows).

## Verify a release

Each release is signed and attested.

- The image and the chart are signed with Sigstore, keyless, with the identity of the release's workflow.
- The CLI archives, the chart archive, `strait-crds.yaml` and `SHA256SUMS` carry GitHub artifact attestations.
- The chart records the digest of the image's index in the annotation `strait.tako.id/image-digest` ([RFC0007, Releases](../../rfcs/RFC0007.md#releases)). The index lists only the platform images, `linux/amd64` and `linux/arm64`.
- Each platform image carries its build's provenance (SLSA v1) and its SBOM (SPDX) as cosign attestations under the same identity.

Verify the chart and its image with [cosign](https://docs.sigstore.dev/cosign/verifying/verify/) 3, and an archive with the GitHub CLI. Set `v` to the release, as in [The latest release](#the-latest-release).

```sh
id="https://github.com/takodotid/strait/.github/workflows/release.yaml@refs/tags/$v"
issuer=https://token.actions.githubusercontent.com
cosign verify "ghcr.io/takodotid/charts/strait:${v#v}" \
  --certificate-identity "$id" --certificate-oidc-issuer "$issuer"
digest=$(helm show chart oci://ghcr.io/takodotid/charts/strait --version "${v#v}" \
  | sed -n 's|^  strait.tako.id/image-digest: ||p')
cosign verify "ghcr.io/takodotid/strait@$digest" \
  --certificate-identity "$id" --certificate-oidc-issuer "$issuer"
gh attestation verify "strait_${v}_linux_amd64.tar.gz" \
  --repo takodotid/strait --cert-identity "$id"
gh attestation verify SHA256SUMS \
  --repo takodotid/strait --cert-identity "$id"
```

Verify each platform image's provenance and SBOM. This needs `docker` and `jq` too. The platform images come from the index that the chart names:

```sh
for image in $(docker buildx imagetools inspect \
  "ghcr.io/takodotid/strait@$digest" --raw | jq -r '.manifests[].digest'); do
  cosign verify-attestation "ghcr.io/takodotid/strait@$image" --type slsaprovenance1 \
    --certificate-identity "$id" --certificate-oidc-issuer "$issuer" \
    >"provenance-${image#sha256:}.json"
  cosign verify-attestation "ghcr.io/takodotid/strait@$image" --type spdxjson \
    --certificate-identity "$id" --certificate-oidc-issuer "$issuer" \
    >"sbom-${image#sha256:}.json"
done
```

Each file holds the attestation as a DSSE envelope. This prints the provenance or the SBOM of one file. Replace `FILE` with the file:

```sh
jq '.payload | @base64d | fromjson | .predicate' FILE
```

To rebuild a CLI archive or the image from the release's tag and compare it with what the release published, see [Rebuild a release](../runbooks/rebuild.md).

## Upgrade

Upgrade one site at a time: see the [Upgrade runbook](../runbooks/upgrade.md).

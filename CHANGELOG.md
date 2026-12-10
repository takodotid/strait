# Changelog

Newest first. Every upgrade follows the [Upgrade](docs/runbooks/upgrade.md) runbook, with the steps that a release's own note adds.

## v1.6.2 (2026-12-10)

[Release](https://github.com/takodotid/strait/releases/tag/v1.6.2) · [Upgrade from v1.6.1](docs/runbooks/upgrade.md#steps)

- The `cnpg` role check connects over TLS wherever the controller runs. It sent plain text when the controller's container had `/tmp` or `/var/run/postgresql`, so a `pg_hba.conf` with only `hostssl` rules refused every check.
- The Kubernetes client libraries are 0.37.4, go-control-plane is 0.15.0, and the image builds on `golang:1.27.5`.

## v1.6.1 (2026-12-02)

[Release](https://github.com/takodotid/strait/releases/tag/v1.6.1) · [Upgrade from v1.6.0](docs/runbooks/upgrade.md#steps)

- The Kubernetes client libraries are 0.37.3, and the image builds on the current `golang:1.27.4`.
- The docs' commands read the latest release, as [The latest release](docs/guide/install.md#the-latest-release) shows.

## v1.6.0 (2026-11-24)

[Release](https://github.com/takodotid/strait/releases/tag/v1.6.0) · [Upgrade from v1.5.0](docs/runbooks/upgrade.md#160) · [Roll back](docs/runbooks/rollback.md#before-160)

- `SiteService.spec.policy.isolationTimeout`: in `Single` mode, a site that has read no peer for this long stops routing to its local member. Off unless set.
- `SiteService.spec.policy.connections: EndGateway` ends the connections through the gateway to a member that left the route, with the new `Import.spec.closed`. Off unless set.
- `SiteService.spec.plugin.cnpg.confirmRole` asks each local member's database whether it is in recovery, and counts a member whose answer differs, or that does not answer, as `Unknown`. Needs `cnpg.confirmRole.secretName`.
- Chart value `envoy.drainTimeSeconds`: how long Envoy keeps the connections of a removed or changed listener.
- `strait completion` prints shell completion for bash, zsh, fish and PowerShell, for `kubectl strait` too.
- `strait explain` prints in colour on a terminal.
- The documentation site, [strait.tako.id](https://strait.tako.id).

## v1.5.0 (2026-11-12)

[Release](https://github.com/takodotid/strait/releases/tag/v1.5.0) · [Upgrade from v1.4.0](docs/runbooks/upgrade.md#150) · [Roll back](docs/runbooks/rollback.md#before-150)

- With `networkPolicy.gateway.enabled`, the gateway's policy admits each source to the ports it uses only. New values `networkPolicy.gateway.ports` and `networkPolicy.gateway.wireGuardPorts`.
- The gateway agent filters the traffic of its WireGuard interfaces with nftables, and forwards none of it. A node that runs a gateway pod needs `nf_tables`.
- `SiteService` condition `DeclarationUnmatched`, with an event and a metric, when a declaration names no member.
- A peer's `Import` turns `Ready` `False`, `RemoteNotReady`, when the exporting site has not read the `Export`'s readiness within 30s.
- `strait validate` refuses what the API server refuses: an explicit `0s` lease duration, a `0` port, an empty Service type, and the items of a `kind: List`.
- The image's index lists the platform images only. Each carries its provenance and SBOM as cosign attestations, and rebuilds from the tag to its published digest ([Rebuild a release](docs/runbooks/rebuild.md)).

## v1.4.0 (2026-11-12)

[Release](https://github.com/takodotid/strait/releases/tag/v1.4.0) · [Upgrade from v1.3.2](docs/runbooks/upgrade.md#140) · [Roll back](docs/runbooks/rollback.md#before-140)

- `SiteLink` condition `EndpointsLimited` on a `direct` link with `endpointDirect`. `strait validate` warns about such a link without `endpointCIDRs`.
- The `Site` CRD refuses the gateway ports 8090, 8091 and 9901, where the gateway agent and Envoy's admin interface listen.
- The gateway agent's requests to the API server time out, so a hung request no longer holds a standby's takeover of the gateway Lease.
- A failed write of an `Import`'s Service or EndpointSlice is tried again every 2s, not with a backoff that grows to about 16 minutes.

## v1.3.2 (2026-11-10)

[Release](https://github.com/takodotid/strait/releases/tag/v1.3.2) · [Upgrade from v1.3.1](docs/runbooks/upgrade.md#steps)

- Runbooks: [Add or remove a site](docs/runbooks/peers.md), [Gateway handover](docs/runbooks/gateway-handover.md), and a partition that heals in [Site return](docs/runbooks/site-return.md). The binaries differ from 1.3.1 in their version only.

## v1.3.1 (2026-11-06)

[Release](https://github.com/takodotid/strait/releases/tag/v1.3.1) · [Upgrade from v1.3.0](docs/runbooks/upgrade.md#steps)

- `make dist` writes the same CLI archives, byte for byte, from one commit and one Go version. Archive entries belong to uid 0 and carry the commit's time.
- A gateway pod with no address yet logs at debug level, not as an error.

## v1.3.0 (2026-11-05)

[Release](https://github.com/takodotid/strait/releases/tag/v1.3.0) · [Upgrade from v1.2.1](docs/runbooks/upgrade.md#130) · [Roll back](docs/runbooks/rollback.md#before-130)

- `Site.spec.gateway.lease` sets the timing of the gateway Lease: 6s, 4s and 1s by default.
- Releases are signed, and the chart names its image by digest: [Verify a release](docs/guide/install.md#verify-a-release). New value `image.digest`.
- The gateway serves metrics. Optional PodMonitors and a PrometheusRule: [Metrics and alerts](docs/metrics.md). `Site` condition `GatewayConfig`, and `GatewayHandover` events.
- A pre-pull Job pulls the release's image before the controller stops (`controller.prePull`).
- `controller.namespaces` limits where the controller writes Services and EndpointSlices, and `controller.namespacedReads` what it reads and caches.
- `cnpg.enabled: false` turns off the controller's watch of CloudNativePG's kinds.
- The chart adds a PodDisruptionBudget for the gateway, scheduling values, and `helm.sh/resource-policy: keep` on the `Site`.
- A site whose own observations go stale publishes its members `Unknown`, `ObservationStale`.

## v1.2.1 (2026-11-05)

[Release](https://github.com/takodotid/strait/releases/tag/v1.2.1) · [Upgrade from v1.2.0](docs/runbooks/upgrade.md#steps) · [Roll back](docs/runbooks/rollback.md#before-121)

- Local `Cluster`s that name different primaries route nowhere, `DeclarationsDisagree`.
- On a `wireguard` link with an `endpoint`, the gateway drops a session whose peer has gone silent, so traffic resumes sooner after a handover at the other site.
- `strait validate` applies every rule of the CRDs. `strait links` adds the column `ENDPOINT-CIDRS`.
- Runbooks: [Roll back](docs/runbooks/rollback.md), [Site loss](docs/runbooks/site-loss.md), [Site return](docs/runbooks/site-return.md), [WireGuard key rotation](docs/runbooks/wireguard-key-rotation.md), [Not ready](docs/runbooks/not-ready.md).

## v1.2.0 (2026-11-04)

[Release](https://github.com/takodotid/strait/releases/tag/v1.2.0) · [Upgrade from v1.1.3](docs/runbooks/upgrade.md#120) · [Roll back](docs/runbooks/rollback.md#before-120)

- `SiteLink.spec.direct.endpointCIDRs` limits the addresses that endpoint-direct writes.
- `SiteService` condition `Applied`: `False`, with the error, when a decision was not written.
- In `Single` mode, a route switch never leaves two members' EndpointSlices in place at once.
- A gateway replica joins the Lease election only once its Envoy is ready, and the active replica steps down after 6s of Envoy not ready.

## v1.1.3 (2026-11-04)

[Release](https://github.com/takodotid/strait/releases/tag/v1.1.3) · [Upgrade from v1.1.2](docs/runbooks/upgrade.md#steps) · [Roll back](docs/runbooks/rollback.md#before-113)

- The controller releases its leader election Lease when it stops, so the next controller does not wait 15s for it.
- `Export`s and `Import`s created together no longer share a gateway port. A shared `status.gatewayPort` moves once.

## v1.1.2 (2026-11-04)

[Release](https://github.com/takodotid/strait/releases/tag/v1.1.2) · [Upgrade from v1.1.1](docs/runbooks/upgrade.md#steps)

- A controller start no longer logs a status write conflict on the `Site`, `Export` or `Import`. A real conflict logs at info level.

## v1.1.1 (2026-11-04)

[Release](https://github.com/takodotid/strait/releases/tag/v1.1.1) · [Upgrade from v1.1.0](docs/runbooks/upgrade.md#steps)

- After a controller start, a `SiteService`'s route reason is `AwaitingPeers` until the first poll of every peer has ended.
- Each health check of an import opens a new connection, so a new import no longer refuses connections while the peer's gateway updates.

## v1.1.0 (2026-11-02)

[Release](https://github.com/takodotid/strait/releases/tag/v1.1.0) · [Upgrade from v1.0.0](docs/runbooks/upgrade.md#steps)

- CLI archives for Windows, amd64 and arm64: [On Windows](docs/guide/install.md#on-windows).

## v1.0.0 (2026-11-02)

[Release](https://github.com/takodotid/strait/releases/tag/v1.0.0) · [Upgrade from v0.1.x](docs/runbooks/upgrade.md#from-01-to-10)

- The API is `strait.tako.id/v1`. `strait.tako.id/v1alpha1` is still served, deprecated, with the same schema.
- `Import.spec.port` gives a hand-written `Import` a Service of its own.
- The gateway Services take `loadBalancerSourceRanges`, `allocateLoadBalancerNodePorts` and `externalTrafficPolicy`.
- `SiteService.spec.policy.startupHold` keeps `Single` mode from routing to a local member after a controller start, until every site with a member has been read once.
- `strait version`, and the controller's version in `strait status`.

## v0.1.1 (2026-10-27)

[Release](https://github.com/takodotid/strait/releases/tag/v0.1.1)

- The release attaches the CRDs as `strait-crds.yaml`. Helm installs CRDs on the first install only, so apply them before `helm upgrade`.

## v0.1.0 (2026-10-27)

[Release](https://github.com/takodotid/strait/releases/tag/v0.1.0)

- The first release.

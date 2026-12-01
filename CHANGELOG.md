# Changelog

Each release's assets and date: [GitHub releases](https://github.com/takodotid/strait/releases). Every upgrade follows the [Upgrade](docs/runbooks/upgrade.md) runbook, with the steps that a release's own note adds.

## [1.6.0](https://github.com/takodotid/strait/releases/tag/v1.6.0)

- `SiteService.spec.policy.isolationTimeout`: in `Single` mode, a site that has read no peer for this long stops routing to its local member. Off unless set.
- `SiteService.spec.policy.connections: EndGateway` ends the connections through the gateway to a member that left the route, with the new `Import.spec.closed`. Off unless set.
- `SiteService.spec.plugin.cnpg.confirmRole` asks each local member's database whether it is in recovery, and counts a member whose answer differs, or that does not answer, as `Unknown`. Needs `cnpg.confirmRole.secretName`.
- Chart value `envoy.drainTimeSeconds`: how long Envoy keeps the connections of a removed or changed listener.
- `strait completion` prints shell completion for bash, zsh, fish and PowerShell, for `kubectl strait` too.
- `strait explain` prints in colour on a terminal.
- The documentation site, [strait.tako.id](https://strait.tako.id).

Upgrade: [Notes by version, 1.6.0](docs/runbooks/upgrade.md#160). Roll back: [Before 1.6.0](docs/runbooks/rollback.md#before-160).

## [1.5.0](https://github.com/takodotid/strait/releases/tag/v1.5.0)

- With `networkPolicy.gateway.enabled`, the gateway's policy admits each source to the ports it uses only. New values `networkPolicy.gateway.ports` and `networkPolicy.gateway.wireGuardPorts`.
- The gateway agent filters the traffic of its WireGuard interfaces with nftables, and forwards none of it. A node that runs a gateway pod needs `nf_tables`.
- `SiteService` condition `DeclarationUnmatched`, with an event and a metric, when a declaration names no member.
- A peer's `Import` turns `Ready` `False`, `RemoteNotReady`, when the exporting site has not read the `Export`'s readiness within 30s.
- `strait validate` refuses what the API server refuses: an explicit `0s` lease duration, a `0` port, an empty Service type, and the items of a `kind: List`.
- The image's index lists the platform images only. Each carries its provenance and SBOM as cosign attestations, and rebuilds from the tag to its published digest ([Rebuild a release](docs/runbooks/rebuild.md)).

Upgrade: [Notes by version, 1.5.0](docs/runbooks/upgrade.md#150). Roll back: [Before 1.5.0](docs/runbooks/rollback.md#before-150).

## [1.4.0](https://github.com/takodotid/strait/releases/tag/v1.4.0)

- `SiteLink` condition `EndpointsLimited` on a `direct` link with `endpointDirect`. `strait validate` warns about such a link without `endpointCIDRs`.
- The `Site` CRD refuses the gateway ports 8090, 8091 and 9901, where the gateway agent and Envoy's admin interface listen.
- The gateway agent's requests to the API server time out, so a hung request no longer holds a standby's takeover of the gateway Lease.
- A failed write of an `Import`'s Service or EndpointSlice is tried again every 2s, not with a backoff that grows to about 16 minutes.

Upgrade: [Notes by version, 1.4.0](docs/runbooks/upgrade.md#140). Roll back: [Before 1.4.0](docs/runbooks/rollback.md#before-140).

## [1.3.2](https://github.com/takodotid/strait/releases/tag/v1.3.2)

- Runbooks: [Add or remove a site](docs/runbooks/peers.md), [Gateway handover](docs/runbooks/gateway-handover.md), and a partition that heals in [Site return](docs/runbooks/site-return.md). The binaries differ from 1.3.1 in their version only.

Upgrade: the [steps](docs/runbooks/upgrade.md#steps), nothing more.

## [1.3.1](https://github.com/takodotid/strait/releases/tag/v1.3.1)

- `make dist` writes the same CLI archives, byte for byte, from one commit and one Go version. Archive entries belong to uid 0 and carry the commit's time.
- A gateway pod with no address yet logs at debug level, not as an error.

Upgrade: the [steps](docs/runbooks/upgrade.md#steps), nothing more.

## [1.3.0](https://github.com/takodotid/strait/releases/tag/v1.3.0)

- `Site.spec.gateway.lease` sets the timing of the gateway Lease: 6s, 4s and 1s by default.
- Releases are signed, and the chart names its image by digest: [Verify a release](docs/guide/install.md#verify-a-release). New value `image.digest`.
- The gateway serves metrics. Optional PodMonitors and a PrometheusRule: [Metrics and alerts](docs/metrics.md). `Site` condition `GatewayConfig`, and `GatewayHandover` events.
- A pre-pull Job pulls the release's image before the controller stops (`controller.prePull`).
- `controller.namespaces` limits where the controller writes Services and EndpointSlices, and `controller.namespacedReads` what it reads and caches.
- `cnpg.enabled: false` turns off the controller's watch of CloudNativePG's kinds.
- The chart adds a PodDisruptionBudget for the gateway, scheduling values, and `helm.sh/resource-policy: keep` on the `Site`.
- A site whose own observations go stale publishes its members `Unknown`, `ObservationStale`.

Upgrade: [Notes by version, 1.3.0](docs/runbooks/upgrade.md#130). Roll back: [Before 1.3.0](docs/runbooks/rollback.md#before-130).

## [1.2.1](https://github.com/takodotid/strait/releases/tag/v1.2.1)

- Local `Cluster`s that name different primaries route nowhere, `DeclarationsDisagree`.
- On a `wireguard` link with an `endpoint`, the gateway drops a session whose peer has gone silent, so traffic resumes sooner after a handover at the other site.
- `strait validate` applies every rule of the CRDs. `strait links` adds the column `ENDPOINT-CIDRS`.
- Runbooks: [Roll back](docs/runbooks/rollback.md), [Site loss](docs/runbooks/site-loss.md), [Site return](docs/runbooks/site-return.md), [WireGuard key rotation](docs/runbooks/wireguard-key-rotation.md), [Not ready](docs/runbooks/not-ready.md).

Upgrade: the [steps](docs/runbooks/upgrade.md#steps), nothing more. Roll back: [Before 1.2.1](docs/runbooks/rollback.md#before-121).

## [1.2.0](https://github.com/takodotid/strait/releases/tag/v1.2.0)

- `SiteLink.spec.direct.endpointCIDRs` limits the addresses that endpoint-direct writes.
- `SiteService` condition `Applied`: `False`, with the error, when a decision was not written.
- In `Single` mode, a route switch never leaves two members' EndpointSlices in place at once.
- A gateway replica joins the Lease election only once its Envoy is ready, and the active replica steps down after 6s of Envoy not ready.

Upgrade: [Notes by version, 1.2.0](docs/runbooks/upgrade.md#120). Roll back: [Before 1.2.0](docs/runbooks/rollback.md#before-120).

## [1.1.3](https://github.com/takodotid/strait/releases/tag/v1.1.3)

- The controller releases its leader election Lease when it stops, so the next controller does not wait 15s for it.
- `Export`s and `Import`s created together no longer share a gateway port. A shared `status.gatewayPort` moves once.

Upgrade: the [steps](docs/runbooks/upgrade.md#steps), nothing more. Roll back: [Before 1.1.3](docs/runbooks/rollback.md#before-113).

## [1.1.2](https://github.com/takodotid/strait/releases/tag/v1.1.2)

- A controller start no longer logs a status write conflict on the `Site`, `Export` or `Import`. A real conflict logs at info level.

Upgrade: the [steps](docs/runbooks/upgrade.md#steps), nothing more.

## [1.1.1](https://github.com/takodotid/strait/releases/tag/v1.1.1)

- After a controller start, a `SiteService`'s route reason is `AwaitingPeers` until the first poll of every peer has ended.
- Each health check of an import opens a new connection, so a new import no longer refuses connections while the peer's gateway updates.

Upgrade: the [steps](docs/runbooks/upgrade.md#steps), nothing more.

## [1.1.0](https://github.com/takodotid/strait/releases/tag/v1.1.0)

- CLI archives for Windows, amd64 and arm64: [On Windows](docs/guide/install.md#on-windows).

Upgrade: the [steps](docs/runbooks/upgrade.md#steps), nothing more.

## [1.0.0](https://github.com/takodotid/strait/releases/tag/v1.0.0)

- The API is `strait.tako.id/v1`. `strait.tako.id/v1alpha1` is still served, deprecated, with the same schema.
- `Import.spec.port` gives a hand-written `Import` a Service of its own.
- The gateway Services take `loadBalancerSourceRanges`, `allocateLoadBalancerNodePorts` and `externalTrafficPolicy`.
- `SiteService.spec.policy.startupHold` keeps `Single` mode from routing to a local member after a controller start, until every site with a member has been read once.
- `strait version`, and the controller's version in `strait status`.

Upgrade: [From 0.1 to 1.0](docs/runbooks/upgrade.md#from-01-to-10).

## [0.1.1](https://github.com/takodotid/strait/releases/tag/v0.1.1)

- The release attaches the CRDs as `strait-crds.yaml`. Helm installs CRDs on the first install only, so apply them before `helm upgrade`.

## [0.1.0](https://github.com/takodotid/strait/releases/tag/v0.1.0)

- The first release.

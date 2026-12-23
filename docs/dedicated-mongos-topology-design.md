# Dedicated Mongos Topology — CRD design (CLOUDP-406141)

Design for a `MongosTopology` kind so AKO users can manage the dedicated mongos
tier required for 1M concurrent connections
([CLOUDP-406141](https://jira.mongodb.org/browse/CLOUDP-406141), parent
[CLOUDP-374775](https://jira.mongodb.org/browse/CLOUDP-374775)).

Updated after the review discussion: AKO will ship this CRD against the
**preview Atlas API**, using the preview SDK pinned to a fixed commit, per the
agreement with the maintainers. The stable-API promotion is no longer a
prerequisite for the first release.

## Status

The Admin API resource is in private preview
(`/api/atlas/v2/groups/{groupId}/mongosTopologies[/{clusterName}]`, media type
`application/vnd.atlas.preview+json`, spec owner: Atlas Clusters Security III).
Per the maintainer decision, AKO will:

- Pin `github.com/mongodb/atlas-sdk-go` at a fixed `dev-latest` commit. The
  preview SDK on that branch carries the full typed `MongosTopology` client
  (create/get/update/delete/list) and sends the preview media type.
- Keep every other CRD on the dated stable SDK
  (`go.mongodb.org/atlas-sdk/v20250312029`). AKO's client-set design supports
  several SDK versions side by side; this CRD is the only one on the preview
  client.
- Ship the CRD in a normal AKO release. The restriction lives in the release
  notes: the resource is only usable by projects with access to the Atlas
  private preview. Atlas rejects unauthorized calls with
  `DEDICATED_MONGOS_FEATURE_NOT_ENABLED`, which the controller surfaces as a
  status condition.
- Promote to the regular dated stable SDK once the dedicated mongos API
  graduates to a stable version: swap the pin for the stable tag, regenerate,
  rerun lifecycle tests. The CRD shape is not expected to change.

Automation guardrails, so the weekly SDK bump automation leaves the preview
entry alone:

- `scripts/update-sdk.sh` blind-seds the dated module string
  (`go.mongodb.org/atlas-sdk/v2025...`). The preview entry uses a different
  module path (`github.com/mongodb/atlas-sdk-go`) and is untouched by the sed.
- The generator spec input for the preview entry must not be the stable SDK
  checkout's spec, which has no `mongosTopologies` paths. The PR commits a
  snapshot of the dev-latest `atlas-api-transformed.yaml` (e.g.
  `crd2go/specs/mongos-topologies-preview.yaml`) and points the preview
  `openapi` entry's `path:` at it. The pinned SDK commit and the pinned spec
  snapshot are bumped together, by hand, only when we choose to.
- The weekly `make clean gen-crds` run does not set `EXPERIMENTAL=1`, so
  experimental regeneration is unaffected. The preview SDK entry should not be
  added to `openapi2crd.yaml` (the public generated config).

## Proposed kind

Group `atlas.generated.experimental.mongodb.com`, version `v1`,
kind `MongosTopology`, short name `amt`, following the FlexCluster pattern in
`crd2go/openapi2crd.experimental.yaml`. Open question for reviewers: ship in
the experimental group (requires an experimental operator build) or the standard
generated group `atlas.generated.mongodb.com/v1` so a regular release carries
it; the SDK client-set works either way.

```yaml
- gvk:
    version: v1
    kind: MongosTopology
    group: atlas.generated.experimental.mongodb.com
  categories:
    - atlas
  shortNames:
    - amt
  mappings:
    - majorVersion: vpreview
      openAPIRef:
        name: vpreview
      parameters:
        path:
          name: '/api/atlas/v2/groups/{groupId}/mongosTopologies'
          verb: post
        references:
          - *groupRef
      entry:
        schema: 'MongosTopologyCreateRequest'
        filters:
          skipProperties:
            - $.effectiveAutoScaling
            - $.effectiveInstanceSize
            - $.effectiveRegionPlacements
            - $.status
      status:
        schema: 'MongosTopologyResponse'
        filters:
          skipProperties:
            - $.autoScaling
            - $.clusterName
            - $.instanceSize
            - $.regionPlacements
```

Resulting user-facing shape:

```yaml
apiVersion: atlas.generated.experimental.mongodb.com/v1
kind: MongosTopology
metadata:
  name: my-sharded-cluster
spec:
  clusterName: my-sharded-cluster   # references Cluster (ac), keys the API resource
  instanceSize: M30
  autoScaling:
    enabled: true
    maxInstanceSize: M80
    scaleOutThreshold: 0.75
  regionPlacements:
    - providerName: AWS
      regionName: US_EAST_1
      nodeCount: 2
      autoScaling:
        minNodeCount: 2
        maxNodeCount: 10
status:
  status: ACTIVE                     # PENDING_CLUSTER_CREATION | CREATING | UPDATING | ACTIVE
  effectiveInstanceSize: M40
  effectiveRegionPlacements: [...]
  effectiveAutoScaling: {...}
```

Staging: the API accepts a topology for a cluster that does not exist yet
(`PENDING_CLUSTER_CREATION`), so users can apply `MongosTopology` and `Cluster`
in any order. The scaffolder's reference machinery handles the ordering the same
way it does for `Cluster` → `Group`.

## Design decisions (updated from review)

1. **Deletion semantics — deletion protection, matching AKO convention.**
   API delete transitions the cluster back to colocated mongos; it does not
   delete the cluster. AKO follows its standard deletion-protection model:
   - Protection **on** (the default, or the operator-wide flag): deleting the
     K8s object makes the operator *forget* the resource. No Atlas API call is
     made; the dedicated mongos tier keeps running in Atlas unmanaged.
     Same behavior as `Cluster` and `FlexCluster`
     (`customresource.IsResourcePolicyKeepOrDefault`).
   - Protection **off** (`mongodb.com/atlas-resource-policy` unset and the
     operator flag disabled): deleting the K8s object calls the topology
     DELETE endpoint. For an attached topology, Atlas transitions the cluster
     back to *colocated mongos*: routers move back onto the existing shard
     hosts and the separate router fleet is retired. The cluster and its data
     are untouched; connection strings keep working. For a staged topology
     (`PENDING_CLUSTER_CREATION`), Atlas drops the pending configuration.
     Atlas returns `204` when it accepts the removal; the router transition
     completes asynchronously afterwards.
2. **Validation — CEL, no webhook.** AKO has existing CEL support with unit
   testing of expressions; a webhook would be a new component we do not need.
   CEL covers the rules involving multiple fields on this resource. Provider
   values are enforced by the schema enum (see below), so no CEL is needed for
   that.
3. **Provider support — enum from the API contract.** `providerName` stays an
   enum sourced from the API spec AKO ships against (the preview snapshot
   today: AWS only). AKO will support each cloud provider as Atlas adds it to
   the contract: the enum widens when we bump the pinned spec/SDK, no CRD
   redesign. Eligibility of a specific provider/region/project is Atlas's
   decision at reconcile time; AKO surfaces a rejection in the status
   condition. Accepting a provider value in the CRD does not mean Atlas
   supports it yet; release notes will list verified providers.
4. **Conflict handling — confirmed.** `MONGOS_TOPOLOGY_TRANSITION_IN_PROGRESS`
   (409) maps to a status condition plus requeue, not an error.
   `RESOURCE_ALREADY_EXISTS` on create re-reads the topology and follows AKO's
   ownership/adoption rules.
5. **Naming — confirmed.** Kind `MongosTopology`, short name `amt`.

## Implementation plan

1. Pin the preview SDK at a fixed commit in `go.mod`.
2. Add the preview `openapi` entry + `MongosTopology` gvk mapping to
   `crd2go/openapi2crd.experimental.yaml`, with the committed spec snapshot.
3. Regenerate under `EXPERIMENTAL=1` (CRDs, types, controller scaffolding,
   RBAC).
4. Controller semantics: conditions from the topology `status` (only `ACTIVE`
   is ready), 409 requeue, deletion protection per above, feature-flag error
   surfaced as a condition.
5. Tests: handler unit tests with the SDK mock client; lifecycle tests against
   an entitled Atlas project.
6. Release notes: requires Atlas private preview access.

## What is intentionally not in this PR

- No generated CRD/model/controller code yet: this PR is the design record.
  The implementation PR follows once the design is approved.

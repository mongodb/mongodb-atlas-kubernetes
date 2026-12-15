# Dedicated Mongos Topology — CRD design (CLOUDP-406141)

Early design review for adding a `MongosTopology` kind so AKO users can manage
the dedicated mongos tier required for 1M concurrent connections
([CLOUDP-406141](https://jira.mongodb.org/browse/CLOUDP-406141)).

Full scope plan: [CLOUDP-406141-ako-dedicated-mongos-plan.md](https://github.com/mongodb/mms/blob/master/CLOUDP-406141-ako-dedicated-mongos-plan.md)
(internal). This PR carries the design for review only. No generated code yet.

## Status

The Admin API resource exists as a preview
(`/api/atlas/v2/groups/{groupId}/mongosTopologies[/{clusterName}]`, media type
`application/vnd.atlas.preview+json`, spec owner: Atlas Clusters Security III).
AKO's generated pipeline consumes dated stable SDKs only, and `atlas-sdk-go`
has no client for the preview. The prerequisite chain is:

1. Promote `mongos-topologies` to a stable dated version in mms.
2. New dated release of `atlas-sdk-go` with the generated client.
3. SDK bump in AKO, then the mapping below regenerates cleanly.

## Proposed kind

Group `atlas.generated.experimental.mongodb.com`, version `v1`,
kind `MongosTopology`, short name `amt`, following the FlexCluster pattern in
`crd2go/openapi2crd.experimental.yaml`:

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
    - majorVersion: v<dated-stable>
      openAPIRef:
        name: v<dated-stable>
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

## Decisions this PR asks reviewers to make

1. **Delete semantics.** API delete transitions the cluster back to colocated
   mongos; it does not delete the cluster. Recommendation: block K8s-object
   deletion on the first cut (matches the UI guard in CLOUDP-486607) until
   colocated-transition UX is settled. Alternative: delete = transition, with a
   prominent condition and release-note warning.
2. **Conflict handling.** The API returns 409 while the cluster is mid-transition.
   Recommendation: map to a condition plus requeue, not an error.
3. **Validation.** Recommendation: webhook or CEL validation for sharded clusters
   only and `providerName: AWS` only (the API rejects Azure/GCP today,
   CLOUDP-486262 context), plus rejecting M10/M20 shard nodes with a dedicated
   tier (CLOUDP-480022).
4. **Naming.** Kind `MongosTopology`, short name `amt` — open to alternatives.

## What is intentionally not in this PR

- No generated CRD/model/controller code: regeneration needs the stable dated SDK.
- No controller semantics beyond the scaffold: handled in the follow-up
  implementation PR after the SDK bump.

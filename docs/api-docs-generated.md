# API Reference

Packages:

- [atlas.generated.mongodb.com/v1](#atlasgeneratedmongodbcomv1)

# atlas.generated.mongodb.com/v1

Resource Types:

- [Cluster](#cluster)

- [DatabaseUser](#databaseuser)

- [FlexCluster](#flexcluster)

- [Group](#group)

- [IPAccessListEntry](#ipaccesslistentry)




## Cluster
<sup><sup>[↩ Parent](#atlasgeneratedmongodbcomv1 )</sup></sup>






A cluster, managed by the MongoDB Kubernetes Atlas Operator.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>atlas.generated.mongodb.com/v1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>Cluster</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#clusterspec">spec</a></b></td>
        <td>object</td>
        <td>
          Specification of the cluster supporting the following versions:

- v20250312

At most one versioned spec can be specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.v20250312.groupId) && has(self.connectionSecretRef)) || (!has(self.v20250312.groupId)): spec.connectionSecretRef must be set if spec.v20250312.groupId is set.</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatus">status</a></b></td>
        <td>object</td>
        <td>
          Most recently observed read-only status of the cluster for the specified resource version. This data may not be up to date and is populated by the system. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec
<sup><sup>[↩ Parent](#cluster)</sup></sup>



Specification of the cluster supporting the following versions:

- v20250312

At most one versioned spec can be specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterspecconnectionsecretref">connectionSecretRef</a></b></td>
        <td>object</td>
        <td>
          SENSITIVE FIELD

Reference to a secret containing the credentials to setup the connection to Atlas.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312">v20250312</a></b></td>
        <td>object</td>
        <td>
          The spec of the cluster resource for version v20250312.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.groupId) && !has(self.groupRef)) || (!has(self.groupId) && has(self.groupRef)): groupId and groupRef are mutually exclusive; only one of them can be set</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.connectionSecretRef
<sup><sup>[↩ Parent](#clusterspec)</sup></sup>



SENSITIVE FIELD

Reference to a secret containing the credentials to setup the connection to Atlas.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the secret containing the Atlas credentials.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312
<sup><sup>[↩ Parent](#clusterspec)</sup></sup>



The spec of the cluster resource for version v20250312.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterspecv20250312entry">entry</a></b></td>
        <td>object</td>
        <td>
          The entry fields of the cluster resource spec. These fields can be set for creating and updating clusters.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupId</b></td>
        <td>string</td>
        <td>
          Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.

**NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.<br/>
          <br/>
            <i>Validations</i>:<li>self == oldSelf: groupId cannot be modified after creation</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312groupref">groupRef</a></b></td>
        <td>object</td>
        <td>
          A reference to a "Group" resource.
The value of "$.status.v20250312.id" will be used to set "groupId".
Mutually exclusive with the "groupId" property.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry
<sup><sup>[↩ Parent](#clusterspecv20250312)</sup></sup>



The entry fields of the cluster resource spec. These fields can be set for creating and updating clusters.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>acceptDataRisksAndForceReplicaSetReconfig</b></td>
        <td>string</td>
        <td>
          If reconfiguration is necessary to regain a primary due to a regional outage, submit this field alongside your topology reconfiguration to request a new regional outage resistant topology. Forced reconfigurations during an outage of the majority of electable nodes carry a risk of data loss if replicated writes (even majority committed writes) have not been replicated to the new primary node. MongoDB Atlas docs contain more information. To proceed with an operation which carries that risk, set `acceptDataRisksAndForceReplicaSetReconfig` to the current date. This parameter expresses its value in the ISO 8601 timestamp format in UTC.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>adaptiveCapacity</b></td>
        <td>string</td>
        <td>
          Governs adaptive capacity behavior of nodes in clusters on providers that support fallback hardware, including those providers' nodes in multi-cloud clusters. Adaptive capacity enables fallback hardware selection when the primary instance family is unavailable. ``ENABLED`` means the cluster explicitly opts in to adaptive capacity. ``DISABLED`` means the cluster explicitly opts out; the cluster receives capacity errors instead of being placed on fallback hardware. ``null`` means the field is unset; clusters use adaptive capacity by default on a provider that supports it.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312entryadvancedconfiguration">advancedConfiguration</a></b></td>
        <td>object</td>
        <td>
          Group of settings that configures a subset of the advanced configuration details.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>backupEnabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether Atlas backs up the cluster.

On Atlas Core clusters, dedicated clusters use [Cloud Backups](https://www.mongodb.com/docs/atlas/backup/cloud-backup/overview/) and Flex clusters use [Flex Cluster Backups](https://www.mongodb.com/docs/atlas/backup/cloud-backup/flex-cluster-backup/). Default value is `false`. For clusters that use local [NVMe SSDs](https://www.mongodb.com/docs/atlas/manage-clusters/#nvme-storage) for storage, you can't disable backup, so you must set `backupEnabled` to `true`.

On Atlas Infinite clusters, the `backupEnabled` flag controls Additional Backup Retention, not whether backups run. To retain snapshots beyond the 24-hour window, set `backupEnabled` to `true`. For Atlas Infinite clusters, continuous cloud backups are enabled by default, always run, and include a 24-hour window in which you can restore to any point in time. Atlas then applies your snapshot retention policies. To keep only the included window under an Atlas-managed retention policy that you can't edit, set `backupEnabled` to `false`. A cluster covered by a Data Protection policy has this flag set to `true` regardless of the requested value. Default value is `true`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312entrybiconnector">biConnector</a></b></td>
        <td>object</td>
        <td>
          Settings needed to configure the MongoDB Connector for Business Intelligence for this cluster.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>clusterType</b></td>
        <td>string</td>
        <td>
          Configuration of nodes that comprise the cluster. Possible values are `REPLICASET`, `SHARDED`, and `GEOSHARDED`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>configServerManagementMode</b></td>
        <td>string</td>
        <td>
          Config Server Management Mode for creating or updating a sharded cluster. When configured as `ATLAS_MANAGED`, Atlas may automatically switch the cluster's config server type for optimal performance and savings. When configured as `FIXED_TO_DEDICATED`, the cluster will always use a dedicated config server.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>configServerType</b></td>
        <td>string</td>
        <td>
          Describes a sharded cluster's config server type. Possible values are `DEDICATED` and `EMBEDDED`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>databaseEdition</b></td>
        <td>string</td>
        <td>
          Available in Public Preview: Optional field that indicates whether your cluster will be Atlas INFINITE or CORE. You can set it only when you create the cluster, or when you upgrade a Free or Flex cluster to a dedicated cluster. This value is immutable once the dedicated cluster exists; attempting to change it on an update request returns an error. Possible values are `CORE` and `INFINITE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskWarmingMode</b></td>
        <td>string</td>
        <td>
          Disk warming mode selection. Possible values are `FULLY_WARMED` and `VISIBLE_EARLIER`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>effectiveDatabaseEdition</b></td>
        <td>string</td>
        <td>
          Available in Public Preview: Field that represents whether your cluster is Atlas INFINITE or CORE. This is read-only and always returned in the response. It reflects the actual cluster state. This value matches `databaseEdition` if it was set, otherwise it reflects the default database edition assigned to the cluster. Possible values are `CORE` and `INFINITE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>encryptionAtRestProvider</b></td>
        <td>string</td>
        <td>
          Cloud service provider that manages your customer keys to provide an additional layer of encryption at rest for the cluster. To enable customer key management for encryption at rest, the cluster `replicationSpecs[n].regionConfigs[m].{type}Specs.instanceSize` setting must be `M10` or higher and `"backupEnabled" : false` or omitted entirely. Possible values are `NONE`, `AWS`, `AZURE`, and `GCP`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>globalClusterSelfManagedSharding</b></td>
        <td>boolean</td>
        <td>
          Set this field to configure the Sharding Management Mode when creating a new Global Cluster.

When set to false, the management mode is set to Atlas-Managed Sharding. This mode fully manages the sharding of your Global Cluster and is built to provide a seamless deployment experience.

When set to true, the management mode is set to Self-Managed Sharding. This mode leaves the management of shards in your hands and is built to provide an advanced and flexible deployment experience.

This setting cannot be changed once the cluster is deployed.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312entrylabelsindex">labels</a></b></td>
        <td>[]object</td>
        <td>
          Deprecated: Cluster labels will be removed in a future release. We strongly recommend that you use Resource Tags instead.

Collection of key-value pairs between 1 to 255 characters in length that tag and categorize the cluster. The MongoDB Cloud console doesn't display your labels.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312entrymongodbemployeeaccessgrant">mongoDBEmployeeAccessGrant</a></b></td>
        <td>object</td>
        <td>
          MongoDB employee granted access level and expiration for a cluster.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>mongoDBMajorVersion</b></td>
        <td>string</td>
        <td>
          MongoDB major version of the cluster. Set to the binary major version. 

On creation: Choose from the available versions of MongoDB, or leave unspecified for the current recommended default in the MongoDB Cloud platform. The recommended version is a recent Long Term Support version. The default is not guaranteed to be the most recently released version throughout the entire release cycle. For versions available in a specific project, see the linked documentation or use the API endpoint for [project LTS versions endpoint](#tag/Projects/operation/getProjectLtsVersions).

 On update: Increase version only by 1 major version at a time. If the cluster is pinned to a MongoDB feature compatibility version exactly one major version below the current MongoDB version, the MongoDB version can be downgraded to the previous major version.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Human-readable label that identifies the cluster.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>paused</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether the cluster is paused.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>pitEnabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether the cluster uses continuous cloud backups.

For Atlas Infinite clusters, continuous cloud backups always run. Omit this field or set it to `true`. Setting it to `false` returns an invalid attribute error.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>redactClientLogData</b></td>
        <td>boolean</td>
        <td>
          Enable or disable log redaction.

This setting configures the ``mongod`` or ``mongos`` to redact any document field contents from a message accompanying a given log event before logging. This prevents the program from writing potentially sensitive data stored on the database to the diagnostic log. Metadata such as error or operation codes, line numbers, and source file names are still visible in the logs.

Use ``redactClientLogData`` in conjunction with Encryption at Rest and TLS/SSL (Transport Encryption) to assist compliance with regulatory requirements.

*Note*: changing this setting on a cluster will trigger a rolling restart as soon as the cluster is updated.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>replicaSetScalingStrategy</b></td>
        <td>string</td>
        <td>
          Set this field to configure the replica set scaling mode for your cluster.

By default, Atlas scales under `WORKLOAD_TYPE`. This mode allows Atlas to scale your analytics nodes in parallel to your operational nodes.

When configured as `SEQUENTIAL`, Atlas scales all nodes sequentially. This mode is intended for steady-state workloads and applications performing latency-sensitive secondary reads.

When configured as `NODE_TYPE`, Atlas scales your electable nodes in parallel with your read-only and analytics nodes. This mode is intended for large, dynamic workloads requiring frequent and timely cluster tier scaling. This is the fastest scaling strategy, but it might impact latency of workloads when performing extensive secondary reads.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312entryreplicationspecsindex">replicationSpecs</a></b></td>
        <td>[]object</td>
        <td>
          List of settings that configure your cluster regions. This array has one object per shard representing node configurations in each shard. For replica sets there is only one object representing node configurations.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>retainBackups</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether the cluster retains backups.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>rootCertType</b></td>
        <td>string</td>
        <td>
          Root Certificate Authority that MongoDB Atlas cluster uses. MongoDB Cloud supports Internet Security Research Group. Possible values are `ISRGROOTX1`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312entrysearchautomigration">searchAutoMigration</a></b></td>
        <td>object</td>
        <td>
          Configuration for automatically adding Dedicated Search Nodes on eligible Atlas Infinite clusters. This setting has no effect on Atlas Core clusters.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312entrytagsindex">tags</a></b></td>
        <td>[]object</td>
        <td>
          List that contains key-value pairs between 1 to 255 characters in length for tagging and categorizing the cluster.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>terminationProtectionEnabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether termination protection is enabled on the cluster. If set to `true`, MongoDB Cloud won't delete the cluster. If set to `false`, MongoDB Cloud will delete the cluster.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>useAwsTimeBasedSnapshotCopyForFastInitialSync</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether AWS time-based snapshot copies will be used instead of slower standard snapshot copies during fast Atlas cross-region initial syncs. This flag is only relevant for clusters containing AWS nodes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>versionReleaseSystem</b></td>
        <td>string</td>
        <td>
          Method by which the cluster maintains the MongoDB versions. If value is `CONTINUOUS`, you must not specify `mongoDBMajorVersion`. Additional possible values are `LTS`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.advancedConfiguration
<sup><sup>[↩ Parent](#clusterspecv20250312entry)</sup></sup>



Group of settings that configures a subset of the advanced configuration details.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>customOpensslCipherConfigTls12</b></td>
        <td>[]string</td>
        <td>
          The custom OpenSSL cipher suite list for TLS 1.2. Requires `tlsCipherConfigMode` = `CUSTOM`; when `tlsCipherConfigMode` is omitted, supplying a non-empty list infers `CUSTOM`. Possible values are `TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384` and `TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>customOpensslCipherConfigTls13</b></td>
        <td>[]string</td>
        <td>
          The custom OpenSSL cipher suite list for TLS 1.3. Requires `tlsCipherConfigMode` = `CUSTOM`; when `tlsCipherConfigMode` is omitted, supplying a non-empty list infers `CUSTOM`. Possible values are `TLS_AES_256_GCM_SHA384`, `TLS_CHACHA20_POLY1305_SHA256`, `TLS_AES_128_GCM_SHA256`, and `TLS_AES_128_CCM_SHA256`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>minimumEnabledTlsProtocol</b></td>
        <td>string</td>
        <td>
          Minimum Transport Layer Security (TLS) version that the cluster accepts for incoming connections. Possible values are `TLS1_2` and `TLS1_3`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>tlsCipherConfigMode</b></td>
        <td>string</td>
        <td>
          The TLS cipher suite configuration mode. The default mode uses the default cipher suites. The custom mode allows you to specify custom cipher suites for both TLS 1.2 and TLS 1.3. Possible values are `CUSTOM` and `DEFAULT`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.biConnector
<sup><sup>[↩ Parent](#clusterspecv20250312entry)</sup></sup>



Settings needed to configure the MongoDB Connector for Business Intelligence for this cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether MongoDB Connector for Business Intelligence is enabled on the specified cluster.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>readPreference</b></td>
        <td>string</td>
        <td>
          Data source node designated for the MongoDB Connector for Business Intelligence on MongoDB Cloud. The MongoDB Connector for Business Intelligence on MongoDB Cloud reads data from the primary, secondary, or analytics node based on your read preferences. Defaults to `ANALYTICS` node, or `SECONDARY` if there are no `ANALYTICS` nodes. Additional possible values are `PRIMARY`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.labels[index]
<sup><sup>[↩ Parent](#clusterspecv20250312entry)</sup></sup>



Human-readable labels applied to this MongoDB Cloud component.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          Key applied to tag and categorize this component.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Value set to the Key applied to tag and categorize this component.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.mongoDBEmployeeAccessGrant
<sup><sup>[↩ Parent](#clusterspecv20250312entry)</sup></sup>



MongoDB employee granted access level and expiration for a cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>expirationTime</b></td>
        <td>string</td>
        <td>
          Expiration date for the employee access grant. This parameter expresses its value in the ISO 8601 timestamp format in UTC.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>grantType</b></td>
        <td>string</td>
        <td>
          Level of access to grant to MongoDB Employees. Possible values are `CLUSTER_DATABASE_LOGS`, `CLUSTER_INFRASTRUCTURE`, and `CLUSTER_INFRASTRUCTURE_AND_APP_SERVICES_SYNC_DATA`.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312entrymongodbemployeeaccessgrantlinksindex">links</a></b></td>
        <td>[]object</td>
        <td>
          List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.mongoDBEmployeeAccessGrant.links[index]
<sup><sup>[↩ Parent](#clusterspecv20250312entrymongodbemployeeaccessgrant)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>href</b></td>
        <td>string</td>
        <td>
          Uniform Resource Locator (URL) that points another API resource to which this response has some relationship. This URL often begins with `https://cloud.mongodb.com/api/atlas`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>rel</b></td>
        <td>string</td>
        <td>
          Uniform Resource Locator (URL) that defines the semantic relationship between this resource and another API resource. This URL often begins with `https://cloud.mongodb.com/api/atlas`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.replicationSpecs[index]
<sup><sup>[↩ Parent](#clusterspecv20250312entry)</sup></sup>



Details that explain how MongoDB Cloud replicates data on the specified MongoDB database.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterspecv20250312entryreplicationspecsindexregionconfigsindex">regionConfigs</a></b></td>
        <td>[]object</td>
        <td>
          Hardware specifications for nodes set for a given region. Each `regionConfigs` object must be unique by region and cloud provider within the `replicationSpec`. Each `regionConfigs` object describes the region's priority in elections and the number and type of MongoDB nodes that MongoDB Cloud deploys to the region. Each `regionConfigs` object must have either an `analyticsSpecs` object, `electableSpecs` object, or `readOnlySpecs` object. Tenant clusters only require `electableSpecs`. Dedicated clusters can specify any of these specifications, but must have at least one `electableSpecs` object within a `replicationSpec`.

**Example:**

If you set `replicationSpecs[n].regionConfigs[m].analyticsSpecs.instanceSize` : `M30`, set `replicationSpecs[n].regionConfigs[m].electableSpecs.instanceSize` : `M30` if you have electable nodes and `replicationSpecs[n].regionConfigs[m].readOnlySpecs.instanceSize` : `M30` if you have read-only nodes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>zoneId</b></td>
        <td>string</td>
        <td>
          Unique 24-hexadecimal digit string that identifies the zone in a Global Cluster. This value can be used to configure Global Cluster backup policies.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>zoneName</b></td>
        <td>string</td>
        <td>
          Human-readable label that describes the zone this shard belongs to in a Global Cluster. Provide this value only if `clusterType` : `GEOSHARDED` but not `selfManagedSharding` : `true`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.replicationSpecs[index].regionConfigs[index]
<sup><sup>[↩ Parent](#clusterspecv20250312entryreplicationspecsindex)</sup></sup>



Cloud service provider on which MongoDB Cloud provisions the hosts.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterspecv20250312entryreplicationspecsindexregionconfigsindexanalyticsautoscaling">analyticsAutoScaling</a></b></td>
        <td>object</td>
        <td>
          Options that determine how this cluster handles resource scaling.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312entryreplicationspecsindexregionconfigsindexanalyticsspecs">analyticsSpecs</a></b></td>
        <td>object</td>
        <td>
          The current hardware specifications for read only nodes in the region.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312entryreplicationspecsindexregionconfigsindexautoscaling">autoScaling</a></b></td>
        <td>object</td>
        <td>
          Options that determine how this cluster handles resource scaling.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>backingProviderName</b></td>
        <td>string</td>
        <td>
          Cloud service provider on which MongoDB Cloud provisioned the multi-tenant cluster. The resource returns this parameter when `providerName` is `TENANT` and `electableSpecs.instanceSize` is `M0`, `M2` or `M5`. 

Please note that  using an `instanceSize` of `M2` or `M5` will create a Flex cluster instead. Support for the `instanceSize` of `M2` or `M5` will be discontinued in January 2026. We recommend using the Create Flex Cluster API for such configurations moving forward. Possible values are `AWS`, `GCP`, and `AZURE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312entryreplicationspecsindexregionconfigsindexelectablespecs">electableSpecs</a></b></td>
        <td>object</td>
        <td>
          Hardware specifications for all electable nodes deployed in the region. Electable nodes can become the primary and can enable local reads. If you don't specify this option, MongoDB Cloud deploys no electable nodes to the region.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>priority</b></td>
        <td>integer</td>
        <td>
          Precedence is given to this region when a primary election occurs. If your `regionConfigs` has only `readOnlySpecs`, `analyticsSpecs`, or both, set this value to `0`. If you have multiple `regionConfigs` objects (your cluster is multi-region or multi-cloud), they must have priorities in descending order. The highest priority is `7`.

**Example:** If you have three regions, their priorities would be `7`, `6`, and `5` respectively. If you added two more regions for supporting electable nodes, the priorities of those regions would be `4` and `3` respectively.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>providerName</b></td>
        <td>string</td>
        <td>
          Cloud service provider on which MongoDB Cloud provisions the hosts. Set dedicated clusters to `AWS`, `GCP`, `AZURE` or `TENANT`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312entryreplicationspecsindexregionconfigsindexreadonlyspecs">readOnlySpecs</a></b></td>
        <td>object</td>
        <td>
          The current hardware specifications for read only nodes in the region.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>regionName</b></td>
        <td>string</td>
        <td>
          Physical location of your MongoDB cluster nodes. The region you choose can affect network latency for clients accessing your databases. The region name is only returned in the response for single-region clusters. When MongoDB Cloud deploys a dedicated cluster, it checks if a VPC or VPC connection exists for that provider and region. If not, MongoDB Cloud creates them as part of the deployment. It assigns the VPC a Classless Inter-Domain Routing (CIDR) block. To limit a new VPC peering connection to one Classless Inter-Domain Routing (CIDR) block and region, create the connection first. Deploy the cluster after the connection starts. GCP Clusters and Multi-region clusters require one VPC peering connection for each region. MongoDB nodes can use only the peering connection that resides in the same region as the nodes to communicate with the peered VPC. Possible values are `US_GOV_WEST_1`, `US_GOV_EAST_1`, `US_EAST_1`, `US_EAST_2`, `US_WEST_1`, `US_WEST_2`, `CA_CENTRAL_1`, `EU_NORTH_1`, `EU_WEST_1`, `EU_WEST_2`, `EU_WEST_3`, `EU_CENTRAL_1`, `EU_CENTRAL_2`, `AP_EAST_1`, `AP_EAST_2`, `AP_NORTHEAST_1`, `AP_NORTHEAST_2`, `AP_NORTHEAST_3`, `AP_SOUTHEAST_1`, `AP_SOUTHEAST_2`, `AP_SOUTHEAST_3`, `AP_SOUTHEAST_4`, `AP_SOUTHEAST_5`, `AP_SOUTHEAST_6`, `AP_SOUTHEAST_7`, `AP_SOUTH_1`, `AP_SOUTH_2`, `SA_EAST_1`, `CN_NORTH_1`, `CN_NORTHWEST_1`, `ME_SOUTH_1`, `ME_CENTRAL_1`, `AF_SOUTH_1`, `EU_SOUTH_1`, `EU_SOUTH_2`, `IL_CENTRAL_1`, `CA_WEST_1`, `MX_CENTRAL_1`, `GLOBAL`, `US_CENTRAL`, `US_EAST`, `US_NORTH_CENTRAL`, `US_WEST`, `US_SOUTH_CENTRAL`, `EUROPE_NORTH`, `EUROPE_WEST`, `US_WEST_CENTRAL`, `US_WEST_3`, `CANADA_EAST`, `CANADA_CENTRAL`, `BRAZIL_SOUTH`, `BRAZIL_SOUTHEAST`, `AUSTRALIA_CENTRAL`, `AUSTRALIA_CENTRAL_2`, `AUSTRALIA_EAST`, `AUSTRALIA_SOUTH_EAST`, `GERMANY_WEST_CENTRAL`, `GERMANY_NORTH`, `SWEDEN_CENTRAL`, `SWEDEN_SOUTH`, `SWITZERLAND_NORTH`, `SWITZERLAND_WEST`, `UK_SOUTH`, `UK_WEST`, `NORWAY_EAST`, `NORWAY_WEST`, `INDIA_CENTRAL`, `INDIA_SOUTH`, `INDIA_WEST`, `CHINA_EAST`, `CHINA_NORTH`, `ASIA_EAST`, `JAPAN_EAST`, `JAPAN_WEST`, `ASIA_SOUTH_EAST`, `KOREA_CENTRAL`, `KOREA_SOUTH`, `FRANCE_CENTRAL`, `FRANCE_SOUTH`, `SOUTH_AFRICA_NORTH`, `SOUTH_AFRICA_WEST`, `UAE_CENTRAL`, `UAE_NORTH`, `QATAR_CENTRAL`, `POLAND_CENTRAL`, `ISRAEL_CENTRAL`, `ITALY_NORTH`, `SPAIN_CENTRAL`, `MEXICO_CENTRAL`, `NEW_ZEALAND_NORTH`, `US_GOV_VIRGINIA`, `US_GOV_ARIZONA`, `US_GOV_TEXAS`, `EASTERN_US`, `EASTERN_US_AW`, `US_EAST_4`, `US_EAST_4_AW`, `US_EAST_5`, `US_EAST_5_AW`, `US_WEST_2_AW`, `US_WEST_3_AW`, `US_WEST_4`, `US_WEST_4_AW`, `US_SOUTH_1`, `US_SOUTH_1_AW`, `CENTRAL_US`, `CENTRAL_US_AW`, `WESTERN_US`, `WESTERN_US_AW`, `NORTH_AMERICA_NORTHEAST_1`, `NORTH_AMERICA_NORTHEAST_2`, `NORTH_AMERICA_SOUTH_1`, `SOUTH_AMERICA_EAST_1`, `SOUTH_AMERICA_WEST_1`, `WESTERN_EUROPE`, `EUROPE_NORTH_1`, `EUROPE_WEST_2`, `EUROPE_WEST_3`, `EUROPE_WEST_4`, `EUROPE_WEST_6`, `EUROPE_WEST_8`, `EUROPE_WEST_9`, `EUROPE_WEST_10`, `EUROPE_WEST_12`, `EUROPE_SOUTHWEST_1`, `EUROPE_CENTRAL_2`, `MIDDLE_EAST_CENTRAL_1`, `MIDDLE_EAST_CENTRAL_2`, `MIDDLE_EAST_WEST_1`, `AUSTRALIA_SOUTHEAST_1`, `AUSTRALIA_SOUTHEAST_2`, `AFRICA_SOUTH_1`, `EASTERN_ASIA_PACIFIC`, `NORTHEASTERN_ASIA_PACIFIC`, `SOUTHEASTERN_ASIA_PACIFIC`, `ASIA_EAST_2`, `ASIA_NORTHEAST_2`, `ASIA_NORTHEAST_3`, `ASIA_SOUTH_1`, `ASIA_SOUTH_2`, and `ASIA_SOUTHEAST_2`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.replicationSpecs[index].regionConfigs[index].analyticsAutoScaling
<sup><sup>[↩ Parent](#clusterspecv20250312entryreplicationspecsindexregionconfigsindex)</sup></sup>



Options that determine how this cluster handles resource scaling.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterspecv20250312entryreplicationspecsindexregionconfigsindexanalyticsautoscalingcompute">compute</a></b></td>
        <td>object</td>
        <td>
          Options that determine how this cluster handles CPU scaling.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312entryreplicationspecsindexregionconfigsindexanalyticsautoscalingdiskgb">diskGB</a></b></td>
        <td>object</td>
        <td>
          Setting that enables disk auto-scaling.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312entryreplicationspecsindexregionconfigsindexanalyticsautoscalingstorageconfig">storageConfig</a></b></td>
        <td>object</td>
        <td>
          Available in Public Preview: Settings that determine the per-shard data-size limit for this cluster. Applies only to Atlas INFINITE clusters. MongoDB Cloud accepts these settings only on `autoScaling` and rejects them on `analyticsAutoScaling`, including when you send them as `null`. In a request that includes `replicationSpecs`, omitting `storageConfig` or sending it as `null` or `{}` clears the limit. Omitting `replicationSpecs` preserves it.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.replicationSpecs[index].regionConfigs[index].analyticsAutoScaling.compute
<sup><sup>[↩ Parent](#clusterspecv20250312entryreplicationspecsindexregionconfigsindexanalyticsautoscaling)</sup></sup>



Options that determine how this cluster handles CPU scaling.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether instance size reactive auto-scaling is enabled.

- Set to `true` to enable instance size reactive auto-scaling. If enabled, you must specify a value for `replicationSpecs[n].regionConfigs[m].autoScaling.compute.maxInstanceSize`.
- Set to `false` to disable instance size reactive auto-scaling.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxInstanceSize</b></td>
        <td>string</td>
        <td>
          Instance size boundary to which your cluster can automatically scale. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>minInstanceSize</b></td>
        <td>string</td>
        <td>
          Instance size boundary to which your cluster can automatically scale. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>scaleDownEnabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether the instance size may scale down via reactive auto-scaling. MongoDB Cloud requires this parameter if `replicationSpecs[n].regionConfigs[m].autoScaling.compute.enabled` is `true`. If you enable this option, specify a value for `replicationSpecs[n].regionConfigs[m].autoScaling.compute.minInstanceSize`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.replicationSpecs[index].regionConfigs[index].analyticsAutoScaling.diskGB
<sup><sup>[↩ Parent](#clusterspecv20250312entryreplicationspecsindexregionconfigsindexanalyticsautoscaling)</sup></sup>



Setting that enables disk auto-scaling.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether this cluster enables disk auto-scaling. The maximum memory allowed for the selected cluster tier and the oplog size can limit storage auto-scaling.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.replicationSpecs[index].regionConfigs[index].analyticsAutoScaling.storageConfig
<sup><sup>[↩ Parent](#clusterspecv20250312entryreplicationspecsindexregionconfigsindexanalyticsautoscaling)</sup></sup>



Available in Public Preview: Settings that determine the per-shard data-size limit for this cluster. Applies only to Atlas INFINITE clusters. MongoDB Cloud accepts these settings only on `autoScaling` and rejects them on `analyticsAutoScaling`, including when you send them as `null`. In a request that includes `replicationSpecs`, omitting `storageConfig` or sending it as `null` or `{}` clears the limit. Omitting `replicationSpecs` preserves it.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>shardSizeLimitGB</b></td>
        <td>integer</td>
        <td>
          Available in Public Preview: Maximum data size that MongoDB Cloud allows each shard of this cluster to reach, expressed in gigabytes. MongoDB Cloud rejects writes to a shard that reaches the limit that it enforces. In `replicationSpecs`, this field reports the limit that you configured, and MongoDB Cloud omits it when you never configured one. In `effectiveReplicationSpecs`, this field reports the limit that MongoDB Cloud enforces: usually the limit that you configured, otherwise the default limit that MongoDB Cloud assigns when it creates or updates the cluster. This value may differ from the limit that you configured due to system-managed changes. This limit applies to every shard of the cluster; set the same value on each region configuration's `autoScaling`, as MongoDB Cloud rejects requests that specify differing values. You can set this only on Atlas INFINITE clusters: MongoDB Cloud rejects any request that names this field, including as `null`, for a cluster or node type that doesn't support it. In a request that includes `replicationSpecs`, omitting `shardSizeLimitGB` or sending it as `null` clears the limit. Omitting `replicationSpecs` preserves it.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.replicationSpecs[index].regionConfigs[index].analyticsSpecs
<sup><sup>[↩ Parent](#clusterspecv20250312entryreplicationspecsindexregionconfigsindex)</sup></sup>



The current hardware specifications for read only nodes in the region.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>diskIOPS</b></td>
        <td>integer</td>
        <td>
          Target IOPS (Input/Output Operations Per Second) desired for storage attached to this hardware. Only configurable for Gen 2 instance sizes.

 Change this parameter if you:

- set `"replicationSpecs[n].regionConfigs[m].providerName" : "GCP"`.
- set `"replicationSpecs[n].regionConfigs[m].electableSpecs.instanceSize"` to a Gen 2 instance size (`"M30_GEN_2"` or greater).

The maximum input/output operations per second (IOPS) depend on the selected `.instanceSize` and `.diskSizeGB`.
This parameter defaults to the standard IOPS value for the selected `.diskSizeGB`.
Changing this value impacts cluster cost.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskSizeGB</b></td>
        <td>number</td>
        <td>
          Storage capacity of instance data volumes expressed in gigabytes. Increase this number to add capacity.

 This value must be equal for all shards and node types.

 This value is not configurable on M0/M2/M5 clusters.

 MongoDB Cloud requires this parameter if you set `replicationSpecs`.

 If you specify a disk size below the minimum (10 GB), this parameter defaults to the minimum disk size value. 

 Storage charge calculations depend on whether you choose the default value or a custom value.

 The maximum value for disk storage cannot exceed 50 times the maximum RAM for the selected cluster. If you require more storage space, consider upgrading your cluster to a higher tier.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskThroughput</b></td>
        <td>integer</td>
        <td>
          Throughput (in MiB/s) provisioned for storage attached to this hardware. Only returned for Gen 2 instance sizes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>ebsVolumeType</b></td>
        <td>string</td>
        <td>
          Type of storage you want to attach to your AWS-provisioned cluster.

- `STANDARD` volume types can't exceed the default input/output operations per second (IOPS) rate for the selected volume size. 

- `PROVISIONED` volume types must fall within the allowable IOPS range for the selected volume size.

- `HIGH_PERFORMANCE` volume types use IO2 EBS volumes and must fall within the allowable IOPS range for the selected volume size.

NVMe clusters require either `PROVISIONED` or `HIGH_PERFORMANCE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>instanceSize</b></td>
        <td>string</td>
        <td>
          Hardware specification for the instance sizes in this region in this shard. Each instance size has a default storage and memory capacity. Electable nodes and read-only nodes (known as "base nodes") within a single shard must use the same instance size. Analytics nodes can scale independently from base nodes within a shard. Both base nodes and analytics nodes can scale independently from their equivalents in other shards. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>nodeCount</b></td>
        <td>integer</td>
        <td>
          Number of nodes of the given type for MongoDB Cloud to deploy to the region.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.replicationSpecs[index].regionConfigs[index].autoScaling
<sup><sup>[↩ Parent](#clusterspecv20250312entryreplicationspecsindexregionconfigsindex)</sup></sup>



Options that determine how this cluster handles resource scaling.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterspecv20250312entryreplicationspecsindexregionconfigsindexautoscalingcompute">compute</a></b></td>
        <td>object</td>
        <td>
          Options that determine how this cluster handles CPU scaling.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312entryreplicationspecsindexregionconfigsindexautoscalingdiskgb">diskGB</a></b></td>
        <td>object</td>
        <td>
          Setting that enables disk auto-scaling.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterspecv20250312entryreplicationspecsindexregionconfigsindexautoscalingstorageconfig">storageConfig</a></b></td>
        <td>object</td>
        <td>
          Available in Public Preview: Settings that determine the per-shard data-size limit for this cluster. Applies only to Atlas INFINITE clusters. MongoDB Cloud accepts these settings only on `autoScaling` and rejects them on `analyticsAutoScaling`, including when you send them as `null`. In a request that includes `replicationSpecs`, omitting `storageConfig` or sending it as `null` or `{}` clears the limit. Omitting `replicationSpecs` preserves it.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.replicationSpecs[index].regionConfigs[index].autoScaling.compute
<sup><sup>[↩ Parent](#clusterspecv20250312entryreplicationspecsindexregionconfigsindexautoscaling)</sup></sup>



Options that determine how this cluster handles CPU scaling.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether instance size reactive auto-scaling is enabled.

- Set to `true` to enable instance size reactive auto-scaling. If enabled, you must specify a value for `replicationSpecs[n].regionConfigs[m].autoScaling.compute.maxInstanceSize`.
- Set to `false` to disable instance size reactive auto-scaling.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxInstanceSize</b></td>
        <td>string</td>
        <td>
          Instance size boundary to which your cluster can automatically scale. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>minInstanceSize</b></td>
        <td>string</td>
        <td>
          Instance size boundary to which your cluster can automatically scale. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>scaleDownEnabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether the instance size may scale down via reactive auto-scaling. MongoDB Cloud requires this parameter if `replicationSpecs[n].regionConfigs[m].autoScaling.compute.enabled` is `true`. If you enable this option, specify a value for `replicationSpecs[n].regionConfigs[m].autoScaling.compute.minInstanceSize`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.replicationSpecs[index].regionConfigs[index].autoScaling.diskGB
<sup><sup>[↩ Parent](#clusterspecv20250312entryreplicationspecsindexregionconfigsindexautoscaling)</sup></sup>



Setting that enables disk auto-scaling.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether this cluster enables disk auto-scaling. The maximum memory allowed for the selected cluster tier and the oplog size can limit storage auto-scaling.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.replicationSpecs[index].regionConfigs[index].autoScaling.storageConfig
<sup><sup>[↩ Parent](#clusterspecv20250312entryreplicationspecsindexregionconfigsindexautoscaling)</sup></sup>



Available in Public Preview: Settings that determine the per-shard data-size limit for this cluster. Applies only to Atlas INFINITE clusters. MongoDB Cloud accepts these settings only on `autoScaling` and rejects them on `analyticsAutoScaling`, including when you send them as `null`. In a request that includes `replicationSpecs`, omitting `storageConfig` or sending it as `null` or `{}` clears the limit. Omitting `replicationSpecs` preserves it.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>shardSizeLimitGB</b></td>
        <td>integer</td>
        <td>
          Available in Public Preview: Maximum data size that MongoDB Cloud allows each shard of this cluster to reach, expressed in gigabytes. MongoDB Cloud rejects writes to a shard that reaches the limit that it enforces. In `replicationSpecs`, this field reports the limit that you configured, and MongoDB Cloud omits it when you never configured one. In `effectiveReplicationSpecs`, this field reports the limit that MongoDB Cloud enforces: usually the limit that you configured, otherwise the default limit that MongoDB Cloud assigns when it creates or updates the cluster. This value may differ from the limit that you configured due to system-managed changes. This limit applies to every shard of the cluster; set the same value on each region configuration's `autoScaling`, as MongoDB Cloud rejects requests that specify differing values. You can set this only on Atlas INFINITE clusters: MongoDB Cloud rejects any request that names this field, including as `null`, for a cluster or node type that doesn't support it. In a request that includes `replicationSpecs`, omitting `shardSizeLimitGB` or sending it as `null` clears the limit. Omitting `replicationSpecs` preserves it.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.replicationSpecs[index].regionConfigs[index].electableSpecs
<sup><sup>[↩ Parent](#clusterspecv20250312entryreplicationspecsindexregionconfigsindex)</sup></sup>



Hardware specifications for all electable nodes deployed in the region. Electable nodes can become the primary and can enable local reads. If you don't specify this option, MongoDB Cloud deploys no electable nodes to the region.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>diskIOPS</b></td>
        <td>integer</td>
        <td>
          Target IOPS (Input/Output Operations Per Second) desired for storage attached to this hardware. Only configurable for Gen 2 instance sizes.

 Change this parameter if you:

- set `"replicationSpecs[n].regionConfigs[m].providerName" : "GCP"`.
- set `"replicationSpecs[n].regionConfigs[m].electableSpecs.instanceSize"` to a Gen 2 instance size (`"M30_GEN_2"` or greater).

The maximum input/output operations per second (IOPS) depend on the selected `.instanceSize` and `.diskSizeGB`.
This parameter defaults to the standard IOPS value for the selected `.diskSizeGB`.
Changing this value impacts cluster cost.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskSizeGB</b></td>
        <td>number</td>
        <td>
          Storage capacity of instance data volumes expressed in gigabytes. Increase this number to add capacity.

 This value must be equal for all shards and node types.

 This value is not configurable on M0/M2/M5 clusters.

 MongoDB Cloud requires this parameter if you set `replicationSpecs`.

 If you specify a disk size below the minimum (10 GB), this parameter defaults to the minimum disk size value. 

 Storage charge calculations depend on whether you choose the default value or a custom value.

 The maximum value for disk storage cannot exceed 50 times the maximum RAM for the selected cluster. If you require more storage space, consider upgrading your cluster to a higher tier.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskThroughput</b></td>
        <td>integer</td>
        <td>
          Throughput (in MiB/s) provisioned for storage attached to this hardware. Only returned for Gen 2 instance sizes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>ebsVolumeType</b></td>
        <td>string</td>
        <td>
          Type of storage you want to attach to your AWS-provisioned cluster.

- `STANDARD` volume types can't exceed the default input/output operations per second (IOPS) rate for the selected volume size. 

- `PROVISIONED` volume types must fall within the allowable IOPS range for the selected volume size.

- `HIGH_PERFORMANCE` volume types use IO2 EBS volumes and must fall within the allowable IOPS range for the selected volume size.

NVMe clusters require either `PROVISIONED` or `HIGH_PERFORMANCE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>effectiveInstanceSize</b></td>
        <td>string</td>
        <td>
          The true tenant instance size. This is present to support backwards compatibility for deprecated provider types and/or instance sizes. Possible values are `FLEX`, `M2`, `M5`, and `M0`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>instanceSize</b></td>
        <td>string</td>
        <td>
          Hardware specification for the instances in this M0/M2/M5 tier cluster. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, `R600`, `M0`, `M2`, and `M5`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>nodeCount</b></td>
        <td>integer</td>
        <td>
          Number of nodes of the given type for MongoDB Cloud to deploy to the region.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.replicationSpecs[index].regionConfigs[index].readOnlySpecs
<sup><sup>[↩ Parent](#clusterspecv20250312entryreplicationspecsindexregionconfigsindex)</sup></sup>



The current hardware specifications for read only nodes in the region.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>diskIOPS</b></td>
        <td>integer</td>
        <td>
          Target IOPS (Input/Output Operations Per Second) desired for storage attached to this hardware. Only configurable for Gen 2 instance sizes.

 Change this parameter if you:

- set `"replicationSpecs[n].regionConfigs[m].providerName" : "GCP"`.
- set `"replicationSpecs[n].regionConfigs[m].electableSpecs.instanceSize"` to a Gen 2 instance size (`"M30_GEN_2"` or greater).

The maximum input/output operations per second (IOPS) depend on the selected `.instanceSize` and `.diskSizeGB`.
This parameter defaults to the standard IOPS value for the selected `.diskSizeGB`.
Changing this value impacts cluster cost.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskSizeGB</b></td>
        <td>number</td>
        <td>
          Storage capacity of instance data volumes expressed in gigabytes. Increase this number to add capacity.

 This value must be equal for all shards and node types.

 This value is not configurable on M0/M2/M5 clusters.

 MongoDB Cloud requires this parameter if you set `replicationSpecs`.

 If you specify a disk size below the minimum (10 GB), this parameter defaults to the minimum disk size value. 

 Storage charge calculations depend on whether you choose the default value or a custom value.

 The maximum value for disk storage cannot exceed 50 times the maximum RAM for the selected cluster. If you require more storage space, consider upgrading your cluster to a higher tier.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskThroughput</b></td>
        <td>integer</td>
        <td>
          Throughput (in MiB/s) provisioned for storage attached to this hardware. Only returned for Gen 2 instance sizes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>ebsVolumeType</b></td>
        <td>string</td>
        <td>
          Type of storage you want to attach to your AWS-provisioned cluster.

- `STANDARD` volume types can't exceed the default input/output operations per second (IOPS) rate for the selected volume size. 

- `PROVISIONED` volume types must fall within the allowable IOPS range for the selected volume size.

- `HIGH_PERFORMANCE` volume types use IO2 EBS volumes and must fall within the allowable IOPS range for the selected volume size.

NVMe clusters require either `PROVISIONED` or `HIGH_PERFORMANCE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>instanceSize</b></td>
        <td>string</td>
        <td>
          Hardware specification for the instance sizes in this region in this shard. Each instance size has a default storage and memory capacity. Electable nodes and read-only nodes (known as "base nodes") within a single shard must use the same instance size. Analytics nodes can scale independently from base nodes within a shard. Both base nodes and analytics nodes can scale independently from their equivalents in other shards. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>nodeCount</b></td>
        <td>integer</td>
        <td>
          Number of nodes of the given type for MongoDB Cloud to deploy to the region.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.searchAutoMigration
<sup><sup>[↩ Parent](#clusterspecv20250312entry)</sup></sup>



Configuration for automatically adding Dedicated Search Nodes on eligible Atlas Infinite clusters. This setting has no effect on Atlas Core clusters.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>disabled</b></td>
        <td>boolean</td>
        <td>
          Flag that disables future automatic Search Node provisioning. Defaults to false on creation. Omission on update preserves the stored choice. Disabling retains existing Search Nodes and allows in-flight migrations to continue. Enabling does not bypass resource policies; if indexes exceed the migration threshold, the next eligible evaluation may start provisioning.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.entry.tags[index]
<sup><sup>[↩ Parent](#clusterspecv20250312entry)</sup></sup>



Key-value pair that tags and categorizes a MongoDB Cloud organization, project, or cluster. For example, `environment : production`.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          Constant that defines the set of the tag. For example, `environment` in the `environment : production` tag.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Variable that belongs to the set of the tag. For example, `production` in the `environment : production` tag.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Cluster.spec.v20250312.groupRef
<sup><sup>[↩ Parent](#clusterspecv20250312)</sup></sup>



A reference to a "Group" resource.
The value of "$.status.v20250312.id" will be used to set "groupId".
Mutually exclusive with the "groupId" property.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the "Group" resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status
<sup><sup>[↩ Parent](#cluster)</sup></sup>



Most recently observed read-only status of the cluster for the specified resource version. This data may not be up to date and is populated by the system. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          Represents the latest available observations of a resource's current state.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312">v20250312</a></b></td>
        <td>object</td>
        <td>
          The last observed Atlas state of the cluster resource for version v20250312.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.conditions[index]
<sup><sup>[↩ Parent](#clusterstatus)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>status</b></td>
        <td>string</td>
        <td>
          Status of the condition, one of True, False, Unknown.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          Type of condition.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          Last time the condition transitioned from one status to another.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          A human readable message indicating details about the transition.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          The reason for the condition's last transition.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312
<sup><sup>[↩ Parent](#clusterstatus)</sup></sup>



The last observed Atlas state of the cluster resource for version v20250312.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>adaptiveCapacity</b></td>
        <td>string</td>
        <td>
          Governs adaptive capacity behavior of nodes in clusters on providers that support fallback hardware, including those providers' nodes in multi-cloud clusters. Adaptive capacity enables fallback hardware selection when the primary instance family is unavailable. ``ENABLED`` means the cluster explicitly opts in to adaptive capacity. ``DISABLED`` means the cluster explicitly opts out; the cluster receives capacity errors instead of being placed on fallback hardware. ``null`` means the field is unset; clusters use adaptive capacity by default on a provider that supports it.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312advancedconfiguration">advancedConfiguration</a></b></td>
        <td>object</td>
        <td>
          Group of settings that configures a subset of the advanced configuration details.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>configServerManagementMode</b></td>
        <td>string</td>
        <td>
          Config Server Management Mode for creating or updating a sharded cluster. When configured as `ATLAS_MANAGED`, Atlas may automatically switch the cluster's config server type for optimal performance and savings. When configured as `FIXED_TO_DEDICATED`, the cluster will always use a dedicated config server.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>configServerType</b></td>
        <td>string</td>
        <td>
          Describes a sharded cluster's config server type. Possible values are `DEDICATED` and `EMBEDDED`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312connectionstrings">connectionStrings</a></b></td>
        <td>object</td>
        <td>
          Collection of Uniform Resource Locators that point to the MongoDB database.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>createDate</b></td>
        <td>string</td>
        <td>
          Date and time when MongoDB Cloud created this cluster. This parameter expresses its value in ISO 8601 format in UTC.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>databaseEdition</b></td>
        <td>string</td>
        <td>
          Available in Public Preview: Optional field that indicates whether your cluster will be Atlas INFINITE or CORE. You can set it only when you create the cluster, or when you upgrade a Free or Flex cluster to a dedicated cluster. This value is immutable once the dedicated cluster exists; attempting to change it on an update request returns an error. Possible values are `CORE` and `INFINITE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>effectiveDatabaseEdition</b></td>
        <td>string</td>
        <td>
          Available in Public Preview: Field that represents whether your cluster is Atlas INFINITE or CORE. This is read-only and always returned in the response. It reflects the actual cluster state. This value matches `databaseEdition` if it was set, otherwise it reflects the default database edition assigned to the cluster. Possible values are `CORE` and `INFINITE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312effectivereplicationspecsindex">effectiveReplicationSpecs</a></b></td>
        <td>[]object</td>
        <td>
          List of settings that represent the actual cluster state. This is read-only and always returned in the response. It reflects the current cluster configuration, which may differ from `replicationSpecs` due to system-managed changes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>featureCompatibilityVersion</b></td>
        <td>string</td>
        <td>
          Feature compatibility version of the cluster. This will always appear regardless of whether FCV is pinned.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>featureCompatibilityVersionExpirationDate</b></td>
        <td>string</td>
        <td>
          Feature compatibility version expiration date. Will only appear if FCV is pinned. This parameter expresses its value in the ISO 8601 timestamp format in UTC.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>globalClusterSelfManagedSharding</b></td>
        <td>boolean</td>
        <td>
          Set this field to configure the Sharding Management Mode when creating a new Global Cluster.

When set to false, the management mode is set to Atlas-Managed Sharding. This mode fully manages the sharding of your Global Cluster and is built to provide a seamless deployment experience.

When set to true, the management mode is set to Self-Managed Sharding. This mode leaves the management of shards in your hands and is built to provide an advanced and flexible deployment experience.

This setting cannot be changed once the cluster is deployed.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupId</b></td>
        <td>string</td>
        <td>
          Unique 24-hexadecimal character string that identifies the project.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          Unique 24-hexadecimal digit string that identifies the cluster.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>internalClusterRole</b></td>
        <td>string</td>
        <td>
          Internal classification of the cluster's role. Possible values: `NONE` (regular user cluster), `SYSTEM_CLUSTER` (system cluster for backup), `INTERNAL_SHADOW_CLUSTER` (internal use shadow cluster for testing).<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312mongodbemployeeaccessgrant">mongoDBEmployeeAccessGrant</a></b></td>
        <td>object</td>
        <td>
          MongoDB employee granted access level and expiration for a cluster.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>mongoDBVersion</b></td>
        <td>string</td>
        <td>
          Version of MongoDB that the cluster runs.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>redactClientLogData</b></td>
        <td>boolean</td>
        <td>
          Enable or disable log redaction.

This setting configures the ``mongod`` or ``mongos`` to redact any document field contents from a message accompanying a given log event before logging. This prevents the program from writing potentially sensitive data stored on the database to the diagnostic log. Metadata such as error or operation codes, line numbers, and source file names are still visible in the logs.

Use ``redactClientLogData`` in conjunction with Encryption at Rest and TLS/SSL (Transport Encryption) to assist compliance with regulatory requirements.

*Note*: changing this setting on a cluster will trigger a rolling restart as soon as the cluster is updated.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>replicaSetScalingStrategy</b></td>
        <td>string</td>
        <td>
          Set this field to configure the replica set scaling mode for your cluster.

By default, Atlas scales under `WORKLOAD_TYPE`. This mode allows Atlas to scale your analytics nodes in parallel to your operational nodes.

When configured as `SEQUENTIAL`, Atlas scales all nodes sequentially. This mode is intended for steady-state workloads and applications performing latency-sensitive secondary reads.

When configured as `NODE_TYPE`, Atlas scales your electable nodes in parallel with your read-only and analytics nodes. This mode is intended for large, dynamic workloads requiring frequent and timely cluster tier scaling. This is the fastest scaling strategy, but it might impact latency of workloads when performing extensive secondary reads.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>retainBackups</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether the cluster retains backups.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312searchautomigration">searchAutoMigration</a></b></td>
        <td>object</td>
        <td>
          Configuration for automatically adding Dedicated Search Nodes on eligible Atlas Infinite clusters. This setting has no effect on Atlas Core clusters.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>stateName</b></td>
        <td>string</td>
        <td>
          Human-readable label that indicates any current activity being taken on this cluster by the Atlas control plane. With the exception of CREATING and DELETING states, clusters should always be available and have a Primary node even when in states indicating ongoing activity.

 - `IDLE`: Atlas is making no changes to this cluster and all changes requested via the UI or API can be assumed to have been applied.
 - `CREATING`: A cluster being provisioned for the very first time returns state CREATING until it is ready for connections. Ensure IP Access List and DB Users are configured before attempting to connect.
 - `UPDATING`: A change requested via the UI, API, AutoScaling, or other scheduled activity is taking place.
 - `DELETING`: The cluster is in the process of deletion and will soon be deleted.
 - `REPAIRING`: One or more nodes in the cluster are being returned to service by the Atlas control plane. Other nodes should continue to provide service as normal.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.advancedConfiguration
<sup><sup>[↩ Parent](#clusterstatusv20250312)</sup></sup>



Group of settings that configures a subset of the advanced configuration details.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>customOpensslCipherConfigTls12</b></td>
        <td>[]string</td>
        <td>
          The custom OpenSSL cipher suite list for TLS 1.2. Requires `tlsCipherConfigMode` = `CUSTOM`; when `tlsCipherConfigMode` is omitted, supplying a non-empty list infers `CUSTOM`. Possible values are `TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384` and `TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>customOpensslCipherConfigTls13</b></td>
        <td>[]string</td>
        <td>
          The custom OpenSSL cipher suite list for TLS 1.3. Requires `tlsCipherConfigMode` = `CUSTOM`; when `tlsCipherConfigMode` is omitted, supplying a non-empty list infers `CUSTOM`. Possible values are `TLS_AES_256_GCM_SHA384`, `TLS_CHACHA20_POLY1305_SHA256`, `TLS_AES_128_GCM_SHA256`, and `TLS_AES_128_CCM_SHA256`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>minimumEnabledTlsProtocol</b></td>
        <td>string</td>
        <td>
          Minimum Transport Layer Security (TLS) version that the cluster accepts for incoming connections. Possible values are `TLS1_2` and `TLS1_3`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>tlsCipherConfigMode</b></td>
        <td>string</td>
        <td>
          The TLS cipher suite configuration mode. The default mode uses the default cipher suites. The custom mode allows you to specify custom cipher suites for both TLS 1.2 and TLS 1.3. Possible values are `CUSTOM` and `DEFAULT`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.connectionStrings
<sup><sup>[↩ Parent](#clusterstatusv20250312)</sup></sup>



Collection of Uniform Resource Locators that point to the MongoDB database.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>awsPrivateLink</b></td>
        <td>map[string]string</td>
        <td>
          Private endpoint-aware connection strings that use AWS-hosted clusters with Amazon Web Services (AWS) PrivateLink. Each key identifies an Amazon Web Services (AWS) interface endpoint. Each value identifies the related `mongodb://` connection string that you use to connect to MongoDB Cloud through the interface endpoint that the key names.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>awsPrivateLinkSrv</b></td>
        <td>map[string]string</td>
        <td>
          Private endpoint-aware connection strings that use AWS-hosted clusters with Amazon Web Services (AWS) PrivateLink. Each key identifies an Amazon Web Services (AWS) interface endpoint. Each value identifies the related `mongodb://` connection string that you use to connect to Atlas through the interface endpoint that the key names. If the cluster uses an optimized connection string, `awsPrivateLinkSrv` contains the optimized connection string. If the cluster has the non-optimized (legacy) connection string, `awsPrivateLinkSrv` contains the non-optimized connection string even if an optimized connection string is also present.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>private</b></td>
        <td>string</td>
        <td>
          Network peering connection strings for each interface Virtual Private Cloud (VPC) endpoint that you configured to connect to this cluster. This connection string uses the `mongodb+srv://` protocol. The resource returns this parameter once someone creates a network peering connection to this cluster. This protocol tells the application to look up the host seed list in the Domain Name System (DNS). This list synchronizes with the nodes in a cluster. If the connection string uses this Uniform Resource Identifier (URI) format, you don't need to append the seed list or change the URI if the nodes change. Use this URI format if your driver supports it. If it doesn't, use `connectionStrings.private`. For Amazon Web Services (AWS) clusters, this resource returns this parameter only if you enable custom DNS.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312connectionstringsprivateendpointindex">privateEndpoint</a></b></td>
        <td>[]object</td>
        <td>
          List of private endpoint-aware connection strings that you can use to connect to this cluster through a private endpoint. This parameter returns only if you deployed a private endpoint to all regions to which you deployed this clusters' nodes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>privateSrv</b></td>
        <td>string</td>
        <td>
          Network peering connection strings for each interface Virtual Private Cloud (VPC) endpoint that you configured to connect to this cluster. This connection string uses the `mongodb+srv://` protocol. The resource returns this parameter when someone creates a network peering connection to this cluster. This protocol tells the application to look up the host seed list in the Domain Name System (DNS). This list synchronizes with the nodes in a cluster. If the connection string uses this Uniform Resource Identifier (URI) format, you don't need to append the seed list or change the Uniform Resource Identifier (URI) if the nodes change. Use this Uniform Resource Identifier (URI) format if your driver supports it. If it doesn't, use `connectionStrings.private`. For Amazon Web Services (AWS) clusters, this parameter returns only if you [enable custom DNS](https://docs.atlas.mongodb.com/reference/api/aws-custom-dns-update/).<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>standard</b></td>
        <td>string</td>
        <td>
          Public connection string that you can use to connect to this cluster. This connection string uses the `mongodb://` protocol.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>standardSrv</b></td>
        <td>string</td>
        <td>
          Public connection string that you can use to connect to this cluster. This connection string uses the `mongodb+srv://` protocol.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.connectionStrings.privateEndpoint[index]
<sup><sup>[↩ Parent](#clusterstatusv20250312connectionstrings)</sup></sup>



Private endpoint-aware connection string that you can use to connect to this cluster through a private endpoint.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>connectionString</b></td>
        <td>string</td>
        <td>
          Private endpoint-aware connection string that uses the `mongodb://` protocol to connect to MongoDB Cloud through a private endpoint.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312connectionstringsprivateendpointindexendpointsindex">endpoints</a></b></td>
        <td>[]object</td>
        <td>
          List that contains the private endpoints through which you connect to MongoDB Cloud when you use `connectionStrings.privateEndpoint[n].connectionString` or `connectionStrings.privateEndpoint[n].srvConnectionString`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>srvConnectionString</b></td>
        <td>string</td>
        <td>
          Private endpoint-aware connection string that uses the `mongodb+srv://` protocol to connect to MongoDB Cloud through a private endpoint. The `mongodb+srv` protocol tells the driver to look up the seed list of hosts in the Domain Name System (DNS). This list synchronizes with the nodes in a cluster. If the connection string uses this Uniform Resource Identifier (URI) format, you don't need to append the seed list or change the Uniform Resource Identifier (URI) if the nodes change. Use this Uniform Resource Identifier (URI) format if your application supports it. If it doesn't, use `connectionStrings.privateEndpoint[n].connectionString`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>srvShardOptimizedConnectionString</b></td>
        <td>string</td>
        <td>
          Private endpoint-aware connection string optimized for sharded clusters that uses the `mongodb+srv://` protocol to connect to MongoDB Cloud through a private endpoint. If the connection string uses this Uniform Resource Identifier (URI) format, you don't need to change the Uniform Resource Identifier (URI) if the nodes change. Use this Uniform Resource Identifier (URI) format if your application and Atlas cluster supports it. If it doesn't, use and consult the documentation for `connectionStrings.privateEndpoint[n].srvConnectionString`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          MongoDB process type to which your application connects. Use `MONGOD` for replica sets and `MONGOS` for sharded clusters.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.connectionStrings.privateEndpoint[index].endpoints[index]
<sup><sup>[↩ Parent](#clusterstatusv20250312connectionstringsprivateendpointindex)</sup></sup>



Details of a private endpoint deployed for this cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>endpointId</b></td>
        <td>string</td>
        <td>
          Unique string that the cloud provider uses to identify the private endpoint.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>providerName</b></td>
        <td>string</td>
        <td>
          Cloud provider in which MongoDB Cloud deploys the private endpoint. Possible values are `AWS`, `AZURE`, and `GCP`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>region</b></td>
        <td>string</td>
        <td>
          Region where the private endpoint is deployed.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.effectiveReplicationSpecs[index]
<sup><sup>[↩ Parent](#clusterstatusv20250312)</sup></sup>



Details that explain how MongoDB Cloud replicates data on the specified MongoDB database.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          Unique 24-hexadecimal digit string that identifies the replication object for a shard in a Cluster. If you include existing shard replication configurations in the request, you must specify this parameter. If you add a new shard to an existing Cluster, you may specify this parameter. The request deletes any existing shards  in the Cluster that you exclude from the request. This corresponds to Shard ID displayed in the UI.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindex">regionConfigs</a></b></td>
        <td>[]object</td>
        <td>
          Hardware specifications for nodes set for a given region. Each `regionConfigs` object must be unique by region and cloud provider within the `replicationSpec`. Each `regionConfigs` object describes the region's priority in elections and the number and type of MongoDB nodes that MongoDB Cloud deploys to the region. Each `regionConfigs` object must have either an `analyticsSpecs` object, `electableSpecs` object, or `readOnlySpecs` object. Tenant clusters only require `electableSpecs`. Dedicated clusters can specify any of these specifications, but must have at least one `electableSpecs` object within a `replicationSpec`.

**Example:**

If you set `replicationSpecs[n].regionConfigs[m].analyticsSpecs.instanceSize` : `M30`, set `replicationSpecs[n].regionConfigs[m].electableSpecs.instanceSize` : `M30` if you have electable nodes and `replicationSpecs[n].regionConfigs[m].readOnlySpecs.instanceSize` : `M30` if you have read-only nodes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>zoneId</b></td>
        <td>string</td>
        <td>
          Unique 24-hexadecimal digit string that identifies the zone in a Global Cluster. This value can be used to configure Global Cluster backup policies.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>zoneName</b></td>
        <td>string</td>
        <td>
          Human-readable label that describes the zone this shard belongs to in a Global Cluster. Provide this value only if `clusterType` : `GEOSHARDED` but not `selfManagedSharding` : `true`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.effectiveReplicationSpecs[index].regionConfigs[index]
<sup><sup>[↩ Parent](#clusterstatusv20250312effectivereplicationspecsindex)</sup></sup>



Cloud service provider on which MongoDB Cloud provisions the hosts.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexanalyticsautoscaling">analyticsAutoScaling</a></b></td>
        <td>object</td>
        <td>
          Options that determine how this cluster handles resource scaling.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexanalyticsspecs">analyticsSpecs</a></b></td>
        <td>object</td>
        <td>
          The current hardware specifications for read only nodes in the region.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexautoscaling">autoScaling</a></b></td>
        <td>object</td>
        <td>
          Options that determine how this cluster handles resource scaling.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>backingProviderName</b></td>
        <td>string</td>
        <td>
          Cloud service provider on which MongoDB Cloud provisioned the multi-tenant cluster. The resource returns this parameter when `providerName` is `TENANT` and `electableSpecs.instanceSize` is `M0`, `M2` or `M5`. 

Please note that  using an `instanceSize` of `M2` or `M5` will create a Flex cluster instead. Support for the `instanceSize` of `M2` or `M5` will be discontinued in January 2026. We recommend using the Create Flex Cluster API for such configurations moving forward. Possible values are `AWS`, `GCP`, and `AZURE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexeffectiveanalyticsspecs">effectiveAnalyticsSpecs</a></b></td>
        <td>object</td>
        <td>
          The current hardware specifications for read only nodes in the region.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexeffectiveelectablespecs">effectiveElectableSpecs</a></b></td>
        <td>object</td>
        <td>
          The current hardware specifications for read only nodes in the region.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexeffectivereadonlyspecs">effectiveReadOnlySpecs</a></b></td>
        <td>object</td>
        <td>
          The current hardware specifications for read only nodes in the region.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexelectablespecs">electableSpecs</a></b></td>
        <td>object</td>
        <td>
          Hardware specifications for all electable nodes deployed in the region. Electable nodes can become the primary and can enable local reads. If you don't specify this option, MongoDB Cloud deploys no electable nodes to the region.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>priority</b></td>
        <td>integer</td>
        <td>
          Precedence is given to this region when a primary election occurs. If your `regionConfigs` has only `readOnlySpecs`, `analyticsSpecs`, or both, set this value to `0`. If you have multiple `regionConfigs` objects (your cluster is multi-region or multi-cloud), they must have priorities in descending order. The highest priority is `7`.

**Example:** If you have three regions, their priorities would be `7`, `6`, and `5` respectively. If you added two more regions for supporting electable nodes, the priorities of those regions would be `4` and `3` respectively.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>providerName</b></td>
        <td>string</td>
        <td>
          Cloud service provider on which MongoDB Cloud provisions the hosts. Set dedicated clusters to `AWS`, `GCP`, `AZURE` or `TENANT`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexreadonlyspecs">readOnlySpecs</a></b></td>
        <td>object</td>
        <td>
          The current hardware specifications for read only nodes in the region.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>regionName</b></td>
        <td>string</td>
        <td>
          Physical location of your MongoDB cluster nodes. The region you choose can affect network latency for clients accessing your databases. The region name is only returned in the response for single-region clusters. When MongoDB Cloud deploys a dedicated cluster, it checks if a VPC or VPC connection exists for that provider and region. If not, MongoDB Cloud creates them as part of the deployment. It assigns the VPC a Classless Inter-Domain Routing (CIDR) block. To limit a new VPC peering connection to one Classless Inter-Domain Routing (CIDR) block and region, create the connection first. Deploy the cluster after the connection starts. GCP Clusters and Multi-region clusters require one VPC peering connection for each region. MongoDB nodes can use only the peering connection that resides in the same region as the nodes to communicate with the peered VPC. Possible values are `US_GOV_WEST_1`, `US_GOV_EAST_1`, `US_EAST_1`, `US_EAST_2`, `US_WEST_1`, `US_WEST_2`, `CA_CENTRAL_1`, `EU_NORTH_1`, `EU_WEST_1`, `EU_WEST_2`, `EU_WEST_3`, `EU_CENTRAL_1`, `EU_CENTRAL_2`, `AP_EAST_1`, `AP_EAST_2`, `AP_NORTHEAST_1`, `AP_NORTHEAST_2`, `AP_NORTHEAST_3`, `AP_SOUTHEAST_1`, `AP_SOUTHEAST_2`, `AP_SOUTHEAST_3`, `AP_SOUTHEAST_4`, `AP_SOUTHEAST_5`, `AP_SOUTHEAST_6`, `AP_SOUTHEAST_7`, `AP_SOUTH_1`, `AP_SOUTH_2`, `SA_EAST_1`, `CN_NORTH_1`, `CN_NORTHWEST_1`, `ME_SOUTH_1`, `ME_CENTRAL_1`, `AF_SOUTH_1`, `EU_SOUTH_1`, `EU_SOUTH_2`, `IL_CENTRAL_1`, `CA_WEST_1`, `MX_CENTRAL_1`, `GLOBAL`, `US_CENTRAL`, `US_EAST`, `US_NORTH_CENTRAL`, `US_WEST`, `US_SOUTH_CENTRAL`, `EUROPE_NORTH`, `EUROPE_WEST`, `US_WEST_CENTRAL`, `US_WEST_3`, `CANADA_EAST`, `CANADA_CENTRAL`, `BRAZIL_SOUTH`, `BRAZIL_SOUTHEAST`, `AUSTRALIA_CENTRAL`, `AUSTRALIA_CENTRAL_2`, `AUSTRALIA_EAST`, `AUSTRALIA_SOUTH_EAST`, `GERMANY_WEST_CENTRAL`, `GERMANY_NORTH`, `SWEDEN_CENTRAL`, `SWEDEN_SOUTH`, `SWITZERLAND_NORTH`, `SWITZERLAND_WEST`, `UK_SOUTH`, `UK_WEST`, `NORWAY_EAST`, `NORWAY_WEST`, `INDIA_CENTRAL`, `INDIA_SOUTH`, `INDIA_WEST`, `CHINA_EAST`, `CHINA_NORTH`, `ASIA_EAST`, `JAPAN_EAST`, `JAPAN_WEST`, `ASIA_SOUTH_EAST`, `KOREA_CENTRAL`, `KOREA_SOUTH`, `FRANCE_CENTRAL`, `FRANCE_SOUTH`, `SOUTH_AFRICA_NORTH`, `SOUTH_AFRICA_WEST`, `UAE_CENTRAL`, `UAE_NORTH`, `QATAR_CENTRAL`, `POLAND_CENTRAL`, `ISRAEL_CENTRAL`, `ITALY_NORTH`, `SPAIN_CENTRAL`, `MEXICO_CENTRAL`, `NEW_ZEALAND_NORTH`, `US_GOV_VIRGINIA`, `US_GOV_ARIZONA`, `US_GOV_TEXAS`, `EASTERN_US`, `EASTERN_US_AW`, `US_EAST_4`, `US_EAST_4_AW`, `US_EAST_5`, `US_EAST_5_AW`, `US_WEST_2_AW`, `US_WEST_3_AW`, `US_WEST_4`, `US_WEST_4_AW`, `US_SOUTH_1`, `US_SOUTH_1_AW`, `CENTRAL_US`, `CENTRAL_US_AW`, `WESTERN_US`, `WESTERN_US_AW`, `NORTH_AMERICA_NORTHEAST_1`, `NORTH_AMERICA_NORTHEAST_2`, `NORTH_AMERICA_SOUTH_1`, `SOUTH_AMERICA_EAST_1`, `SOUTH_AMERICA_WEST_1`, `WESTERN_EUROPE`, `EUROPE_NORTH_1`, `EUROPE_WEST_2`, `EUROPE_WEST_3`, `EUROPE_WEST_4`, `EUROPE_WEST_6`, `EUROPE_WEST_8`, `EUROPE_WEST_9`, `EUROPE_WEST_10`, `EUROPE_WEST_12`, `EUROPE_SOUTHWEST_1`, `EUROPE_CENTRAL_2`, `MIDDLE_EAST_CENTRAL_1`, `MIDDLE_EAST_CENTRAL_2`, `MIDDLE_EAST_WEST_1`, `AUSTRALIA_SOUTHEAST_1`, `AUSTRALIA_SOUTHEAST_2`, `AFRICA_SOUTH_1`, `EASTERN_ASIA_PACIFIC`, `NORTHEASTERN_ASIA_PACIFIC`, `SOUTHEASTERN_ASIA_PACIFIC`, `ASIA_EAST_2`, `ASIA_NORTHEAST_2`, `ASIA_NORTHEAST_3`, `ASIA_SOUTH_1`, `ASIA_SOUTH_2`, and `ASIA_SOUTHEAST_2`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.effectiveReplicationSpecs[index].regionConfigs[index].analyticsAutoScaling
<sup><sup>[↩ Parent](#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindex)</sup></sup>



Options that determine how this cluster handles resource scaling.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexanalyticsautoscalingcompute">compute</a></b></td>
        <td>object</td>
        <td>
          Options that determine how this cluster handles CPU scaling.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexanalyticsautoscalingdiskgb">diskGB</a></b></td>
        <td>object</td>
        <td>
          Setting that enables disk auto-scaling.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexanalyticsautoscalingstorageconfig">storageConfig</a></b></td>
        <td>object</td>
        <td>
          Available in Public Preview: Settings that determine the per-shard data-size limit for this cluster. Applies only to Atlas INFINITE clusters. MongoDB Cloud accepts these settings only on `autoScaling` and rejects them on `analyticsAutoScaling`, including when you send them as `null`. In a request that includes `replicationSpecs`, omitting `storageConfig` or sending it as `null` or `{}` clears the limit. Omitting `replicationSpecs` preserves it.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.effectiveReplicationSpecs[index].regionConfigs[index].analyticsAutoScaling.compute
<sup><sup>[↩ Parent](#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexanalyticsautoscaling)</sup></sup>



Options that determine how this cluster handles CPU scaling.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether instance size reactive auto-scaling is enabled.

- Set to `true` to enable instance size reactive auto-scaling. If enabled, you must specify a value for `replicationSpecs[n].regionConfigs[m].autoScaling.compute.maxInstanceSize`.
- Set to `false` to disable instance size reactive auto-scaling.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxInstanceSize</b></td>
        <td>string</td>
        <td>
          Instance size boundary to which your cluster can automatically scale. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>minInstanceSize</b></td>
        <td>string</td>
        <td>
          Instance size boundary to which your cluster can automatically scale. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>scaleDownEnabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether the instance size may scale down via reactive auto-scaling. MongoDB Cloud requires this parameter if `replicationSpecs[n].regionConfigs[m].autoScaling.compute.enabled` is `true`. If you enable this option, specify a value for `replicationSpecs[n].regionConfigs[m].autoScaling.compute.minInstanceSize`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.effectiveReplicationSpecs[index].regionConfigs[index].analyticsAutoScaling.diskGB
<sup><sup>[↩ Parent](#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexanalyticsautoscaling)</sup></sup>



Setting that enables disk auto-scaling.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether this cluster enables disk auto-scaling. The maximum memory allowed for the selected cluster tier and the oplog size can limit storage auto-scaling.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.effectiveReplicationSpecs[index].regionConfigs[index].analyticsAutoScaling.storageConfig
<sup><sup>[↩ Parent](#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexanalyticsautoscaling)</sup></sup>



Available in Public Preview: Settings that determine the per-shard data-size limit for this cluster. Applies only to Atlas INFINITE clusters. MongoDB Cloud accepts these settings only on `autoScaling` and rejects them on `analyticsAutoScaling`, including when you send them as `null`. In a request that includes `replicationSpecs`, omitting `storageConfig` or sending it as `null` or `{}` clears the limit. Omitting `replicationSpecs` preserves it.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>shardSizeLimitGB</b></td>
        <td>integer</td>
        <td>
          Available in Public Preview: Maximum data size that MongoDB Cloud allows each shard of this cluster to reach, expressed in gigabytes. MongoDB Cloud rejects writes to a shard that reaches the limit that it enforces. In `replicationSpecs`, this field reports the limit that you configured, and MongoDB Cloud omits it when you never configured one. In `effectiveReplicationSpecs`, this field reports the limit that MongoDB Cloud enforces: usually the limit that you configured, otherwise the default limit that MongoDB Cloud assigns when it creates or updates the cluster. This value may differ from the limit that you configured due to system-managed changes. This limit applies to every shard of the cluster; set the same value on each region configuration's `autoScaling`, as MongoDB Cloud rejects requests that specify differing values. You can set this only on Atlas INFINITE clusters: MongoDB Cloud rejects any request that names this field, including as `null`, for a cluster or node type that doesn't support it. In a request that includes `replicationSpecs`, omitting `shardSizeLimitGB` or sending it as `null` clears the limit. Omitting `replicationSpecs` preserves it.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.effectiveReplicationSpecs[index].regionConfigs[index].analyticsSpecs
<sup><sup>[↩ Parent](#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindex)</sup></sup>



The current hardware specifications for read only nodes in the region.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>diskIOPS</b></td>
        <td>integer</td>
        <td>
          Target IOPS (Input/Output Operations Per Second) desired for storage attached to this hardware. Only configurable for Gen 2 instance sizes.

 Change this parameter if you:

- set `"replicationSpecs[n].regionConfigs[m].providerName" : "GCP"`.
- set `"replicationSpecs[n].regionConfigs[m].electableSpecs.instanceSize"` to a Gen 2 instance size (`"M30_GEN_2"` or greater).

The maximum input/output operations per second (IOPS) depend on the selected `.instanceSize` and `.diskSizeGB`.
This parameter defaults to the standard IOPS value for the selected `.diskSizeGB`.
Changing this value impacts cluster cost.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskSizeGB</b></td>
        <td>number</td>
        <td>
          Storage capacity of instance data volumes expressed in gigabytes. Increase this number to add capacity.

 This value must be equal for all shards and node types.

 This value is not configurable on M0/M2/M5 clusters.

 MongoDB Cloud requires this parameter if you set `replicationSpecs`.

 If you specify a disk size below the minimum (10 GB), this parameter defaults to the minimum disk size value. 

 Storage charge calculations depend on whether you choose the default value or a custom value.

 The maximum value for disk storage cannot exceed 50 times the maximum RAM for the selected cluster. If you require more storage space, consider upgrading your cluster to a higher tier.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskThroughput</b></td>
        <td>integer</td>
        <td>
          Throughput (in MiB/s) provisioned for storage attached to this hardware. Only returned for Gen 2 instance sizes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>ebsVolumeType</b></td>
        <td>string</td>
        <td>
          Type of storage you want to attach to your AWS-provisioned cluster.

- `STANDARD` volume types can't exceed the default input/output operations per second (IOPS) rate for the selected volume size. 

- `PROVISIONED` volume types must fall within the allowable IOPS range for the selected volume size.

- `HIGH_PERFORMANCE` volume types use IO2 EBS volumes and must fall within the allowable IOPS range for the selected volume size.

NVMe clusters require either `PROVISIONED` or `HIGH_PERFORMANCE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>instanceSize</b></td>
        <td>string</td>
        <td>
          Hardware specification for the instance sizes in this region in this shard. Each instance size has a default storage and memory capacity. Electable nodes and read-only nodes (known as "base nodes") within a single shard must use the same instance size. Analytics nodes can scale independently from base nodes within a shard. Both base nodes and analytics nodes can scale independently from their equivalents in other shards. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>nodeCount</b></td>
        <td>integer</td>
        <td>
          Number of nodes of the given type for MongoDB Cloud to deploy to the region.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.effectiveReplicationSpecs[index].regionConfigs[index].autoScaling
<sup><sup>[↩ Parent](#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindex)</sup></sup>



Options that determine how this cluster handles resource scaling.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexautoscalingcompute">compute</a></b></td>
        <td>object</td>
        <td>
          Options that determine how this cluster handles CPU scaling.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexautoscalingdiskgb">diskGB</a></b></td>
        <td>object</td>
        <td>
          Setting that enables disk auto-scaling.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexautoscalingstorageconfig">storageConfig</a></b></td>
        <td>object</td>
        <td>
          Available in Public Preview: Settings that determine the per-shard data-size limit for this cluster. Applies only to Atlas INFINITE clusters. MongoDB Cloud accepts these settings only on `autoScaling` and rejects them on `analyticsAutoScaling`, including when you send them as `null`. In a request that includes `replicationSpecs`, omitting `storageConfig` or sending it as `null` or `{}` clears the limit. Omitting `replicationSpecs` preserves it.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.effectiveReplicationSpecs[index].regionConfigs[index].autoScaling.compute
<sup><sup>[↩ Parent](#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexautoscaling)</sup></sup>



Options that determine how this cluster handles CPU scaling.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether instance size reactive auto-scaling is enabled.

- Set to `true` to enable instance size reactive auto-scaling. If enabled, you must specify a value for `replicationSpecs[n].regionConfigs[m].autoScaling.compute.maxInstanceSize`.
- Set to `false` to disable instance size reactive auto-scaling.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>maxInstanceSize</b></td>
        <td>string</td>
        <td>
          Instance size boundary to which your cluster can automatically scale. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>minInstanceSize</b></td>
        <td>string</td>
        <td>
          Instance size boundary to which your cluster can automatically scale. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>scaleDownEnabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether the instance size may scale down via reactive auto-scaling. MongoDB Cloud requires this parameter if `replicationSpecs[n].regionConfigs[m].autoScaling.compute.enabled` is `true`. If you enable this option, specify a value for `replicationSpecs[n].regionConfigs[m].autoScaling.compute.minInstanceSize`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.effectiveReplicationSpecs[index].regionConfigs[index].autoScaling.diskGB
<sup><sup>[↩ Parent](#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexautoscaling)</sup></sup>



Setting that enables disk auto-scaling.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether this cluster enables disk auto-scaling. The maximum memory allowed for the selected cluster tier and the oplog size can limit storage auto-scaling.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.effectiveReplicationSpecs[index].regionConfigs[index].autoScaling.storageConfig
<sup><sup>[↩ Parent](#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindexautoscaling)</sup></sup>



Available in Public Preview: Settings that determine the per-shard data-size limit for this cluster. Applies only to Atlas INFINITE clusters. MongoDB Cloud accepts these settings only on `autoScaling` and rejects them on `analyticsAutoScaling`, including when you send them as `null`. In a request that includes `replicationSpecs`, omitting `storageConfig` or sending it as `null` or `{}` clears the limit. Omitting `replicationSpecs` preserves it.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>shardSizeLimitGB</b></td>
        <td>integer</td>
        <td>
          Available in Public Preview: Maximum data size that MongoDB Cloud allows each shard of this cluster to reach, expressed in gigabytes. MongoDB Cloud rejects writes to a shard that reaches the limit that it enforces. In `replicationSpecs`, this field reports the limit that you configured, and MongoDB Cloud omits it when you never configured one. In `effectiveReplicationSpecs`, this field reports the limit that MongoDB Cloud enforces: usually the limit that you configured, otherwise the default limit that MongoDB Cloud assigns when it creates or updates the cluster. This value may differ from the limit that you configured due to system-managed changes. This limit applies to every shard of the cluster; set the same value on each region configuration's `autoScaling`, as MongoDB Cloud rejects requests that specify differing values. You can set this only on Atlas INFINITE clusters: MongoDB Cloud rejects any request that names this field, including as `null`, for a cluster or node type that doesn't support it. In a request that includes `replicationSpecs`, omitting `shardSizeLimitGB` or sending it as `null` clears the limit. Omitting `replicationSpecs` preserves it.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.effectiveReplicationSpecs[index].regionConfigs[index].effectiveAnalyticsSpecs
<sup><sup>[↩ Parent](#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindex)</sup></sup>



The current hardware specifications for read only nodes in the region.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>diskIOPS</b></td>
        <td>integer</td>
        <td>
          Target IOPS (Input/Output Operations Per Second) desired for storage attached to this hardware. Only configurable for Gen 2 instance sizes.

 Change this parameter if you:

- set `"replicationSpecs[n].regionConfigs[m].providerName" : "GCP"`.
- set `"replicationSpecs[n].regionConfigs[m].electableSpecs.instanceSize"` to a Gen 2 instance size (`"M30_GEN_2"` or greater).

The maximum input/output operations per second (IOPS) depend on the selected `.instanceSize` and `.diskSizeGB`.
This parameter defaults to the standard IOPS value for the selected `.diskSizeGB`.
Changing this value impacts cluster cost.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskSizeGB</b></td>
        <td>number</td>
        <td>
          Storage capacity of instance data volumes expressed in gigabytes. Increase this number to add capacity.

 This value must be equal for all shards and node types.

 This value is not configurable on M0/M2/M5 clusters.

 MongoDB Cloud requires this parameter if you set `replicationSpecs`.

 If you specify a disk size below the minimum (10 GB), this parameter defaults to the minimum disk size value. 

 Storage charge calculations depend on whether you choose the default value or a custom value.

 The maximum value for disk storage cannot exceed 50 times the maximum RAM for the selected cluster. If you require more storage space, consider upgrading your cluster to a higher tier.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskThroughput</b></td>
        <td>integer</td>
        <td>
          Throughput (in MiB/s) provisioned for storage attached to this hardware. Only returned for Gen 2 instance sizes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>ebsVolumeType</b></td>
        <td>string</td>
        <td>
          Type of storage you want to attach to your AWS-provisioned cluster.

- `STANDARD` volume types can't exceed the default input/output operations per second (IOPS) rate for the selected volume size. 

- `PROVISIONED` volume types must fall within the allowable IOPS range for the selected volume size.

- `HIGH_PERFORMANCE` volume types use IO2 EBS volumes and must fall within the allowable IOPS range for the selected volume size.

NVMe clusters require either `PROVISIONED` or `HIGH_PERFORMANCE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>instanceSize</b></td>
        <td>string</td>
        <td>
          Hardware specification for the instance sizes in this region in this shard. Each instance size has a default storage and memory capacity. Electable nodes and read-only nodes (known as "base nodes") within a single shard must use the same instance size. Analytics nodes can scale independently from base nodes within a shard. Both base nodes and analytics nodes can scale independently from their equivalents in other shards. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>nodeCount</b></td>
        <td>integer</td>
        <td>
          Number of nodes of the given type for MongoDB Cloud to deploy to the region.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.effectiveReplicationSpecs[index].regionConfigs[index].effectiveElectableSpecs
<sup><sup>[↩ Parent](#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindex)</sup></sup>



The current hardware specifications for read only nodes in the region.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>diskIOPS</b></td>
        <td>integer</td>
        <td>
          Target IOPS (Input/Output Operations Per Second) desired for storage attached to this hardware. Only configurable for Gen 2 instance sizes.

 Change this parameter if you:

- set `"replicationSpecs[n].regionConfigs[m].providerName" : "GCP"`.
- set `"replicationSpecs[n].regionConfigs[m].electableSpecs.instanceSize"` to a Gen 2 instance size (`"M30_GEN_2"` or greater).

The maximum input/output operations per second (IOPS) depend on the selected `.instanceSize` and `.diskSizeGB`.
This parameter defaults to the standard IOPS value for the selected `.diskSizeGB`.
Changing this value impacts cluster cost.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskSizeGB</b></td>
        <td>number</td>
        <td>
          Storage capacity of instance data volumes expressed in gigabytes. Increase this number to add capacity.

 This value must be equal for all shards and node types.

 This value is not configurable on M0/M2/M5 clusters.

 MongoDB Cloud requires this parameter if you set `replicationSpecs`.

 If you specify a disk size below the minimum (10 GB), this parameter defaults to the minimum disk size value. 

 Storage charge calculations depend on whether you choose the default value or a custom value.

 The maximum value for disk storage cannot exceed 50 times the maximum RAM for the selected cluster. If you require more storage space, consider upgrading your cluster to a higher tier.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskThroughput</b></td>
        <td>integer</td>
        <td>
          Throughput (in MiB/s) provisioned for storage attached to this hardware. Only returned for Gen 2 instance sizes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>ebsVolumeType</b></td>
        <td>string</td>
        <td>
          Type of storage you want to attach to your AWS-provisioned cluster.

- `STANDARD` volume types can't exceed the default input/output operations per second (IOPS) rate for the selected volume size. 

- `PROVISIONED` volume types must fall within the allowable IOPS range for the selected volume size.

- `HIGH_PERFORMANCE` volume types use IO2 EBS volumes and must fall within the allowable IOPS range for the selected volume size.

NVMe clusters require either `PROVISIONED` or `HIGH_PERFORMANCE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>instanceSize</b></td>
        <td>string</td>
        <td>
          Hardware specification for the instance sizes in this region in this shard. Each instance size has a default storage and memory capacity. Electable nodes and read-only nodes (known as "base nodes") within a single shard must use the same instance size. Analytics nodes can scale independently from base nodes within a shard. Both base nodes and analytics nodes can scale independently from their equivalents in other shards. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>nodeCount</b></td>
        <td>integer</td>
        <td>
          Number of nodes of the given type for MongoDB Cloud to deploy to the region.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.effectiveReplicationSpecs[index].regionConfigs[index].effectiveReadOnlySpecs
<sup><sup>[↩ Parent](#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindex)</sup></sup>



The current hardware specifications for read only nodes in the region.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>diskIOPS</b></td>
        <td>integer</td>
        <td>
          Target IOPS (Input/Output Operations Per Second) desired for storage attached to this hardware. Only configurable for Gen 2 instance sizes.

 Change this parameter if you:

- set `"replicationSpecs[n].regionConfigs[m].providerName" : "GCP"`.
- set `"replicationSpecs[n].regionConfigs[m].electableSpecs.instanceSize"` to a Gen 2 instance size (`"M30_GEN_2"` or greater).

The maximum input/output operations per second (IOPS) depend on the selected `.instanceSize` and `.diskSizeGB`.
This parameter defaults to the standard IOPS value for the selected `.diskSizeGB`.
Changing this value impacts cluster cost.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskSizeGB</b></td>
        <td>number</td>
        <td>
          Storage capacity of instance data volumes expressed in gigabytes. Increase this number to add capacity.

 This value must be equal for all shards and node types.

 This value is not configurable on M0/M2/M5 clusters.

 MongoDB Cloud requires this parameter if you set `replicationSpecs`.

 If you specify a disk size below the minimum (10 GB), this parameter defaults to the minimum disk size value. 

 Storage charge calculations depend on whether you choose the default value or a custom value.

 The maximum value for disk storage cannot exceed 50 times the maximum RAM for the selected cluster. If you require more storage space, consider upgrading your cluster to a higher tier.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskThroughput</b></td>
        <td>integer</td>
        <td>
          Throughput (in MiB/s) provisioned for storage attached to this hardware. Only returned for Gen 2 instance sizes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>ebsVolumeType</b></td>
        <td>string</td>
        <td>
          Type of storage you want to attach to your AWS-provisioned cluster.

- `STANDARD` volume types can't exceed the default input/output operations per second (IOPS) rate for the selected volume size. 

- `PROVISIONED` volume types must fall within the allowable IOPS range for the selected volume size.

- `HIGH_PERFORMANCE` volume types use IO2 EBS volumes and must fall within the allowable IOPS range for the selected volume size.

NVMe clusters require either `PROVISIONED` or `HIGH_PERFORMANCE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>instanceSize</b></td>
        <td>string</td>
        <td>
          Hardware specification for the instance sizes in this region in this shard. Each instance size has a default storage and memory capacity. Electable nodes and read-only nodes (known as "base nodes") within a single shard must use the same instance size. Analytics nodes can scale independently from base nodes within a shard. Both base nodes and analytics nodes can scale independently from their equivalents in other shards. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>nodeCount</b></td>
        <td>integer</td>
        <td>
          Number of nodes of the given type for MongoDB Cloud to deploy to the region.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.effectiveReplicationSpecs[index].regionConfigs[index].electableSpecs
<sup><sup>[↩ Parent](#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindex)</sup></sup>



Hardware specifications for all electable nodes deployed in the region. Electable nodes can become the primary and can enable local reads. If you don't specify this option, MongoDB Cloud deploys no electable nodes to the region.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>diskIOPS</b></td>
        <td>integer</td>
        <td>
          Target IOPS (Input/Output Operations Per Second) desired for storage attached to this hardware. Only configurable for Gen 2 instance sizes.

 Change this parameter if you:

- set `"replicationSpecs[n].regionConfigs[m].providerName" : "GCP"`.
- set `"replicationSpecs[n].regionConfigs[m].electableSpecs.instanceSize"` to a Gen 2 instance size (`"M30_GEN_2"` or greater).

The maximum input/output operations per second (IOPS) depend on the selected `.instanceSize` and `.diskSizeGB`.
This parameter defaults to the standard IOPS value for the selected `.diskSizeGB`.
Changing this value impacts cluster cost.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskSizeGB</b></td>
        <td>number</td>
        <td>
          Storage capacity of instance data volumes expressed in gigabytes. Increase this number to add capacity.

 This value must be equal for all shards and node types.

 This value is not configurable on M0/M2/M5 clusters.

 MongoDB Cloud requires this parameter if you set `replicationSpecs`.

 If you specify a disk size below the minimum (10 GB), this parameter defaults to the minimum disk size value. 

 Storage charge calculations depend on whether you choose the default value or a custom value.

 The maximum value for disk storage cannot exceed 50 times the maximum RAM for the selected cluster. If you require more storage space, consider upgrading your cluster to a higher tier.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskThroughput</b></td>
        <td>integer</td>
        <td>
          Throughput (in MiB/s) provisioned for storage attached to this hardware. Only returned for Gen 2 instance sizes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>ebsVolumeType</b></td>
        <td>string</td>
        <td>
          Type of storage you want to attach to your AWS-provisioned cluster.

- `STANDARD` volume types can't exceed the default input/output operations per second (IOPS) rate for the selected volume size. 

- `PROVISIONED` volume types must fall within the allowable IOPS range for the selected volume size.

- `HIGH_PERFORMANCE` volume types use IO2 EBS volumes and must fall within the allowable IOPS range for the selected volume size.

NVMe clusters require either `PROVISIONED` or `HIGH_PERFORMANCE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>effectiveInstanceSize</b></td>
        <td>string</td>
        <td>
          The true tenant instance size. This is present to support backwards compatibility for deprecated provider types and/or instance sizes. Possible values are `FLEX`, `M2`, `M5`, and `M0`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>instanceSize</b></td>
        <td>string</td>
        <td>
          Hardware specification for the instances in this M0/M2/M5 tier cluster. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, `R600`, `M0`, `M2`, and `M5`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>nodeCount</b></td>
        <td>integer</td>
        <td>
          Number of nodes of the given type for MongoDB Cloud to deploy to the region.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.effectiveReplicationSpecs[index].regionConfigs[index].readOnlySpecs
<sup><sup>[↩ Parent](#clusterstatusv20250312effectivereplicationspecsindexregionconfigsindex)</sup></sup>



The current hardware specifications for read only nodes in the region.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>diskIOPS</b></td>
        <td>integer</td>
        <td>
          Target IOPS (Input/Output Operations Per Second) desired for storage attached to this hardware. Only configurable for Gen 2 instance sizes.

 Change this parameter if you:

- set `"replicationSpecs[n].regionConfigs[m].providerName" : "GCP"`.
- set `"replicationSpecs[n].regionConfigs[m].electableSpecs.instanceSize"` to a Gen 2 instance size (`"M30_GEN_2"` or greater).

The maximum input/output operations per second (IOPS) depend on the selected `.instanceSize` and `.diskSizeGB`.
This parameter defaults to the standard IOPS value for the selected `.diskSizeGB`.
Changing this value impacts cluster cost.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskSizeGB</b></td>
        <td>number</td>
        <td>
          Storage capacity of instance data volumes expressed in gigabytes. Increase this number to add capacity.

 This value must be equal for all shards and node types.

 This value is not configurable on M0/M2/M5 clusters.

 MongoDB Cloud requires this parameter if you set `replicationSpecs`.

 If you specify a disk size below the minimum (10 GB), this parameter defaults to the minimum disk size value. 

 Storage charge calculations depend on whether you choose the default value or a custom value.

 The maximum value for disk storage cannot exceed 50 times the maximum RAM for the selected cluster. If you require more storage space, consider upgrading your cluster to a higher tier.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskThroughput</b></td>
        <td>integer</td>
        <td>
          Throughput (in MiB/s) provisioned for storage attached to this hardware. Only returned for Gen 2 instance sizes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>ebsVolumeType</b></td>
        <td>string</td>
        <td>
          Type of storage you want to attach to your AWS-provisioned cluster.

- `STANDARD` volume types can't exceed the default input/output operations per second (IOPS) rate for the selected volume size. 

- `PROVISIONED` volume types must fall within the allowable IOPS range for the selected volume size.

- `HIGH_PERFORMANCE` volume types use IO2 EBS volumes and must fall within the allowable IOPS range for the selected volume size.

NVMe clusters require either `PROVISIONED` or `HIGH_PERFORMANCE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>instanceSize</b></td>
        <td>string</td>
        <td>
          Hardware specification for the instance sizes in this region in this shard. Each instance size has a default storage and memory capacity. Electable nodes and read-only nodes (known as "base nodes") within a single shard must use the same instance size. Analytics nodes can scale independently from base nodes within a shard. Both base nodes and analytics nodes can scale independently from their equivalents in other shards. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>nodeCount</b></td>
        <td>integer</td>
        <td>
          Number of nodes of the given type for MongoDB Cloud to deploy to the region.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.mongoDBEmployeeAccessGrant
<sup><sup>[↩ Parent](#clusterstatusv20250312)</sup></sup>



MongoDB employee granted access level and expiration for a cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>expirationTime</b></td>
        <td>string</td>
        <td>
          Expiration date for the employee access grant. This parameter expresses its value in the ISO 8601 timestamp format in UTC.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>grantType</b></td>
        <td>string</td>
        <td>
          Level of access to grant to MongoDB Employees. Possible values are `CLUSTER_DATABASE_LOGS`, `CLUSTER_INFRASTRUCTURE`, and `CLUSTER_INFRASTRUCTURE_AND_APP_SERVICES_SYNC_DATA`.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#clusterstatusv20250312mongodbemployeeaccessgrantlinksindex">links</a></b></td>
        <td>[]object</td>
        <td>
          List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.mongoDBEmployeeAccessGrant.links[index]
<sup><sup>[↩ Parent](#clusterstatusv20250312mongodbemployeeaccessgrant)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>href</b></td>
        <td>string</td>
        <td>
          Uniform Resource Locator (URL) that points another API resource to which this response has some relationship. This URL often begins with `https://cloud.mongodb.com/api/atlas`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>rel</b></td>
        <td>string</td>
        <td>
          Uniform Resource Locator (URL) that defines the semantic relationship between this resource and another API resource. This URL often begins with `https://cloud.mongodb.com/api/atlas`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Cluster.status.v20250312.searchAutoMigration
<sup><sup>[↩ Parent](#clusterstatusv20250312)</sup></sup>



Configuration for automatically adding Dedicated Search Nodes on eligible Atlas Infinite clusters. This setting has no effect on Atlas Core clusters.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>disabled</b></td>
        <td>boolean</td>
        <td>
          Flag that disables future automatic Search Node provisioning. Defaults to false on creation. Omission on update preserves the stored choice. Disabling retains existing Search Nodes and allows in-flight migrations to continue. Enabling does not bypass resource policies; if indexes exceed the migration threshold, the next eligible evaluation may start provisioning.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## DatabaseUser
<sup><sup>[↩ Parent](#atlasgeneratedmongodbcomv1 )</sup></sup>






A databaseuser, managed by the MongoDB Kubernetes Atlas Operator.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>atlas.generated.mongodb.com/v1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>DatabaseUser</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#databaseuserspec">spec</a></b></td>
        <td>object</td>
        <td>
          Specification of the databaseuser supporting the following versions:

- v20250312

At most one versioned spec can be specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.v20250312.groupId) && has(self.connectionSecretRef)) || (!has(self.v20250312.groupId)): spec.connectionSecretRef must be set if spec.v20250312.groupId is set.</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#databaseuserstatus">status</a></b></td>
        <td>object</td>
        <td>
          Most recently observed read-only status of the databaseuser for the specified resource version. This data may not be up to date and is populated by the system. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### DatabaseUser.spec
<sup><sup>[↩ Parent](#databaseuser)</sup></sup>



Specification of the databaseuser supporting the following versions:

- v20250312

At most one versioned spec can be specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#databaseuserspecconnectionsecretref">connectionSecretRef</a></b></td>
        <td>object</td>
        <td>
          SENSITIVE FIELD

Reference to a secret containing the credentials to setup the connection to Atlas.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#databaseuserspecv20250312">v20250312</a></b></td>
        <td>object</td>
        <td>
          The spec of the databaseuser resource for version v20250312.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.groupId) && !has(self.groupRef)) || (!has(self.groupId) && has(self.groupRef)): groupId and groupRef are mutually exclusive; only one of them can be set</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### DatabaseUser.spec.connectionSecretRef
<sup><sup>[↩ Parent](#databaseuserspec)</sup></sup>



SENSITIVE FIELD

Reference to a secret containing the credentials to setup the connection to Atlas.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the secret containing the Atlas credentials.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### DatabaseUser.spec.v20250312
<sup><sup>[↩ Parent](#databaseuserspec)</sup></sup>



The spec of the databaseuser resource for version v20250312.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#databaseuserspecv20250312entry">entry</a></b></td>
        <td>object</td>
        <td>
          The entry fields of the databaseuser resource spec. These fields can be set for creating and updating databaseusers.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupId</b></td>
        <td>string</td>
        <td>
          Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.

**NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.<br/>
          <br/>
            <i>Validations</i>:<li>self == oldSelf: groupId cannot be modified after creation</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#databaseuserspecv20250312groupref">groupRef</a></b></td>
        <td>object</td>
        <td>
          A reference to a "Group" resource.
The value of "$.status.v20250312.id" will be used to set "groupId".
Mutually exclusive with the "groupId" property.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### DatabaseUser.spec.v20250312.entry
<sup><sup>[↩ Parent](#databaseuserspecv20250312)</sup></sup>



The entry fields of the databaseuser resource spec. These fields can be set for creating and updating databaseusers.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>databaseName</b></td>
        <td>string</td>
        <td>
          The database against which the database user authenticates. Database users must provide both a username and authentication database to log into MongoDB. If the user authenticates with AWS IAM, x.509, LDAP, or OIDC Workload this value should be `$external`. If the user authenticates with SCRAM-SHA or OIDC Workforce, this value should be `admin`.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#databaseuserspecv20250312entryrolesindex">roles</a></b></td>
        <td>[]object</td>
        <td>
          List that provides the pairings of one role with one applicable database.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>username</b></td>
        <td>string</td>
        <td>
          Human-readable label that represents the user that authenticates to MongoDB. The format of this label depends on the method of authentication:

| Authentication Method | Parameter Needed | Parameter Value | username Format |
|---|---|---|---|
| AWS IAM | `awsIAMType` | `ROLE` | <abbr title="Amazon Resource Name">ARN</abbr> |
| AWS IAM | `awsIAMType` | `USER` | <abbr title="Amazon Resource Name">ARN</abbr> |
| x.509 | `x509Type` | `CUSTOMER` | [RFC 2253](https://tools.ietf.org/html/2253) Distinguished Name |
| x.509 | `x509Type` | `MANAGED` | [RFC 2253](https://tools.ietf.org/html/2253) Distinguished Name |
| LDAP | `ldapAuthType` | `USER` | [RFC 2253](https://tools.ietf.org/html/2253) Distinguished Name |
| LDAP | `ldapAuthType` | `GROUP` | [RFC 2253](https://tools.ietf.org/html/2253) Distinguished Name |
| OIDC Workforce or Workload | `oidcAuthType` | `IDP_GROUP` | Atlas OIDC IdP ID (found in federation settings), followed by a '/', followed by a group identifier from the IdP's configured `groupsClaim`. Use when the IdP's `authorizationType` is `GROUP`. The groups claim can be a custom claim, such as `roles`. |
| OIDC Workforce or Workload | `oidcAuthType` | `USER` | Atlas OIDC IdP ID (found in federation settings), followed by a '/', followed by a user identifier from the IdP's configured `userClaim`. Use when the IdP's `authorizationType` is `USER`. |
| SCRAM-SHA | `awsIAMType`, `x509Type`, `ldapAuthType`, `oidcAuthType` | `NONE` | Alphanumeric string |
<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>awsIAMType</b></td>
        <td>string</td>
        <td>
          Human-readable label that indicates whether the new database user authenticates with the Amazon Web Services (AWS) Identity and Access Management (IAM) credentials associated with the user or the user's role. Possible values are `NONE`, `USER`, and `ROLE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>deleteAfterDate</b></td>
        <td>string</td>
        <td>
          Date and time when MongoDB Cloud deletes the user. This parameter expresses its value in the ISO 8601 timestamp format in UTC and can include the time zone designation. You must specify a future date that falls within one week of making the Application Programming Interface (API) request.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>description</b></td>
        <td>string</td>
        <td>
          Description of this database user.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#databaseuserspecv20250312entrylabelsindex">labels</a></b></td>
        <td>[]object</td>
        <td>
          List that contains the key-value pairs for tagging and categorizing the MongoDB database user. The labels that you define do not appear in the console.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>ldapAuthType</b></td>
        <td>string</td>
        <td>
          Part of the Lightweight Directory Access Protocol (LDAP) record that the database uses to authenticate this database user on the LDAP host. Possible values are `NONE`, `GROUP`, and `USER`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>oidcAuthType</b></td>
        <td>string</td>
        <td>
          Human-readable label that indicates whether the new database user or group authenticates with OIDC federated authentication. To create a federated authentication user, specify the value of USER in this field. To create a federated authentication group, specify the value of `IDP_GROUP` in this field. Additional possible values are `NONE` and `USER`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#databaseuserspecv20250312entrypasswordsecretref">passwordSecretRef</a></b></td>
        <td>object</td>
        <td>
          SENSITIVE FIELD

Reference to a secret containing data for the "password" field:

Alphanumeric string that authenticates this database user against the database specified in `databaseName`. To authenticate with SCRAM-SHA, you must specify this parameter. This parameter doesn't appear in this response.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#databaseuserspecv20250312entryscopesindex">scopes</a></b></td>
        <td>[]object</td>
        <td>
          List that contains clusters, MongoDB Atlas Data Lakes, and MongoDB Atlas Streams Workspaces that this database user can access. If omitted, MongoDB Cloud grants the database user access to all the clusters, MongoDB Atlas Data Lakes, and MongoDB Atlas Streams Workspaces in the project.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>x509Type</b></td>
        <td>string</td>
        <td>
          X.509 method that MongoDB Cloud uses to authenticate the database user.

- For application-managed X.509, specify `MANAGED`.
- For self-managed X.509, specify `CUSTOMER`.

Users created with the `CUSTOMER` method require a Common Name (CN) in the **username** parameter. You must create externally authenticated users on the `$external` database. Additional possible values are `NONE`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### DatabaseUser.spec.v20250312.entry.roles[index]
<sup><sup>[↩ Parent](#databaseuserspecv20250312entry)</sup></sup>



Range of resources available to this database user.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>databaseName</b></td>
        <td>string</td>
        <td>
          Database to which the user is granted access privileges.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>roleName</b></td>
        <td>string</td>
        <td>
          Human-readable label that identifies a group of privileges assigned to a database user. This value can either be a built-in role or a custom role. Possible values are `atlasAdmin`, `backup`, `clusterMonitor`, `dbAdmin`, `dbAdminAnyDatabase`, `enableSharding`, `read`, `readAnyDatabase`, `readWrite`, `readWriteAnyDatabase`, and `<a custom role name>`.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>collectionName</b></td>
        <td>string</td>
        <td>
          Collection on which this role applies.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### DatabaseUser.spec.v20250312.entry.labels[index]
<sup><sup>[↩ Parent](#databaseuserspecv20250312entry)</sup></sup>



Human-readable labels applied to this MongoDB Cloud component.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          Key applied to tag and categorize this component.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Value set to the Key applied to tag and categorize this component.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### DatabaseUser.spec.v20250312.entry.passwordSecretRef
<sup><sup>[↩ Parent](#databaseuserspecv20250312entry)</sup></sup>



SENSITIVE FIELD

Reference to a secret containing data for the "password" field:

Alphanumeric string that authenticates this database user against the database specified in `databaseName`. To authenticate with SCRAM-SHA, you must specify this parameter. This parameter doesn't appear in this response.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the secret containing the sensitive field value.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          Key of the secret data containing the sensitive field value, defaults to "password".<br/>
          <br/>
            <i>Default</i>: password<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### DatabaseUser.spec.v20250312.entry.scopes[index]
<sup><sup>[↩ Parent](#databaseuserspecv20250312entry)</sup></sup>



Range of resources available to this database user.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Human-readable label that identifies the cluster or MongoDB Atlas Data Lake that this database user can access.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          Category of resource that this database user can access. Possible values are `CLUSTER`, `DATA_LAKE`, and `STREAM`.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### DatabaseUser.spec.v20250312.groupRef
<sup><sup>[↩ Parent](#databaseuserspecv20250312)</sup></sup>



A reference to a "Group" resource.
The value of "$.status.v20250312.id" will be used to set "groupId".
Mutually exclusive with the "groupId" property.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the "Group" resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### DatabaseUser.status
<sup><sup>[↩ Parent](#databaseuser)</sup></sup>



Most recently observed read-only status of the databaseuser for the specified resource version. This data may not be up to date and is populated by the system. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#databaseuserstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          Represents the latest available observations of a resource's current state.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#databaseuserstatusv20250312">v20250312</a></b></td>
        <td>object</td>
        <td>
          The last observed Atlas state of the databaseuser resource for version v20250312.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### DatabaseUser.status.conditions[index]
<sup><sup>[↩ Parent](#databaseuserstatus)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>status</b></td>
        <td>string</td>
        <td>
          Status of the condition, one of True, False, Unknown.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          Type of condition.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          Last time the condition transitioned from one status to another.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          A human readable message indicating details about the transition.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          The reason for the condition's last transition.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### DatabaseUser.status.v20250312
<sup><sup>[↩ Parent](#databaseuserstatus)</sup></sup>



The last observed Atlas state of the databaseuser resource for version v20250312.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>databaseName</b></td>
        <td>string</td>
        <td>
          The database against which the database user authenticates. Database users must provide both a username and authentication database to log into MongoDB. If the user authenticates with AWS IAM, x.509, LDAP, or OIDC Workload this value should be `$external`. If the user authenticates with SCRAM-SHA or OIDC Workforce, this value should be `admin`.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>groupId</b></td>
        <td>string</td>
        <td>
          Unique 24-hexadecimal digit string that identifies the project.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>username</b></td>
        <td>string</td>
        <td>
          Human-readable label that represents the user that authenticates to MongoDB. The format of this label depends on the method of authentication:

| Authentication Method | Parameter Needed | Parameter Value | username Format |
|---|---|---|---|
| AWS IAM | `awsIAMType` | `ROLE` | <abbr title="Amazon Resource Name">ARN</abbr> |
| AWS IAM | `awsIAMType` | `USER` | <abbr title="Amazon Resource Name">ARN</abbr> |
| x.509 | `x509Type` | `CUSTOMER` | [RFC 2253](https://tools.ietf.org/html/2253) Distinguished Name |
| x.509 | `x509Type` | `MANAGED` | [RFC 2253](https://tools.ietf.org/html/2253) Distinguished Name |
| LDAP | `ldapAuthType` | `USER` | [RFC 2253](https://tools.ietf.org/html/2253) Distinguished Name |
| LDAP | `ldapAuthType` | `GROUP` | [RFC 2253](https://tools.ietf.org/html/2253) Distinguished Name |
| OIDC Workforce or Workload | `oidcAuthType` | `IDP_GROUP` | Atlas OIDC IdP ID (found in federation settings), followed by a '/', followed by a group identifier from the IdP's configured `groupsClaim`. Use when the IdP's `authorizationType` is `GROUP`. The groups claim can be a custom claim, such as `roles`. |
| OIDC Workforce or Workload | `oidcAuthType` | `USER` | Atlas OIDC IdP ID (found in federation settings), followed by a '/', followed by a user identifier from the IdP's configured `userClaim`. Use when the IdP's `authorizationType` is `USER`. |
| SCRAM-SHA | `awsIAMType`, `x509Type`, `ldapAuthType`, `oidcAuthType` | `NONE` | Alphanumeric string |
<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>

## FlexCluster
<sup><sup>[↩ Parent](#atlasgeneratedmongodbcomv1 )</sup></sup>






A flexcluster, managed by the MongoDB Kubernetes Atlas Operator.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>atlas.generated.mongodb.com/v1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>FlexCluster</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#flexclusterspec">spec</a></b></td>
        <td>object</td>
        <td>
          Specification of the flexcluster supporting the following versions:

- v20250312

At most one versioned spec can be specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.v20250312.groupId) && has(self.connectionSecretRef)) || (!has(self.v20250312.groupId)): spec.connectionSecretRef must be set if spec.v20250312.groupId is set.</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#flexclusterstatus">status</a></b></td>
        <td>object</td>
        <td>
          Most recently observed read-only status of the flexcluster for the specified resource version. This data may not be up to date and is populated by the system. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### FlexCluster.spec
<sup><sup>[↩ Parent](#flexcluster)</sup></sup>



Specification of the flexcluster supporting the following versions:

- v20250312

At most one versioned spec can be specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#flexclusterspecconnectionsecretref">connectionSecretRef</a></b></td>
        <td>object</td>
        <td>
          SENSITIVE FIELD

Reference to a secret containing the credentials to setup the connection to Atlas.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#flexclusterspecv20250312">v20250312</a></b></td>
        <td>object</td>
        <td>
          The spec of the flexcluster resource for version v20250312.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.groupId) && !has(self.groupRef)) || (!has(self.groupId) && has(self.groupRef)): groupId and groupRef are mutually exclusive; only one of them can be set</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### FlexCluster.spec.connectionSecretRef
<sup><sup>[↩ Parent](#flexclusterspec)</sup></sup>



SENSITIVE FIELD

Reference to a secret containing the credentials to setup the connection to Atlas.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the secret containing the Atlas credentials.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### FlexCluster.spec.v20250312
<sup><sup>[↩ Parent](#flexclusterspec)</sup></sup>



The spec of the flexcluster resource for version v20250312.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#flexclusterspecv20250312entry">entry</a></b></td>
        <td>object</td>
        <td>
          The entry fields of the flexcluster resource spec. These fields can be set for creating and updating flexclusters.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupId</b></td>
        <td>string</td>
        <td>
          Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.

**NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.<br/>
          <br/>
            <i>Validations</i>:<li>self == oldSelf: groupId cannot be modified after creation</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#flexclusterspecv20250312groupref">groupRef</a></b></td>
        <td>object</td>
        <td>
          A reference to a "Group" resource.
The value of "$.status.v20250312.id" will be used to set "groupId".
Mutually exclusive with the "groupId" property.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### FlexCluster.spec.v20250312.entry
<sup><sup>[↩ Parent](#flexclusterspecv20250312)</sup></sup>



The entry fields of the flexcluster resource spec. These fields can be set for creating and updating flexclusters.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Human-readable label that identifies the instance.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#flexclusterspecv20250312entryprovidersettings">providerSettings</a></b></td>
        <td>object</td>
        <td>
          Group of cloud provider settings that configure the provisioned MongoDB flex cluster.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>databaseEdition</b></td>
        <td>string</td>
        <td>
          Available in Public Preview: Optional field that indicates whether your tenant cluster will be upgraded to Atlas INFINITE or CORE. Possible values are `CORE` and `INFINITE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#flexclusterspecv20250312entrytagsindex">tags</a></b></td>
        <td>[]object</td>
        <td>
          List that contains key-value pairs between 1 to 255 characters in length for tagging and categorizing the instance.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>terminationProtectionEnabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether termination protection is enabled on the cluster. If set to `true`, MongoDB Cloud won't delete the cluster. If set to `false`, MongoDB Cloud will delete the cluster.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### FlexCluster.spec.v20250312.entry.providerSettings
<sup><sup>[↩ Parent](#flexclusterspecv20250312entry)</sup></sup>



Group of cloud provider settings that configure the provisioned MongoDB flex cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>backingProviderName</b></td>
        <td>string</td>
        <td>
          Cloud service provider on which MongoDB Cloud provisioned the flex cluster. Possible values are `AWS`, `AZURE`, and `GCP`.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>regionName</b></td>
        <td>string</td>
        <td>
          Human-readable label that identifies the geographic location of your MongoDB flex cluster. The region you choose can affect network latency for clients accessing your databases. For a complete list of region names, see [AWS](https://docs.atlas.mongodb.com/reference/amazon-aws/#std-label-amazon-aws), [GCP](https://docs.atlas.mongodb.com/reference/google-gcp/), and [Azure](https://docs.atlas.mongodb.com/reference/microsoft-azure/).<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### FlexCluster.spec.v20250312.entry.tags[index]
<sup><sup>[↩ Parent](#flexclusterspecv20250312entry)</sup></sup>



Key-value pair that tags and categorizes a MongoDB Cloud organization, project, or cluster. For example, `environment : production`.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          Constant that defines the set of the tag. For example, `environment` in the `environment : production` tag.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Variable that belongs to the set of the tag. For example, `production` in the `environment : production` tag.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### FlexCluster.spec.v20250312.groupRef
<sup><sup>[↩ Parent](#flexclusterspecv20250312)</sup></sup>



A reference to a "Group" resource.
The value of "$.status.v20250312.id" will be used to set "groupId".
Mutually exclusive with the "groupId" property.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the "Group" resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### FlexCluster.status
<sup><sup>[↩ Parent](#flexcluster)</sup></sup>



Most recently observed read-only status of the flexcluster for the specified resource version. This data may not be up to date and is populated by the system. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#flexclusterstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          Represents the latest available observations of a resource's current state.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#flexclusterstatusv20250312">v20250312</a></b></td>
        <td>object</td>
        <td>
          The last observed Atlas state of the flexcluster resource for version v20250312.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### FlexCluster.status.conditions[index]
<sup><sup>[↩ Parent](#flexclusterstatus)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>status</b></td>
        <td>string</td>
        <td>
          Status of the condition, one of True, False, Unknown.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          Type of condition.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          Last time the condition transitioned from one status to another.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          A human readable message indicating details about the transition.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          The reason for the condition's last transition.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### FlexCluster.status.v20250312
<sup><sup>[↩ Parent](#flexclusterstatus)</sup></sup>



The last observed Atlas state of the flexcluster resource for version v20250312.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#flexclusterstatusv20250312providersettings">providerSettings</a></b></td>
        <td>object</td>
        <td>
          Group of cloud provider settings that configure the provisioned MongoDB flex cluster.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b><a href="#flexclusterstatusv20250312backupsettings">backupSettings</a></b></td>
        <td>object</td>
        <td>
          Flex backup configuration.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>clusterType</b></td>
        <td>string</td>
        <td>
          Flex cluster topology. Possible values are `REPLICASET`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#flexclusterstatusv20250312connectionstrings">connectionStrings</a></b></td>
        <td>object</td>
        <td>
          Collection of Uniform Resource Locators that point to the MongoDB database.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>createDate</b></td>
        <td>string</td>
        <td>
          Date and time when MongoDB Cloud created this instance. This parameter expresses its value in ISO 8601 format in UTC.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>databaseEdition</b></td>
        <td>string</td>
        <td>
          Available in Public Preview: Optional field that indicates whether your tenant cluster will be upgraded to Atlas INFINITE or CORE. Possible values are `CORE` and `INFINITE`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupId</b></td>
        <td>string</td>
        <td>
          Unique 24-hexadecimal character string that identifies the project.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          Unique 24-hexadecimal digit string that identifies the instance.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>mongoDBVersion</b></td>
        <td>string</td>
        <td>
          Version of MongoDB that the instance runs.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Human-readable label that identifies the instance.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>stateName</b></td>
        <td>string</td>
        <td>
          Human-readable label that indicates any current activity being taken on this cluster by the Atlas control plane. With the exception of CREATING and DELETING states, clusters should always be available and have a Primary node even when in states indicating ongoing activity.

 - `IDLE`: Atlas is making no changes to this cluster and all changes requested via the UI or API can be assumed to have been applied.
 - `CREATING`: A cluster being provisioned for the very first time returns state CREATING until it is ready for connections. Ensure IP Access List and DB Users are configured before attempting to connect.
 - `UPDATING`: A change requested via the UI, API, AutoScaling, or other scheduled activity is taking place.
 - `DELETING`: The cluster is in the process of deletion and will soon be deleted.
 - `REPAIRING`: One or more nodes in the cluster are being returned to service by the Atlas control plane. Other nodes should continue to provide service as normal.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>versionReleaseSystem</b></td>
        <td>string</td>
        <td>
          Method by which the cluster maintains the MongoDB versions. Possible values are `LTS`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### FlexCluster.status.v20250312.providerSettings
<sup><sup>[↩ Parent](#flexclusterstatusv20250312)</sup></sup>



Group of cloud provider settings that configure the provisioned MongoDB flex cluster.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>backingProviderName</b></td>
        <td>string</td>
        <td>
          Cloud service provider on which MongoDB Cloud provisioned the flex cluster. Possible values are `AWS`, `AZURE`, and `GCP`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>diskSizeGB</b></td>
        <td>number</td>
        <td>
          Storage capacity available to the flex cluster expressed in gigabytes.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>providerName</b></td>
        <td>string</td>
        <td>
          Human-readable label that identifies the provider type. Possible values are `FLEX`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>regionName</b></td>
        <td>string</td>
        <td>
          Human-readable label that identifies the geographic location of your MongoDB flex cluster. The region you choose can affect network latency for clients accessing your databases. For a complete list of region names, see [AWS](https://docs.atlas.mongodb.com/reference/amazon-aws/#std-label-amazon-aws), [GCP](https://docs.atlas.mongodb.com/reference/google-gcp/), and [Azure](https://docs.atlas.mongodb.com/reference/microsoft-azure/).<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### FlexCluster.status.v20250312.backupSettings
<sup><sup>[↩ Parent](#flexclusterstatusv20250312)</sup></sup>



Flex backup configuration.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>enabled</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether backups are performed for this flex cluster. Backup uses flex cluster backups.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### FlexCluster.status.v20250312.connectionStrings
<sup><sup>[↩ Parent](#flexclusterstatusv20250312)</sup></sup>



Collection of Uniform Resource Locators that point to the MongoDB database.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>standard</b></td>
        <td>string</td>
        <td>
          Public connection string that you can use to connect to this cluster. This connection string uses the `mongodb://` protocol.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>standardSrv</b></td>
        <td>string</td>
        <td>
          Public connection string that you can use to connect to this flex cluster. This connection string uses the `mongodb+srv://` protocol.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## Group
<sup><sup>[↩ Parent](#atlasgeneratedmongodbcomv1 )</sup></sup>






A group, managed by the MongoDB Kubernetes Atlas Operator.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>atlas.generated.mongodb.com/v1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>Group</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#groupspec">spec</a></b></td>
        <td>object</td>
        <td>
          Specification of the group supporting the following versions:

- v20250312

At most one versioned spec can be specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#groupstatus">status</a></b></td>
        <td>object</td>
        <td>
          Most recently observed read-only status of the group for the specified resource version. This data may not be up to date and is populated by the system. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Group.spec
<sup><sup>[↩ Parent](#group)</sup></sup>



Specification of the group supporting the following versions:

- v20250312

At most one versioned spec can be specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#groupspecconnectionsecretref">connectionSecretRef</a></b></td>
        <td>object</td>
        <td>
          SENSITIVE FIELD

Reference to a secret containing the credentials to setup the connection to Atlas.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#groupspecv20250312">v20250312</a></b></td>
        <td>object</td>
        <td>
          The spec of the group resource for version v20250312.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Group.spec.connectionSecretRef
<sup><sup>[↩ Parent](#groupspec)</sup></sup>



SENSITIVE FIELD

Reference to a secret containing the credentials to setup the connection to Atlas.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the secret containing the Atlas credentials.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Group.spec.v20250312
<sup><sup>[↩ Parent](#groupspec)</sup></sup>



The spec of the group resource for version v20250312.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#groupspecv20250312entry">entry</a></b></td>
        <td>object</td>
        <td>
          The entry fields of the group resource spec. These fields can be set for creating and updating groups.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>projectOwnerId</b></td>
        <td>string</td>
        <td>
          Unique 24-hexadecimal digit string that identifies the MongoDB Cloud user to whom to grant the Project Owner role on the specified project. If you set this parameter, it overrides the default value of the oldest Organization Owner.<br/>
          <br/>
            <i>Validations</i>:<li>self == oldSelf: projectOwnerId cannot be modified after creation</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Group.spec.v20250312.entry
<sup><sup>[↩ Parent](#groupspecv20250312)</sup></sup>



The entry fields of the group resource spec. These fields can be set for creating and updating groups.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Human-readable label that identifies the project included in the MongoDB Cloud organization.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>orgId</b></td>
        <td>string</td>
        <td>
          Unique 24-hexadecimal digit string that identifies the MongoDB Cloud organization to which the project belongs.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>regionUsageRestrictions</b></td>
        <td>string</td>
        <td>
          Applies to Atlas for Government only.

In Commercial Atlas, this field will be rejected in requests and missing in responses.

This field sets restrictions on available regions in the project.

`COMMERCIAL_FEDRAMP_REGIONS_ONLY`: Only allows deployments in FedRAMP Moderate regions.

`GOV_REGIONS_ONLY`: Only allows deployments in GovCloud regions.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#groupspecv20250312entrytagsindex">tags</a></b></td>
        <td>[]object</td>
        <td>
          List that contains key-value pairs between 1 to 255 characters in length for tagging and categorizing the project.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>withDefaultAlertsSettings</b></td>
        <td>boolean</td>
        <td>
          Flag that indicates whether to create the project with default alert settings.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Group.spec.v20250312.entry.tags[index]
<sup><sup>[↩ Parent](#groupspecv20250312entry)</sup></sup>



Key-value pair that tags and categorizes a MongoDB Cloud organization, project, or cluster. For example, `environment : production`.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>key</b></td>
        <td>string</td>
        <td>
          Constant that defines the set of the tag. For example, `environment` in the `environment : production` tag.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>value</b></td>
        <td>string</td>
        <td>
          Variable that belongs to the set of the tag. For example, `production` in the `environment : production` tag.<br/>
        </td>
        <td>true</td>
      </tr></tbody>
</table>


### Group.status
<sup><sup>[↩ Parent](#group)</sup></sup>



Most recently observed read-only status of the group for the specified resource version. This data may not be up to date and is populated by the system. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#groupstatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          Represents the latest available observations of a resource's current state.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#groupstatusv20250312">v20250312</a></b></td>
        <td>object</td>
        <td>
          The last observed Atlas state of the group resource for version v20250312.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Group.status.conditions[index]
<sup><sup>[↩ Parent](#groupstatus)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>status</b></td>
        <td>string</td>
        <td>
          Status of the condition, one of True, False, Unknown.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          Type of condition.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          Last time the condition transitioned from one status to another.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          A human readable message indicating details about the transition.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          The reason for the condition's last transition.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### Group.status.v20250312
<sup><sup>[↩ Parent](#groupstatus)</sup></sup>



The last observed Atlas state of the group resource for version v20250312.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>clusterCount</b></td>
        <td>integer</td>
        <td>
          Quantity of MongoDB Cloud clusters deployed in this project.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>created</b></td>
        <td>string</td>
        <td>
          Date and time when MongoDB Cloud created this project. This parameter expresses its value in the ISO 8601 timestamp format in UTC.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>id</b></td>
        <td>string</td>
        <td>
          Unique 24-hexadecimal digit string that identifies the MongoDB Cloud project.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

## IPAccessListEntry
<sup><sup>[↩ Parent](#atlasgeneratedmongodbcomv1 )</sup></sup>






A ipaccesslistentry, managed by the MongoDB Kubernetes Atlas Operator.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
      <td><b>apiVersion</b></td>
      <td>string</td>
      <td>atlas.generated.mongodb.com/v1</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b>kind</b></td>
      <td>string</td>
      <td>IPAccessListEntry</td>
      <td>true</td>
      </tr>
      <tr>
      <td><b><a href="https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.27/#objectmeta-v1-meta">metadata</a></b></td>
      <td>object</td>
      <td>Refer to the Kubernetes API documentation for the fields of the `metadata` field.</td>
      <td>true</td>
      </tr><tr>
        <td><b><a href="#ipaccesslistentryspec">spec</a></b></td>
        <td>object</td>
        <td>
          Specification of the ipaccesslistentry supporting the following versions:

- v20250312

At most one versioned spec can be specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.v20250312.groupId) && has(self.connectionSecretRef)) || (!has(self.v20250312.groupId)): spec.connectionSecretRef must be set if spec.v20250312.groupId is set.</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#ipaccesslistentrystatus">status</a></b></td>
        <td>object</td>
        <td>
          Most recently observed read-only status of the ipaccesslistentry for the specified resource version. This data may not be up to date and is populated by the system. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### IPAccessListEntry.spec
<sup><sup>[↩ Parent](#ipaccesslistentry)</sup></sup>



Specification of the ipaccesslistentry supporting the following versions:

- v20250312

At most one versioned spec can be specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#ipaccesslistentryspecconnectionsecretref">connectionSecretRef</a></b></td>
        <td>object</td>
        <td>
          SENSITIVE FIELD

Reference to a secret containing the credentials to setup the connection to Atlas.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#ipaccesslistentryspecv20250312">v20250312</a></b></td>
        <td>object</td>
        <td>
          The spec of the ipaccesslistentry resource for version v20250312.<br/>
          <br/>
            <i>Validations</i>:<li>(has(self.groupId) && !has(self.groupRef)) || (!has(self.groupId) && has(self.groupRef)): groupId and groupRef are mutually exclusive; only one of them can be set</li>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### IPAccessListEntry.spec.connectionSecretRef
<sup><sup>[↩ Parent](#ipaccesslistentryspec)</sup></sup>



SENSITIVE FIELD

Reference to a secret containing the credentials to setup the connection to Atlas.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the secret containing the Atlas credentials.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### IPAccessListEntry.spec.v20250312
<sup><sup>[↩ Parent](#ipaccesslistentryspec)</sup></sup>



The spec of the ipaccesslistentry resource for version v20250312.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#ipaccesslistentryspecv20250312entry">entry</a></b></td>
        <td>object</td>
        <td>
          The entry fields of the ipaccesslistentry resource spec. These fields can be set for creating and updating ipaccesslistentries.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupId</b></td>
        <td>string</td>
        <td>
          Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.

**NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.<br/>
          <br/>
            <i>Validations</i>:<li>self == oldSelf: groupId cannot be modified after creation</li>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#ipaccesslistentryspecv20250312groupref">groupRef</a></b></td>
        <td>object</td>
        <td>
          A reference to a "Group" resource.
The value of "$.status.v20250312.id" will be used to set "groupId".
Mutually exclusive with the "groupId" property.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### IPAccessListEntry.spec.v20250312.entry
<sup><sup>[↩ Parent](#ipaccesslistentryspecv20250312)</sup></sup>



The entry fields of the ipaccesslistentry resource spec. These fields can be set for creating and updating ipaccesslistentries.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>awsSecurityGroup</b></td>
        <td>string</td>
        <td>
          Unique string of the Amazon Web Services (AWS) security group that you want to add to the project's IP access list. Your IP access list entry can be one `awsSecurityGroup`, one `cidrBlock`, or one `ipAddress`. You must configure Virtual Private Connection (VPC) peering for your project before you can add an AWS security group to an IP access list. You cannot set AWS security groups as temporary access list entries. Don't set this parameter if you set `cidrBlock` or `ipAddress`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>cidrBlock</b></td>
        <td>string</td>
        <td>
          Range of IP addresses in Classless Inter-Domain Routing (CIDR) notation that you want to add to the project's IP access list. Your IP access list entry can be one `awsSecurityGroup`, one `cidrBlock`, or one `ipAddress`. Don't set this parameter if you set `awsSecurityGroup` or `ipAddress`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>comment</b></td>
        <td>string</td>
        <td>
          Remark that explains the purpose or scope of this IP access list entry.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>deleteAfterDate</b></td>
        <td>string</td>
        <td>
          Date and time after which MongoDB Cloud deletes the temporary access list entry. This parameter expresses its value in the ISO 8601 timestamp format in UTC and can include the time zone designation. The date must be later than the current date but no later than one week after you submit this request. The resource returns this parameter if you specified an expiration date when creating this IP access list entry.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>ipAddress</b></td>
        <td>string</td>
        <td>
          IP address that you want to add to the project's IP access list. Your IP access list entry can be one `awsSecurityGroup`, one `cidrBlock`, or one `ipAddress`. Don't set this parameter if you set `awsSecurityGroup` or `cidrBlock`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### IPAccessListEntry.spec.v20250312.groupRef
<sup><sup>[↩ Parent](#ipaccesslistentryspecv20250312)</sup></sup>



A reference to a "Group" resource.
The value of "$.status.v20250312.id" will be used to set "groupId".
Mutually exclusive with the "groupId" property.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>name</b></td>
        <td>string</td>
        <td>
          Name of the "Group" resource.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### IPAccessListEntry.status
<sup><sup>[↩ Parent](#ipaccesslistentry)</sup></sup>



Most recently observed read-only status of the ipaccesslistentry for the specified resource version. This data may not be up to date and is populated by the system. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b><a href="#ipaccesslistentrystatusconditionsindex">conditions</a></b></td>
        <td>[]object</td>
        <td>
          Represents the latest available observations of a resource's current state.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b><a href="#ipaccesslistentrystatusv20250312">v20250312</a></b></td>
        <td>object</td>
        <td>
          The last observed Atlas state of the ipaccesslistentry resource for version v20250312.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### IPAccessListEntry.status.conditions[index]
<sup><sup>[↩ Parent](#ipaccesslistentrystatus)</sup></sup>





<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>status</b></td>
        <td>string</td>
        <td>
          Status of the condition, one of True, False, Unknown.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>type</b></td>
        <td>string</td>
        <td>
          Type of condition.<br/>
        </td>
        <td>true</td>
      </tr><tr>
        <td><b>lastTransitionTime</b></td>
        <td>string</td>
        <td>
          Last time the condition transitioned from one status to another.<br/>
          <br/>
            <i>Format</i>: date-time<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>message</b></td>
        <td>string</td>
        <td>
          A human readable message indicating details about the transition.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>observedGeneration</b></td>
        <td>integer</td>
        <td>
          observedGeneration represents the .metadata.generation that the condition was set based upon.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>reason</b></td>
        <td>string</td>
        <td>
          The reason for the condition's last transition.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>


### IPAccessListEntry.status.v20250312
<sup><sup>[↩ Parent](#ipaccesslistentrystatus)</sup></sup>



The last observed Atlas state of the ipaccesslistentry resource for version v20250312.

<table>
    <thead>
        <tr>
            <th>Name</th>
            <th>Type</th>
            <th>Description</th>
            <th>Required</th>
        </tr>
    </thead>
    <tbody><tr>
        <td><b>awsSecurityGroup</b></td>
        <td>string</td>
        <td>
          Unique string of the Amazon Web Services (AWS) security group that you want to add to the project's IP access list. Your IP access list entry can be one `awsSecurityGroup`, one `cidrBlock`, or one `ipAddress`. You must configure Virtual Private Connection (VPC) peering for your project before you can add an AWS security group to an IP access list. You cannot set AWS security groups as temporary access list entries. Don't set this parameter if you set `cidrBlock` or `ipAddress`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>cidrBlock</b></td>
        <td>string</td>
        <td>
          Range of IP addresses in Classless Inter-Domain Routing (CIDR) notation that you want to add to the project's IP access list. Your IP access list entry can be one `awsSecurityGroup`, one `cidrBlock`, or one `ipAddress`. Don't set this parameter if you set `awsSecurityGroup` or `ipAddress`.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>comment</b></td>
        <td>string</td>
        <td>
          Remark that explains the purpose or scope of this IP access list entry.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>deleteAfterDate</b></td>
        <td>string</td>
        <td>
          Date and time after which MongoDB Cloud deletes the temporary access list entry. This parameter expresses its value in the ISO 8601 timestamp format in UTC and can include the time zone designation. The date must be later than the current date but no later than one week after you submit this request. The resource returns this parameter if you specified an expiration date when creating this IP access list entry.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>groupId</b></td>
        <td>string</td>
        <td>
          Unique 24-hexadecimal digit string that identifies the project that contains the IP access list to which you want to add one or more entries.<br/>
        </td>
        <td>false</td>
      </tr><tr>
        <td><b>ipAddress</b></td>
        <td>string</td>
        <td>
          IP address that you want to add to the project's IP access list. Your IP access list entry can be one `awsSecurityGroup`, one `cidrBlock`, or one `ipAddress`. Don't set this parameter if you set `awsSecurityGroup` or `cidrBlock`.<br/>
        </td>
        <td>false</td>
      </tr></tbody>
</table>

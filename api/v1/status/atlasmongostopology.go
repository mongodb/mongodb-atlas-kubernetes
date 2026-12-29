// Copyright 2025 MongoDB Inc
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package status

import "github.com/mongodb/mongodb-atlas-kubernetes/v2/api"

// AtlasMongosTopologyStatus is the most recent observed status of the AtlasMongosTopology. Read-only.
type AtlasMongosTopologyStatus struct {
	api.Common `json:",inline"`

	// ProjectID is the Atlas project bound to this resource after it is first managed.
	ProjectID string `json:"projectId,omitempty"`

	// Status is the lifecycle status of the topology in Atlas.
	// Possible values are PENDING_CLUSTER_CREATION, CREATING, UPDATING, and ACTIVE.
	Status string `json:"status,omitempty"`

	// EffectiveInstanceSize is the instance size the dedicated mongos hosts are running at.
	// It can differ from spec.instanceSize when autoscaling is enabled.
	EffectiveInstanceSize string `json:"effectiveInstanceSize,omitempty"`

	// EffectiveRegionPlacements is the per-region placement of the dedicated mongos hosts in effect.
	EffectiveRegionPlacements []MongosEffectiveRegionPlacement `json:"effectiveRegionPlacements,omitempty"`
}

// MongosEffectiveRegionPlacement is the placement of dedicated mongos hosts in effect in one region.
type MongosEffectiveRegionPlacement struct {
	// ProviderName is the cloud provider on which the dedicated mongos run.
	ProviderName string `json:"providerName,omitempty"`
	// RegionName is the Atlas region in which the dedicated mongos run.
	RegionName string `json:"regionName,omitempty"`
	// NodeCount is the number of dedicated mongos running in this region.
	NodeCount int `json:"nodeCount,omitempty"`
}

// +kubebuilder:object:generate=false

type AtlasMongosTopologyStatusOption func(s *AtlasMongosTopologyStatus)

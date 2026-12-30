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

package mongostopology

import (
	"github.com/mongodb/atlas-sdk-go/admin"

	akov2 "github.com/mongodb/mongodb-atlas-kubernetes/v2/api/v1"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/api/v1/status"
)

// StatusActive is the only Atlas lifecycle status that counts as reconciled.
const StatusActive = "ACTIVE"

// MongosTopology is the operator's view of a dedicated mongos topology.
// The Effective* fields and Status are only set on topologies read from Atlas.
type MongosTopology struct {
	ClusterName      string
	InstanceSize     string
	RegionPlacements []akov2.MongosRegionPlacement

	Status                    string
	EffectiveInstanceSize     string
	EffectiveRegionPlacements []akov2.MongosRegionPlacement
}

// NewMongosTopology returns the desired topology for the spec.
func NewMongosTopology(spec *akov2.AtlasMongosTopologySpec) *MongosTopology {
	return &MongosTopology{
		ClusterName:      spec.ClusterName,
		InstanceSize:     spec.InstanceSize,
		RegionPlacements: spec.RegionPlacements,
	}
}

// EqualSpec reports whether the user-configurable fields of both topologies match.
// Omitted regional autoscaling bounds leave Atlas defaults alone.
func (t *MongosTopology) EqualSpec(atlasTopology *MongosTopology) bool {
	if t.InstanceSize != atlasTopology.InstanceSize {
		return false
	}
	if len(t.RegionPlacements) != len(atlasTopology.RegionPlacements) {
		return false
	}
	actualPlacements := make(map[string]akov2.MongosRegionPlacement, len(atlasTopology.RegionPlacements))
	for _, placement := range atlasTopology.RegionPlacements {
		actualPlacements[placement.RegionName] = placement
	}
	for _, desired := range t.RegionPlacements {
		actual, found := actualPlacements[desired.RegionName]
		if !found || desired.ProviderName != actual.ProviderName || desired.NodeCount != actual.NodeCount {
			return false
		}
		if desired.AutoScaling != nil && (actual.AutoScaling == nil ||
			!matchesOptional(desired.AutoScaling.MinNodeCount, actual.AutoScaling.MinNodeCount) ||
			!matchesOptional(desired.AutoScaling.MaxNodeCount, actual.AutoScaling.MaxNodeCount)) {
			return false
		}
	}
	return true
}

func matchesOptional[T comparable](desired, actual *T) bool {
	return desired == nil || (actual != nil && *desired == *actual)
}

// ApplyStatus copies the observed Atlas state into the custom resource status.
func ApplyStatus(topologyStatus *status.AtlasMongosTopologyStatus, topology *MongosTopology) {
	topologyStatus.Status = topology.Status
	topologyStatus.EffectiveInstanceSize = topology.EffectiveInstanceSize
	topologyStatus.EffectiveRegionPlacements = nil
	for _, placement := range topology.EffectiveRegionPlacements {
		topologyStatus.EffectiveRegionPlacements = append(topologyStatus.EffectiveRegionPlacements, status.MongosEffectiveRegionPlacement{
			ProviderName: placement.ProviderName,
			RegionName:   placement.RegionName,
			NodeCount:    placement.NodeCount,
		})
	}
}

func toAtlasCreate(topology *MongosTopology) *admin.MongosTopologyCreateRequest {
	return &admin.MongosTopologyCreateRequest{
		ClusterName:      new(topology.ClusterName),
		InstanceSize:     new(topology.InstanceSize),
		RegionPlacements: regionPlacementsToAtlas(topology.RegionPlacements),
	}
}

func toAtlasUpdate(topology *MongosTopology) *admin.MongosTopologyUpdateRequest {
	return &admin.MongosTopologyUpdateRequest{
		InstanceSize:     new(topology.InstanceSize),
		RegionPlacements: regionPlacementsToAtlas(topology.RegionPlacements),
	}
}

func regionPlacementsToAtlas(placements []akov2.MongosRegionPlacement) *[]admin.MongosRegionPlacement {
	result := make([]admin.MongosRegionPlacement, 0, len(placements))
	for _, placement := range placements {
		atlasPlacement := admin.MongosRegionPlacement{
			ProviderName: new(placement.ProviderName),
			RegionName:   new(placement.RegionName),
			NodeCount:    new(placement.NodeCount),
		}
		if placement.AutoScaling != nil {
			atlasPlacement.AutoScaling = &admin.MongosRegionAutoScaling{
				MinNodeCount: placement.AutoScaling.MinNodeCount,
				MaxNodeCount: placement.AutoScaling.MaxNodeCount,
			}
		}
		result = append(result, atlasPlacement)
	}
	return &result
}

func fromAtlas(response *admin.MongosTopologyResponse) *MongosTopology {
	return &MongosTopology{
		ClusterName:               response.GetClusterName(),
		InstanceSize:              response.GetInstanceSize(),
		RegionPlacements:          regionPlacementsFromAtlas(response.GetRegionPlacements()),
		Status:                    response.GetStatus(),
		EffectiveInstanceSize:     response.GetEffectiveInstanceSize(),
		EffectiveRegionPlacements: regionPlacementsFromAtlas(response.GetEffectiveRegionPlacements()),
	}
}

func regionPlacementsFromAtlas(placements []admin.MongosRegionPlacement) []akov2.MongosRegionPlacement {
	if len(placements) == 0 {
		return nil
	}
	result := make([]akov2.MongosRegionPlacement, 0, len(placements))
	for _, placement := range placements {
		k8sPlacement := akov2.MongosRegionPlacement{
			ProviderName: placement.GetProviderName(),
			RegionName:   placement.GetRegionName(),
			NodeCount:    placement.GetNodeCount(),
		}
		if placement.AutoScaling != nil {
			k8sPlacement.AutoScaling = &akov2.MongosRegionAutoScaling{
				MinNodeCount: placement.AutoScaling.MinNodeCount,
				MaxNodeCount: placement.AutoScaling.MaxNodeCount,
			}
		}
		result = append(result, k8sPlacement)
	}
	return result
}

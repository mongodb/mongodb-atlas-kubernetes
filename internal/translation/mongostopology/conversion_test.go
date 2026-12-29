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
	"testing"

	"github.com/mongodb/atlas-sdk-go/admin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	akov2 "github.com/mongodb/mongodb-atlas-kubernetes/v2/api/v1"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/api/v1/status"
)

func testSpec() *akov2.AtlasMongosTopologySpec {
	return &akov2.AtlasMongosTopologySpec{
		ClusterName:  "cluster0",
		InstanceSize: "M30",
		RegionPlacements: []akov2.MongosRegionPlacement{
			{
				ProviderName: "AWS",
				RegionName:   "US_EAST_1",
				NodeCount:    2,
				AutoScaling: &akov2.MongosRegionAutoScaling{
					MinNodeCount: new(2),
					MaxNodeCount: new(10),
				},
			},
		},
	}
}

func TestToAtlasCreateRoundTrip(t *testing.T) {
	desired := NewMongosTopology(testSpec())

	request := toAtlasCreate(desired)
	assert.Equal(t, "cluster0", request.GetClusterName())
	assert.Nil(t, request.AutoScaling)
	placements := request.GetRegionPlacements()
	require.Len(t, placements, 1)
	require.NotNil(t, placements[0].AutoScaling)
	assert.Equal(t, new(2), placements[0].AutoScaling.MinNodeCount)
	assert.Equal(t, new(10), placements[0].AutoScaling.MaxNodeCount)

	response := &admin.MongosTopologyResponse{
		ClusterName:      request.ClusterName,
		InstanceSize:     request.InstanceSize,
		AutoScaling:      &admin.MongosAutoScaling{Enabled: new(true), MaxInstanceSize: new("M80")},
		RegionPlacements: request.RegionPlacements,
		Status:           new(StatusActive),
	}
	assert.True(t, desired.EqualSpec(fromAtlas(response)))
}

func TestToAtlasUpdateOmitsClusterName(t *testing.T) {
	request := toAtlasUpdate(NewMongosTopology(testSpec()))
	assert.Nil(t, request.ClusterName)
	assert.Nil(t, request.AutoScaling)
	assert.Equal(t, "M30", request.GetInstanceSize())
	assert.Len(t, request.GetRegionPlacements(), 1)
}

func TestEqualSpec(t *testing.T) {
	atlasTopology := NewMongosTopology(testSpec())

	for _, tc := range []struct {
		title  string
		modify func(*akov2.AtlasMongosTopologySpec)
		want   bool
	}{
		{title: "same spec", modify: func(*akov2.AtlasMongosTopologySpec) {}, want: true},
		{title: "instance size changed", modify: func(s *akov2.AtlasMongosTopologySpec) { s.InstanceSize = "M40" }, want: false},
		{title: "node count changed", modify: func(s *akov2.AtlasMongosTopologySpec) { s.RegionPlacements[0].NodeCount = 3 }, want: false},
		{title: "regional autoscaling changed", modify: func(s *akov2.AtlasMongosTopologySpec) { s.RegionPlacements[0].AutoScaling.MaxNodeCount = new(5) }, want: false},
		{title: "omitted regional autoscaling keeps Atlas defaults", modify: func(s *akov2.AtlasMongosTopologySpec) { s.RegionPlacements[0].AutoScaling = nil }, want: true},
	} {
		t.Run(tc.title, func(t *testing.T) {
			spec := testSpec()
			tc.modify(spec)
			assert.Equal(t, tc.want, NewMongosTopology(spec).EqualSpec(atlasTopology))
		})
	}
}

func TestApplyStatus(t *testing.T) {
	topologyStatus := &status.AtlasMongosTopologyStatus{
		EffectiveRegionPlacements: []status.MongosEffectiveRegionPlacement{{RegionName: "STALE"}},
	}
	ApplyStatus(topologyStatus, &MongosTopology{
		Status:                StatusActive,
		EffectiveInstanceSize: "M40",
		EffectiveRegionPlacements: []akov2.MongosRegionPlacement{
			{ProviderName: "AWS", RegionName: "US_EAST_1", NodeCount: 4},
		},
	})

	assert.Equal(t, &status.AtlasMongosTopologyStatus{
		Status:                StatusActive,
		EffectiveInstanceSize: "M40",
		EffectiveRegionPlacements: []status.MongosEffectiveRegionPlacement{
			{ProviderName: "AWS", RegionName: "US_EAST_1", NodeCount: 4},
		},
	}, topologyStatus)
}

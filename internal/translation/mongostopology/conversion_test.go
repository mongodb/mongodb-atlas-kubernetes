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
		AutoScaling: &akov2.MongosAutoScaling{
			Enabled:           new(true),
			MaxInstanceSize:   "M80",
			ScaleOutThreshold: "0.75",
		},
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

	request, err := toAtlasCreate(desired)
	require.NoError(t, err)
	assert.Equal(t, "cluster0", request.GetClusterName())
	assert.Equal(t, 0.75, request.AutoScaling.GetScaleOutThreshold())
	assert.Nil(t, request.AutoScaling.MinInstanceSize, "empty instance sizes must not be sent")
	assert.Nil(t, request.AutoScaling.ScaleInThreshold, "empty thresholds must not be sent")

	response := &admin.MongosTopologyResponse{
		ClusterName:      request.ClusterName,
		InstanceSize:     request.InstanceSize,
		AutoScaling:      request.AutoScaling,
		RegionPlacements: request.RegionPlacements,
		Status:           new(StatusActive),
	}
	assert.True(t, desired.EqualSpec(fromAtlas(response)))
}

func TestToAtlasUpdateOmitsClusterName(t *testing.T) {
	request, err := toAtlasUpdate(NewMongosTopology(testSpec()))
	require.NoError(t, err)
	assert.Nil(t, request.ClusterName)
	assert.Equal(t, "M30", request.GetInstanceSize())
	assert.Len(t, request.GetRegionPlacements(), 1)
}

func TestInvalidThreshold(t *testing.T) {
	spec := testSpec()
	spec.AutoScaling.ScaleInThreshold = "low"

	_, err := toAtlasCreate(NewMongosTopology(spec))
	assert.ErrorContains(t, err, `invalid scaleInThreshold "low"`)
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
		{title: "autoscaling changed", modify: func(s *akov2.AtlasMongosTopologySpec) { s.AutoScaling.MaxInstanceSize = "M60" }, want: false},
		{title: "autoscaling unset keeps Atlas defaults", modify: func(s *akov2.AtlasMongosTopologySpec) { s.AutoScaling = nil }, want: true},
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

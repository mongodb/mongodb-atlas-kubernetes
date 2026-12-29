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

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/mongodb/mongodb-atlas-kubernetes/v2/api"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/api/v1/status"
)

func init() {
	SchemeBuilder.Register(&AtlasMongosTopology{}, &AtlasMongosTopologyList{})
}

// AtlasMongosTopology is the Schema for the atlasmongostopologies API.
// It manages the dedicated mongos tier of an Atlas sharded cluster through the preview
// mongosTopologies Atlas API, which requires the project to have dedicated mongos access.
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +groupName:=atlas.mongodb.com
// +kubebuilder:resource:categories=atlas,shortName=amt
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Cluster",type=string,JSONPath=`.spec.clusterName`
// +kubebuilder:printcolumn:name="Atlas Status",type=string,JSONPath=`.status.status`
type AtlasMongosTopology struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   AtlasMongosTopologySpec          `json:"spec,omitempty"`
	Status status.AtlasMongosTopologyStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// AtlasMongosTopologyList contains a list of AtlasMongosTopology.
type AtlasMongosTopologyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AtlasMongosTopology `json:"items"`
}

// +kubebuilder:validation:XValidation:rule="(has(self.externalProjectRef) && !has(self.projectRef)) || (!has(self.externalProjectRef) && has(self.projectRef))",message="must define only one project reference through externalProjectRef or projectRef"
// +kubebuilder:validation:XValidation:rule="(has(self.externalProjectRef) && has(self.connectionSecret)) || !has(self.externalProjectRef)",message="must define a local connection secret when referencing an external project"

// AtlasMongosTopologySpec defines the target state of the dedicated mongos tier of a sharded cluster.
type AtlasMongosTopologySpec struct {
	ProjectDualReference `json:",inline"`

	// ClusterName is the name of the Atlas sharded cluster that runs the dedicated mongos tier.
	// The cluster may not exist yet: Atlas stages the topology until a sharded cluster with this name is created.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="clusterName cannot be modified after creation"
	ClusterName string `json:"clusterName"`

	// InstanceSize is the instance size of the dedicated mongos hosts, for example M30.
	// +kubebuilder:validation:Required
	InstanceSize string `json:"instanceSize"`

	// AutoScaling configures autoscaling of the dedicated mongos instance size.
	// Requires the project to have dedicated mongos autoscaling access.
	// +optional
	AutoScaling *MongosAutoScaling `json:"autoScaling,omitempty"`

	// RegionPlacements is the per-region placement of the dedicated mongos hosts.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	RegionPlacements []MongosRegionPlacement `json:"regionPlacements"`
}

// MongosAutoScaling configures autoscaling of the dedicated mongos instance size.
type MongosAutoScaling struct {
	// Enabled is the flag that indicates whether autoscaling is enabled for the tier.
	// +optional
	Enabled *bool `json:"enabled,omitempty"`

	// MinInstanceSize is the minimum instance size the tier may scale down to, for example M30.
	// +optional
	MinInstanceSize string `json:"minInstanceSize,omitempty"`

	// MaxInstanceSize is the maximum instance size the tier may scale up to, for example M80.
	// +optional
	MaxInstanceSize string `json:"maxInstanceSize,omitempty"`

	// ScaleInThreshold is the utilization, from 0 to 1, of CPU and connections below which the tier scales in.
	// +kubebuilder:validation:Pattern=`^(0(\.[0-9]+)?|1(\.0+)?)$`
	// +optional
	ScaleInThreshold string `json:"scaleInThreshold,omitempty"`

	// ScaleOutThreshold is the utilization, from 0 to 1, of CPU or connections above which the tier scales out.
	// +kubebuilder:validation:Pattern=`^(0(\.[0-9]+)?|1(\.0+)?)$`
	// +optional
	ScaleOutThreshold string `json:"scaleOutThreshold,omitempty"`
}

// MongosRegionPlacement is the placement of dedicated mongos hosts in one region.
type MongosRegionPlacement struct {
	// ProviderName is the cloud provider on which the dedicated mongos run.
	// +kubebuilder:validation:Enum=AWS
	// +kubebuilder:validation:Required
	ProviderName string `json:"providerName"`

	// RegionName is the Atlas region in which the dedicated mongos run, for example US_EAST_1.
	// +kubebuilder:validation:Required
	RegionName string `json:"regionName"`

	// NodeCount is the number of dedicated mongos to run in this region.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Required
	NodeCount int `json:"nodeCount"`

	// AutoScaling sets the node-count bounds for dedicated mongos autoscaling in this region.
	// +optional
	AutoScaling *MongosRegionAutoScaling `json:"autoScaling,omitempty"`
}

// MongosRegionAutoScaling sets the node-count bounds for dedicated mongos autoscaling in one region.
type MongosRegionAutoScaling struct {
	// MinNodeCount is the minimum number of dedicated mongos the tier may scale in to in this region.
	// +kubebuilder:validation:Minimum=1
	// +optional
	MinNodeCount *int `json:"minNodeCount,omitempty"`

	// MaxNodeCount is the maximum number of dedicated mongos the tier may scale out to in this region.
	// +kubebuilder:validation:Minimum=1
	// +optional
	MaxNodeCount *int `json:"maxNodeCount,omitempty"`
}

func (mt *AtlasMongosTopology) GetStatus() api.Status {
	return mt.Status
}

func (mt *AtlasMongosTopology) Credentials() *api.LocalObjectReference {
	return mt.Spec.ConnectionSecret
}

func (mt *AtlasMongosTopology) ProjectDualRef() *ProjectDualReference {
	return &mt.Spec.ProjectDualReference
}

func (mt *AtlasMongosTopology) UpdateStatus(conditions []api.Condition, options ...api.Option) {
	mt.Status.Conditions = conditions
	mt.Status.ObservedGeneration = mt.ObjectMeta.Generation

	for _, o := range options {
		v := o.(status.AtlasMongosTopologyStatusOption)
		v(&mt.Status)
	}
}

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
	"context"
	"errors"
	"fmt"

	"github.com/mongodb/atlas-sdk-go/admin"

	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/atlas"
)

var (
	// ErrNotFound means the cluster has no dedicated mongos topology in Atlas.
	ErrNotFound = errors.New("mongos topology not found")

	// ErrTransitionInProgress means Atlas is still applying a previous topology change.
	ErrTransitionInProgress = errors.New("mongos topology transition in progress")
)

type MongosTopologyService interface {
	Get(ctx context.Context, projectID, clusterName string) (*MongosTopology, error)
	Create(ctx context.Context, projectID string, topology *MongosTopology) (*MongosTopology, error)
	Update(ctx context.Context, projectID string, topology *MongosTopology) (*MongosTopology, error)
	Delete(ctx context.Context, projectID, clusterName string) error
}

type mongosTopologyService struct {
	clustersAPI admin.ClustersAPI
}

func NewMongosTopologyServiceFromClientSet(clientSet *atlas.ClientSet) MongosTopologyService {
	return NewMongosTopologyService(clientSet.SdkClientPreview.ClustersAPI)
}

func NewMongosTopologyService(clustersAPI admin.ClustersAPI) MongosTopologyService {
	return &mongosTopologyService{clustersAPI: clustersAPI}
}

func (s *mongosTopologyService) Get(ctx context.Context, projectID, clusterName string) (*MongosTopology, error) {
	response, _, err := s.clustersAPI.GetGroupMongosTopology(ctx, projectID, clusterName).Execute()
	if err != nil {
		if isNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get mongos topology for cluster %s: %w", clusterName, err)
	}
	return fromAtlas(response), nil
}

func (s *mongosTopologyService) Create(ctx context.Context, projectID string, topology *MongosTopology) (*MongosTopology, error) {
	request, err := toAtlasCreate(topology)
	if err != nil {
		return nil, err
	}
	response, _, err := s.clustersAPI.CreateGroupMongosTopology(ctx, projectID, request).Execute()
	if err != nil {
		if admin.IsErrorCode(err, "MONGOS_TOPOLOGY_TRANSITION_IN_PROGRESS") {
			return nil, ErrTransitionInProgress
		}
		return nil, fmt.Errorf("failed to create mongos topology for cluster %s: %w", topology.ClusterName, err)
	}
	return fromAtlas(response), nil
}

func (s *mongosTopologyService) Update(ctx context.Context, projectID string, topology *MongosTopology) (*MongosTopology, error) {
	request, err := toAtlasUpdate(topology)
	if err != nil {
		return nil, err
	}
	response, _, err := s.clustersAPI.UpdateGroupMongosTopology(ctx, projectID, topology.ClusterName, request).Execute()
	if err != nil {
		if admin.IsErrorCode(err, "MONGOS_TOPOLOGY_TRANSITION_IN_PROGRESS") {
			return nil, ErrTransitionInProgress
		}
		return nil, fmt.Errorf("failed to update mongos topology for cluster %s: %w", topology.ClusterName, err)
	}
	return fromAtlas(response), nil
}

func (s *mongosTopologyService) Delete(ctx context.Context, projectID, clusterName string) error {
	_, err := s.clustersAPI.DeleteGroupMongosTopology(ctx, projectID, clusterName).Execute()
	switch {
	case err == nil, isNotFound(err):
		return nil
	case admin.IsErrorCode(err, "MONGOS_TOPOLOGY_TRANSITION_IN_PROGRESS"):
		return ErrTransitionInProgress
	default:
		return fmt.Errorf("failed to delete mongos topology for cluster %s: %w", clusterName, err)
	}
}

// isNotFound reports whether Atlas has no topology for the cluster. Atlas returns
// MONGOS_TOPOLOGY_NOT_DEDICATED when the cluster runs colocated mongos, and
// CLUSTER_NOT_FOUND when neither the cluster nor a staged topology exists.
func isNotFound(err error) bool {
	return admin.IsErrorCode(err, "RESOURCE_NOT_FOUND") ||
		admin.IsErrorCode(err, "MONGOS_TOPOLOGY_NOT_DEDICATED") ||
		admin.IsErrorCode(err, "CLUSTER_NOT_FOUND")
}

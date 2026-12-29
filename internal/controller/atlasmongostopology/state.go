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

package atlasmongostopology

import (
	"context"
	"errors"
	"fmt"

	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/mongodb/mongodb-atlas-kubernetes/v2/api"
	akov2 "github.com/mongodb/mongodb-atlas-kubernetes/v2/api/v1"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/api/v1/status"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/customresource"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/statushandler"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/workflow"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/translation/mongostopology"
)

const (
	typeName = "AtlasMongosTopology"
)

type reconcileRequest struct {
	projectID      string
	mongosTopology *akov2.AtlasMongosTopology
	service        mongostopology.MongosTopologyService
}

func (r *AtlasMongosTopologyReconciler) handleCustomResource(ctx context.Context, mongosTopology *akov2.AtlasMongosTopology) (ctrl.Result, error) {
	if customresource.ReconciliationShouldBeSkipped(mongosTopology) {
		return r.Skip(ctx, typeName, mongosTopology, mongosTopology.Spec)
	}

	conditions := api.InitCondition(mongosTopology, api.FalseCondition(api.ReadyType))
	workflowCtx := workflow.NewContext(r.Log, conditions, ctx, mongosTopology)
	defer statushandler.Update(workflowCtx, r.Client, r.EventRecorder, mongosTopology)
	if r.shouldRelease(mongosTopology) {
		return r.unmanage(workflowCtx, mongosTopology)
	}

	isValid := customresource.ValidateResourceVersion(workflowCtx, mongosTopology, r.Log)
	if !isValid.IsOk() {
		return r.Invalidate(typeName, isValid)
	}

	if !r.AtlasProvider.IsResourceSupported(mongosTopology) {
		return r.Unsupport(workflowCtx, typeName)
	}

	connectionConfig, err := r.ResolveConnectionConfig(ctx, mongosTopology)
	if err != nil {
		return r.release(workflowCtx, mongosTopology, err)
	}
	sdkClientSet, err := r.AtlasProvider.SdkClientSet(ctx, connectionConfig.Credentials, r.Log)
	if err != nil {
		return r.terminate(workflowCtx, mongosTopology, workflow.MongosTopologyNotConfigured, err)
	}
	project, err := r.ResolveProject(ctx, sdkClientSet.SdkClient20250312, mongosTopology)
	if err != nil {
		return r.release(workflowCtx, mongosTopology, err)
	}
	return r.handle(workflowCtx, &reconcileRequest{
		projectID:      project.ID,
		mongosTopology: mongosTopology,
		service:        mongostopology.NewMongosTopologyServiceFromClientSet(sdkClientSet),
	})
}

func (r *AtlasMongosTopologyReconciler) handle(workflowCtx *workflow.Context, req *reconcileRequest) (ctrl.Result, error) {
	topology := req.mongosTopology
	if topology.Status.ProjectID != "" && topology.Status.ProjectID != req.projectID {
		return r.terminate(workflowCtx, topology, workflow.MongosTopologyNotConfigured,
			fmt.Errorf("project reference resolves to %s, expected %s", req.projectID, topology.Status.ProjectID))
	}
	if r.shouldRelease(topology) {
		return r.unmanage(workflowCtx, topology)
	}

	atlasTopology, err := req.service.Get(workflowCtx.Context, req.projectID, req.mongosTopology.Spec.ClusterName)
	if err != nil && !errors.Is(err, mongostopology.ErrNotFound) {
		wrappedErr := fmt.Errorf("failed to get mongos topology: %w", err)
		return r.terminate(workflowCtx, req.mongosTopology, workflow.MongosTopologyNotConfigured, wrappedErr)
	}
	inAtlas := atlasTopology != nil
	deleted := req.mongosTopology.DeletionTimestamp != nil
	switch {
	case !deleted && !inAtlas:
		return r.create(workflowCtx, req)
	case !deleted && inAtlas:
		if topology.Status.ProjectID == "" && topology.Annotations["mongodb.com/external-name"] != topology.Spec.ClusterName {
			return r.terminate(workflowCtx, topology, workflow.MongosTopologyNotConfigured,
				fmt.Errorf("topology already exists for cluster %s; set mongodb.com/external-name to the cluster name to adopt it", topology.Spec.ClusterName))
		}
		workflowCtx.EnsureStatusOption(status.AtlasMongosTopologyStatusOption(func(s *status.AtlasMongosTopologyStatus) {
			s.ProjectID = req.projectID
		}))
		return r.sync(workflowCtx, req, atlasTopology)
	case deleted && inAtlas:
		return r.delete(workflowCtx, req)
	default: // deleted && !inAtlas:
		return r.unmanage(workflowCtx, req.mongosTopology)
	}
}

func (r *AtlasMongosTopologyReconciler) shouldRelease(topology *akov2.AtlasMongosTopology) bool {
	return !topology.DeletionTimestamp.IsZero() &&
		(topology.Status.ProjectID == "" || customresource.IsResourcePolicyKeepOrDefault(topology, r.ObjectDeletionProtection))
}

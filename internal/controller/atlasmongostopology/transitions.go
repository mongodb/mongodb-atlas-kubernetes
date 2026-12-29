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
	"errors"
	"fmt"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/mongodb/mongodb-atlas-kubernetes/v2/api"
	akov2 "github.com/mongodb/mongodb-atlas-kubernetes/v2/api/v1"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/api/v1/status"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/customresource"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/reconciler"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/workflow"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/translation/mongostopology"
)

const (
	statusPendingClusterCreation = "PENDING_CLUSTER_CREATION"
)

func (r *AtlasMongosTopologyReconciler) create(workflowCtx *workflow.Context, req *reconcileRequest) (ctrl.Result, error) {
	topology := req.mongosTopology
	if err := customresource.ManageFinalizer(workflowCtx.Context, r.Client, topology, customresource.SetFinalizer); err != nil {
		return r.terminate(workflowCtx, topology, workflow.AtlasFinalizerNotSet, err)
	}
	if !topology.DeletionTimestamp.IsZero() {
		return workflow.Requeue(workflow.DefaultRetry).ReconcileResult()
	}

	desired := mongostopology.NewMongosTopology(&topology.Spec)
	created, err := req.service.Create(workflowCtx.Context, req.projectID, desired)
	if errors.Is(err, mongostopology.ErrTransitionInProgress) {
		return r.inProgress(workflowCtx, req.mongosTopology, nil, "Waiting for the previous mongos topology transition to finish")
	}
	if err != nil {
		wrappedErr := fmt.Errorf("failed to create mongos topology: %w", err)
		return r.terminate(workflowCtx, req.mongosTopology, workflow.MongosTopologyNotConfigured, wrappedErr)
	}
	pending := workflow.InProgress(workflow.MongosTopologyPending, "Atlas is creating the mongos topology")
	workflowCtx.SetConditionFalse(api.ReadyType).
		SetConditionFromResult(api.MongosTopologyReady, pending)
	// Persist ownership explicitly. The deferred condition update only logs patch failures.
	updated := topology.DeepCopy()
	updated.UpdateStatus(workflowCtx.Conditions(), status.AtlasMongosTopologyStatusOption(func(s *status.AtlasMongosTopologyStatus) {
		s.ProjectID = req.projectID
		mongostopology.ApplyStatus(s, created)
	}))
	if err := r.Client.Status().Patch(workflowCtx.Context, updated, client.MergeFrom(topology)); err != nil {
		return r.terminate(workflowCtx, topology, workflow.MongosTopologyNotConfigured,
			fmt.Errorf("failed to save created mongos topology status: %w", err))
	}
	topology.Status = updated.Status
	return pending.ReconcileResult()
}

func (r *AtlasMongosTopologyReconciler) sync(workflowCtx *workflow.Context, req *reconcileRequest, atlasTopology *mongostopology.MongosTopology) (ctrl.Result, error) {
	// Atlas rejects changes while a transition runs, so wait for it to settle first.
	if atlasTopology.Status != statusPendingClusterCreation && atlasTopology.Status != mongostopology.StatusActive {
		return r.inProgress(workflowCtx, req.mongosTopology, atlasTopology, fmt.Sprintf("Mongos topology is %s", atlasTopology.Status))
	}

	desired := mongostopology.NewMongosTopology(&req.mongosTopology.Spec)
	if !desired.EqualSpec(atlasTopology) {
		return r.update(workflowCtx, req, desired)
	}

	if atlasTopology.Status == statusPendingClusterCreation {
		return r.inProgress(workflowCtx, req.mongosTopology, atlasTopology,
			fmt.Sprintf("Mongos topology is staged until cluster %s is created", desired.ClusterName))
	}
	return r.ready(workflowCtx, req.mongosTopology, atlasTopology)
}

func (r *AtlasMongosTopologyReconciler) update(workflowCtx *workflow.Context, req *reconcileRequest, desired *mongostopology.MongosTopology) (ctrl.Result, error) {
	updated, err := req.service.Update(workflowCtx.Context, req.projectID, desired)
	if errors.Is(err, mongostopology.ErrTransitionInProgress) {
		return r.inProgress(workflowCtx, req.mongosTopology, nil, "Waiting for the previous mongos topology transition to finish")
	}
	if err != nil {
		wrappedErr := fmt.Errorf("failed to update mongos topology: %w", err)
		return r.terminate(workflowCtx, req.mongosTopology, workflow.MongosTopologyNotConfigured, wrappedErr)
	}
	return r.inProgress(workflowCtx, req.mongosTopology, updated, "Atlas is updating the mongos topology")
}

func (r *AtlasMongosTopologyReconciler) delete(workflowCtx *workflow.Context, req *reconcileRequest) (ctrl.Result, error) {
	err := req.service.Delete(workflowCtx.Context, req.projectID, req.mongosTopology.Spec.ClusterName)
	if errors.Is(err, mongostopology.ErrTransitionInProgress) {
		return r.inProgress(workflowCtx, req.mongosTopology, nil, "Waiting for the mongos topology transition to finish before deleting")
	}
	if err != nil {
		wrappedErr := fmt.Errorf("failed to delete mongos topology: %w", err)
		return r.terminate(workflowCtx, req.mongosTopology, workflow.MongosTopologyNotDeleted, wrappedErr)
	}
	return r.unmanage(workflowCtx, req.mongosTopology)
}

func (r *AtlasMongosTopologyReconciler) inProgress(workflowCtx *workflow.Context, mongosTopology *akov2.AtlasMongosTopology, atlasTopology *mongostopology.MongosTopology, msg string) (ctrl.Result, error) {
	if err := customresource.ManageFinalizer(workflowCtx.Context, r.Client, mongosTopology, customresource.SetFinalizer); err != nil {
		return r.terminate(workflowCtx, mongosTopology, workflow.AtlasFinalizerNotSet, err)
	}

	result := workflow.InProgress(workflow.MongosTopologyPending, msg)
	workflowCtx.SetConditionFalse(api.ReadyType).
		SetConditionFromResult(api.MongosTopologyReady, result)
	if atlasTopology != nil {
		workflowCtx.EnsureStatusOption(updateMongosTopologyStatusOption(atlasTopology))
	}
	return result.ReconcileResult()
}

func (r *AtlasMongosTopologyReconciler) ready(workflowCtx *workflow.Context, mongosTopology *akov2.AtlasMongosTopology, atlasTopology *mongostopology.MongosTopology) (ctrl.Result, error) {
	if err := customresource.ManageFinalizer(workflowCtx.Context, r.Client, mongosTopology, customresource.SetFinalizer); err != nil {
		return r.terminate(workflowCtx, mongosTopology, workflow.AtlasFinalizerNotSet, err)
	}

	workflowCtx.SetConditionTrueMsg(api.MongosTopologyReady, fmt.Sprintf("Mongos topology for cluster %s is ready", mongosTopology.Spec.ClusterName)).
		SetConditionTrue(api.ReadyType).
		EnsureStatusOption(updateMongosTopologyStatusOption(atlasTopology))

	if mongosTopology.Spec.ExternalProjectRef != nil {
		return workflow.Requeue(r.independentSyncPeriod).ReconcileResult()
	}
	return workflow.OK().ReconcileResult()
}

func (r *AtlasMongosTopologyReconciler) unmanage(workflowCtx *workflow.Context, mongosTopology *akov2.AtlasMongosTopology) (ctrl.Result, error) {
	if err := customresource.ManageFinalizer(workflowCtx.Context, r.Client, mongosTopology, customresource.UnsetFinalizer); err != nil {
		return r.terminate(workflowCtx, mongosTopology, workflow.AtlasFinalizerNotRemoved, err)
	}
	return workflow.Deleted().ReconcileResult()
}

func (r *AtlasMongosTopologyReconciler) release(workflowCtx *workflow.Context, mongosTopology *akov2.AtlasMongosTopology, err error) (ctrl.Result, error) {
	if errors.Is(err, reconciler.ErrMissingKubeProject) {
		if finalizerErr := customresource.ManageFinalizer(workflowCtx.Context, r.Client, mongosTopology, customresource.UnsetFinalizer); finalizerErr != nil {
			err = errors.Join(err, finalizerErr)
		}
	}
	return r.terminate(workflowCtx, mongosTopology, workflow.MongosTopologyNotConfigured, err)
}

func (r *AtlasMongosTopologyReconciler) terminate(
	ctx *workflow.Context,
	resource api.AtlasCustomResource,
	reason workflow.ConditionReason,
	err error,
) (ctrl.Result, error) {
	condition := api.ReadyType
	r.Log.Errorf("resource %T(%s/%s) failed on condition %s: %s",
		resource, resource.GetNamespace(), resource.GetName(), condition, err)
	result := workflow.Terminate(reason, err)
	ctx.SetConditionFalse(api.ReadyType).SetConditionFromResult(condition, result)

	return result.ReconcileResult()
}

func updateMongosTopologyStatusOption(topology *mongostopology.MongosTopology) status.AtlasMongosTopologyStatusOption {
	return func(topologyStatus *status.AtlasMongosTopologyStatus) {
		mongostopology.ApplyStatus(topologyStatus, topology)
	}
}

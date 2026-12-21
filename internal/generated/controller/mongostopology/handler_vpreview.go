// Copyright 2025 MongoDB Inc
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// 	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package mongostopology

import (
	"context"
	"fmt"

	"github.com/crd2go/constate"
	crapi "github.com/crd2go/crapi"
	vpreviewsdk "github.com/mongodb/atlas-sdk-go/admin"
	controllerruntime "sigs.k8s.io/controller-runtime"
	builder "sigs.k8s.io/controller-runtime/pkg/builder"
	client "sigs.k8s.io/controller-runtime/pkg/client"
	controller "sigs.k8s.io/controller-runtime/pkg/controller"
	reconcile "sigs.k8s.io/controller-runtime/pkg/reconcile"

	akov2generated "github.com/mongodb/mongodb-atlas-kubernetes/v2/generated/v1"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/customresource"
)

type Handlervpreview struct {
	kubeClient         client.Client
	atlasClient        *vpreviewsdk.APIClient
	translator         crapi.Translator
	deletionProtection bool
}

func NewHandlervpreview(kubeClient client.Client, atlasClient *vpreviewsdk.APIClient, translator crapi.Translator, deletionProtection bool) *Handlervpreview {
	return &Handlervpreview{
		atlasClient:        atlasClient,
		deletionProtection: deletionProtection,
		kubeClient:         kubeClient,
		translator:         translator,
	}
}

// topoStatusActive is the only lifecycle status of the dedicated mongos topology
// that counts as reconciled.
const topoStatusActive = "ACTIVE"

// validateImmutableFields rejects spec changes that would silently redirect reconciliation
// to a different Atlas resource. The topology is keyed by cluster name: after the initial
// create, a rename would point updates and deletes at another topology (or stage a new one)
// while abandoning the one AKO already manages. The openapi2crd toolchain has no generic
// CEL extension plugin yet, so the guard lives here; a CEL rule (self == oldSelf) is the
// durable fix.
func (h *Handlervpreview) validateImmutableFields(mongostopology *akov2generated.MongosTopology) error {
	if mongostopology.Spec.Vpreview == nil || mongostopology.Spec.Vpreview.Entry == nil {
		return nil
	}
	name := mongostopology.Spec.Vpreview.Entry.ClusterName
	if name == nil {
		return nil
	}
	if mongostopology.Status.Vpreview != nil &&
		mongostopology.Status.Vpreview.ClusterName != nil &&
		*mongostopology.Status.Vpreview.ClusterName != *name {
		return fmt.Errorf("clusterName cannot be modified after creation: %s -> %s",
			*mongostopology.Status.Vpreview.ClusterName, *name)
	}
	return nil
}

// HandleInitial handles the initial state for version vpreview
func (h *Handlervpreview) HandleInitial(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	if mongostopology.Spec.Vpreview == nil || mongostopology.Spec.Vpreview.Entry == nil {
		return constate.ErrorState(constate.StateInitial, reconcile.TerminalError(fmt.Errorf("spec.vpreview.entry is required")))
	}
	if err := h.validateImmutableFields(mongostopology); err != nil {
		return constate.ErrorState(constate.StateInitial, reconcile.TerminalError(err))
	}
	deps, err := h.getDependencies(ctx, mongostopology)
	if err != nil {
		return constate.ErrorState(constate.StateInitial, fmt.Errorf("failed to get dependencies: %w", err))
	}

	body := &vpreviewsdk.MongosTopologyCreateRequest{}
	params := &vpreviewsdk.CreateGroupMongosTopologyApiParams{
		MongosTopologyCreateRequest: body,
	}

	if err := h.translator.ToAPI(params, mongostopology, deps...); err != nil {
		return constate.ErrorState(constate.StateInitial, fmt.Errorf("failed to translate mongos topology api params: %w", err))
	}

	if err := h.translator.ToAPI(body, mongostopology, deps...); err != nil {
		return constate.ErrorState(constate.StateInitial, fmt.Errorf("failed to translate mongos topology create request: %w", err))
	}

	atlasTopology, _, err := h.atlasClient.ClustersAPI.CreateGroupMongosTopologyWithParams(ctx, params).Execute()
	if vpreviewsdk.IsErrorCode(err, "RESOURCE_ALREADY_EXISTS") {
		// Only recover if a previous reconcile already recorded Atlas state in the status —
		// confirming we manage this topology. An empty status means the conflicting topology
		// is managed by something else (UI, API, another tool). Adopting it would let a CR
		// deletion remove a tier AKO never created. Return an error so the user can import
		// explicitly or pick another cluster name.
		if mongostopology.Status.Vpreview == nil {
			return constate.ErrorState(constate.StateInitial, fmt.Errorf("failed to create mongos topology: %w", err))
		}
		existing, fetchErr := h.fetchStatus(ctx, mongostopology, deps...)
		if fetchErr != nil {
			return constate.ErrorState(constate.StateInitial, fetchErr)
		}
		return constate.NextState(constate.StateCreating, fmt.Sprintf("Adopting existing Mongos Topology %s.", existing.GetClusterName()))
	} else if err != nil {
		return constate.ErrorState(constate.StateInitial, fmt.Errorf("failed to create mongos topology: %w", err))
	}

	topologyCopy := mongostopology.DeepCopy()
	if _, err := h.translator.FromAPI(topologyCopy, atlasTopology); err != nil {
		return constate.ErrorState(constate.StateInitial, fmt.Errorf("failed to translate mongos topology create response: %w", err))
	}

	if err := constate.
		NewPatcher(topologyCopy).
		UpdateStateTracker(deps...).
		UpdateStatus().
		Patch(ctx, h.kubeClient); err != nil {
		return constate.ErrorState(constate.StateInitial, fmt.Errorf("failed to patch mongos topology status: %w", err))
	}
	return constate.NextState(constate.StateCreating, "Creating Mongos Topology.")
}

// HandleImportRequested handles the importrequested state for version vpreview
func (h *Handlervpreview) HandleImportRequested(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	externalName, ok := mongostopology.GetAnnotations()["mongodb.com/external-name"]
	if !ok {
		return constate.ErrorState(constate.StateImportRequested, fmt.Errorf("missing mongodb.com/external-name annotation"))
	}

	// The external name must be persisted into the spec, not just used for the status
	// read: later handlers read spec.vpreview.entry.clusterName for every update and
	// delete, and the constate patcher never applies spec changes.
	topologyCopy := mongostopology.DeepCopy()
	if topologyCopy.Spec.Vpreview.Entry == nil {
		topologyCopy.Spec.Vpreview.Entry = &akov2generated.VpreviewEntry{}
	}
	topologyCopy.Spec.Vpreview.Entry.ClusterName = &externalName
	if err := h.kubeClient.Patch(ctx, topologyCopy, client.MergeFrom(mongostopology)); err != nil {
		return constate.ErrorState(constate.StateImportRequested, fmt.Errorf("failed to persist imported cluster name: %w", err))
	}
	if _, err := h.patchStatus(ctx, topologyCopy); err != nil {
		return constate.ErrorState(constate.StateImportRequested, err)
	}
	return constate.NextState(constate.StateImported, "Imported Mongos Topology.")
}

// HandleImported handles the imported state for version vpreview
func (h *Handlervpreview) HandleImported(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	return h.handleIdle(ctx, mongostopology, constate.StateCreated, constate.StateUpdating)
}

// HandleCreating handles the creating state for version vpreview
func (h *Handlervpreview) HandleCreating(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	return h.handleUpserting(ctx, mongostopology, constate.StateCreating, constate.StateCreated)
}

// HandleCreated handles the created state for version vpreview
func (h *Handlervpreview) HandleCreated(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	return h.handleIdle(ctx, mongostopology, constate.StateCreated, constate.StateUpdating)
}

// HandleUpdating handles the updating state for version vpreview
func (h *Handlervpreview) HandleUpdating(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	return h.handleUpserting(ctx, mongostopology, constate.StateUpdating, constate.StateUpdated)
}

// HandleUpdated handles the updated state for version vpreview
func (h *Handlervpreview) HandleUpdated(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	return h.handleIdle(ctx, mongostopology, constate.StateUpdated, constate.StateUpdating)
}

// HandleDeletionRequested handles the deletionrequested state for version vpreview
func (h *Handlervpreview) HandleDeletionRequested(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	if customresource.IsResourcePolicyKeepOrDefault(mongostopology, h.deletionProtection) {
		return constate.NextState(constate.StateDeleted, "Mongos Topology released.")
	}

	if mongostopology.Status.Vpreview == nil {
		return constate.NextState(constate.StateDeleted, "Mongos Topology is unmanaged.")
	}

	return constate.NextState(constate.StateDeleting, "Deleting Mongos Topology.")
}

// HandleDeleting handles the deleting state for version vpreview
func (h *Handlervpreview) HandleDeleting(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	status := mongostopology.Status.Vpreview
	if status == nil || status.ClusterName == nil || *status.ClusterName == "" {
		return constate.ErrorState(constate.StateDeleting, fmt.Errorf("cannot delete mongos topology without a recorded clusterName"))
	}

	deps, err := h.getDependencies(ctx, mongostopology)
	if err != nil {
		return constate.ErrorState(constate.StateDeleting, fmt.Errorf("failed to get dependencies: %w", err))
	}

	params := &vpreviewsdk.DeleteGroupMongosTopologyApiParams{}
	if err := h.translator.ToAPI(params, mongostopology, deps...); err != nil {
		return constate.ErrorState(constate.StateDeleting, fmt.Errorf("failed to translate mongos topology api params: %w", err))
	}
	// An edit to the Kubernetes spec can point at a different Atlas cluster.
	params.ClusterName = *status.ClusterName

	_, err = h.atlasClient.ClustersAPI.DeleteGroupMongosTopologyWithParams(ctx, params).Execute()
	switch {
	case vpreviewsdk.IsErrorCode(err, "MONGOS_TOPOLOGY_NOT_DEDICATED") || vpreviewsdk.IsErrorCode(err, "NOT_FOUND") || vpreviewsdk.IsErrorCode(err, "CLUSTER_NOT_FOUND"):
		// Already colocated, or the cluster and any staged topology are gone: nothing left to remove.
		return constate.NextState(constate.StateDeleted, "Deleted")
	case vpreviewsdk.IsErrorCode(err, "MONGOS_TOPOLOGY_TRANSITION_IN_PROGRESS"):
		// The cluster is mid-transition; deleting is rejected until it settles. Requeue.
		return constate.ErrorState(constate.StateDeleting, fmt.Errorf("mongos topology transition in progress"))
	case err != nil:
		return constate.ErrorState(constate.StateDeleting, fmt.Errorf("failed to delete mongos topology: %w", err))
	}

	// The DELETE is accepted (204) whether it dropped a staged topology or started the
	// transition back to colocated; the topology resource disappears from Atlas either
	// way, so the K8s object can be removed while Atlas finishes the transition.
	return constate.NextState(constate.StateDeleted, "Deleted")
}

// For returns the resource and predicates for the controller
func (h *Handlervpreview) For() (client.Object, builder.Predicates) {
	return &akov2generated.MongosTopology{}, builder.WithPredicates()
}

// SetupWithManager sets up the controller with the Manager
func (h *Handlervpreview) SetupWithManager(mgr controllerruntime.Manager, rec reconcile.Reconciler, defaultOptions controller.Options) error {
	// This method is not used for version-specific handlers but required by StateHandler interface
	return nil
}

// handleUpserting refreshes the observed status from Atlas and keeps the resource in its
// current state until the topology reports ACTIVE. The state tracker is deliberately NOT
// advanced here: a spec edit made while Atlas is still applying the previous request must
// not be recorded as reconciled, or the idle state would skip sending it after the
// transition settles.
func (h *Handlervpreview) handleUpserting(ctx context.Context, mongostopology *akov2generated.MongosTopology, currentState, finalState constate.ResourceState) (constate.Result, error) {
	if err := h.validateImmutableFields(mongostopology); err != nil {
		return constate.ErrorState(currentState, reconcile.TerminalError(err))
	}
	atlasTopology, err := h.fetchStatus(ctx, mongostopology)
	if err != nil {
		return constate.ErrorState(currentState, err)
	}
	if atlasTopology.GetStatus() != topoStatusActive {
		return constate.NextState(currentState, "Upserting Mongos Topology.")
	}
	return constate.NextState(finalState, "Upserted Mongos Topology.")
}

// handleIdle reconciles drift between the spec and the observed status for the settled states.
func (h *Handlervpreview) handleIdle(ctx context.Context, mongostopology *akov2generated.MongosTopology, currentState, finalState constate.ResourceState) (constate.Result, error) {
	if err := h.validateImmutableFields(mongostopology); err != nil {
		return constate.ErrorState(currentState, reconcile.TerminalError(err))
	}
	deps, err := h.getDependencies(ctx, mongostopology)
	if err != nil {
		return constate.ErrorState(currentState, fmt.Errorf("failed to get dependencies: %w", err))
	}

	update, err := constate.ShouldUpdate(mongostopology, deps...)
	if err != nil {
		return constate.ErrorState(currentState, reconcile.TerminalError(err))
	}

	if !update {
		return constate.NextState(currentState, "Mongos topology up to date. No update required.")
	}

	body := &vpreviewsdk.MongosTopologyUpdateRequest{}
	params := &vpreviewsdk.UpdateGroupMongosTopologyApiParams{
		MongosTopologyUpdateRequest: body,
	}

	if err := h.translator.ToAPI(params, mongostopology, deps...); err != nil {
		return constate.ErrorState(currentState, fmt.Errorf("failed to translate update mongos topology parameters: %w", err))
	}

	if err := h.translator.ToAPI(body, mongostopology, deps...); err != nil {
		return constate.ErrorState(currentState, fmt.Errorf("failed to translate update mongos topology request: %w", err))
	}

	atlasTopology, _, err := h.atlasClient.ClustersAPI.UpdateGroupMongosTopologyWithParams(ctx, params).Execute()
	if err != nil {
		return constate.ErrorState(currentState, fmt.Errorf("failed to update mongos topology: %w", err))
	}

	topologyCopy := mongostopology.DeepCopy()
	if _, err := h.translator.FromAPI(topologyCopy, atlasTopology); err != nil {
		return constate.ErrorState(currentState, fmt.Errorf("failed to translate update mongos topology response: %w", err))
	}

	if err := constate.
		NewPatcher(topologyCopy).
		UpdateStateTracker(deps...).
		UpdateStatus().
		Patch(ctx, h.kubeClient); err != nil {
		return constate.ErrorState(currentState, fmt.Errorf("failed to patch mongos topology: %w", err))
	}

	return constate.NextState(finalState, "Updating Mongos Topology.")
}

// patchStatus reads the current Atlas state, records it in the status, and advances the
// state tracker. Only used where the observed state reflects the current generation
// (import): during pending Atlas operations the tracker must stay behind the generation
// so the idle state still sends the pending spec.
func (h *Handlervpreview) patchStatus(ctx context.Context, mongostopology *akov2generated.MongosTopology) (*vpreviewsdk.MongosTopologyResponse, error) {
	deps, err := h.getDependencies(ctx, mongostopology)
	if err != nil {
		return nil, err
	}
	params := &vpreviewsdk.GetGroupMongosTopologyApiParams{}
	if err := h.translator.ToAPI(params, mongostopology, deps...); err != nil {
		return nil, fmt.Errorf("failed to translate get mongos topology parameters: %w", err)
	}

	atlasTopology, _, err := h.atlasClient.ClustersAPI.GetGroupMongosTopologyWithParams(ctx, params).Execute()
	if err != nil {
		return nil, fmt.Errorf("failed to get mongos topology: %w", err)
	}

	topologyCopy := mongostopology.DeepCopy()
	if _, err := h.translator.FromAPI(topologyCopy, atlasTopology, deps...); err != nil {
		return nil, fmt.Errorf("failed to translate get mongos topology response: %w", err)
	}

	if err := constate.
		NewPatcher(topologyCopy).
		UpdateStateTracker(deps...).
		UpdateStatus().
		Patch(ctx, h.kubeClient); err != nil {
		return nil, fmt.Errorf("failed to patch mongos topology: %w", err)
	}

	return atlasTopology, nil
}

// fetchStatus reads the current Atlas state into the status without advancing the state
// tracker, so a spec generation that has not been sent to Atlas yet stays pending.
func (h *Handlervpreview) fetchStatus(ctx context.Context, mongostopology *akov2generated.MongosTopology, deps ...client.Object) (*vpreviewsdk.MongosTopologyResponse, error) {
	if len(deps) == 0 {
		var err error
		deps, err = h.getDependencies(ctx, mongostopology)
		if err != nil {
			return nil, err
		}
	}
	params := &vpreviewsdk.GetGroupMongosTopologyApiParams{}
	if err := h.translator.ToAPI(params, mongostopology, deps...); err != nil {
		return nil, fmt.Errorf("failed to translate get mongos topology parameters: %w", err)
	}

	atlasTopology, _, err := h.atlasClient.ClustersAPI.GetGroupMongosTopologyWithParams(ctx, params).Execute()
	if err != nil {
		return nil, fmt.Errorf("failed to get mongos topology: %w", err)
	}

	topologyCopy := mongostopology.DeepCopy()
	if _, err := h.translator.FromAPI(topologyCopy, atlasTopology, deps...); err != nil {
		return nil, fmt.Errorf("failed to translate get mongos topology response: %w", err)
	}

	if err := constate.
		NewPatcher(topologyCopy).
		UpdateStatus().
		Patch(ctx, h.kubeClient); err != nil {
		return nil, fmt.Errorf("failed to patch mongos topology: %w", err)
	}

	return atlasTopology, nil
}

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
	"errors"
	"fmt"

	constate "github.com/crd2go/constate"
	controllerruntime "sigs.k8s.io/controller-runtime"
	builder "sigs.k8s.io/controller-runtime/pkg/builder"
	client "sigs.k8s.io/controller-runtime/pkg/client"
	controller "sigs.k8s.io/controller-runtime/pkg/controller"
	handler "sigs.k8s.io/controller-runtime/pkg/handler"
	predicate "sigs.k8s.io/controller-runtime/pkg/predicate"
	reconcile "sigs.k8s.io/controller-runtime/pkg/reconcile"

	akov2generated "github.com/mongodb/mongodb-atlas-kubernetes/v2/generated/v1"
	atlas "github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/atlas"
	reconciler "github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/reconciler"
	indexers "github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/generated/indexers"
)

// getHandlerForResource selects the appropriate version-specific handler based on which resource spec version is set
func (h *Handler) getHandlerForResource(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.StateHandler[akov2generated.MongosTopology], error) {
	atlasClients, err := h.getSDKClientSet(ctx, mongostopology)
	if err != nil {
		return nil, err
	}
	// Check which resource spec version is set and validate that only one is specified
	var versionCount int
	var selectedHandler constate.StateHandler[akov2generated.MongosTopology]

	if mongostopology.Spec.Vpreview != nil {
		translator, ok := h.translators["vpreview"]
		if ok != true {
			return nil, errors.New("unsupported version vpreview set in CR")
		}
		versionCount++
		selectedHandler = h.handlervpreview(h.Client, atlasClients.SdkClientPreview, translator, h.deletionProtection)
	}

	if versionCount == 0 {
		return nil, fmt.Errorf("no resource spec version specified - please set one of the available spec versions")
	}
	if versionCount > 1 {
		return nil, fmt.Errorf("multiple resource spec versions specified - please set only one spec version")
	}
	return selectedHandler, nil
}

// HandleInitial delegates to the version-specific handler
func (h *Handler) HandleInitial(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	handler, err := h.getHandlerForResource(ctx, mongostopology)
	if err != nil {
		return constate.ErrorState(constate.StateInitial, err)
	}
	return handler.HandleInitial(ctx, mongostopology)
}

// HandleImportRequested delegates to the version-specific handler
func (h *Handler) HandleImportRequested(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	handler, err := h.getHandlerForResource(ctx, mongostopology)
	if err != nil {
		return constate.ErrorState(constate.StateImportRequested, err)
	}
	return handler.HandleImportRequested(ctx, mongostopology)
}

// HandleImported delegates to the version-specific handler
func (h *Handler) HandleImported(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	handler, err := h.getHandlerForResource(ctx, mongostopology)
	if err != nil {
		return constate.ErrorState(constate.StateImported, err)
	}
	return handler.HandleImported(ctx, mongostopology)
}

// HandleCreating delegates to the version-specific handler
func (h *Handler) HandleCreating(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	handler, err := h.getHandlerForResource(ctx, mongostopology)
	if err != nil {
		return constate.ErrorState(constate.StateCreating, err)
	}
	return handler.HandleCreating(ctx, mongostopology)
}

// HandleCreated delegates to the version-specific handler
func (h *Handler) HandleCreated(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	handler, err := h.getHandlerForResource(ctx, mongostopology)
	if err != nil {
		return constate.ErrorState(constate.StateCreated, err)
	}
	return handler.HandleCreated(ctx, mongostopology)
}

// HandleUpdating delegates to the version-specific handler
func (h *Handler) HandleUpdating(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	handler, err := h.getHandlerForResource(ctx, mongostopology)
	if err != nil {
		return constate.ErrorState(constate.StateUpdating, err)
	}
	return handler.HandleUpdating(ctx, mongostopology)
}

// HandleUpdated delegates to the version-specific handler
func (h *Handler) HandleUpdated(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	handler, err := h.getHandlerForResource(ctx, mongostopology)
	if err != nil {
		return constate.ErrorState(constate.StateUpdated, err)
	}
	return handler.HandleUpdated(ctx, mongostopology)
}

// HandleDeletionRequested delegates to the version-specific handler
func (h *Handler) HandleDeletionRequested(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	handler, err := h.getHandlerForResource(ctx, mongostopology)
	if err != nil {
		return constate.ErrorState(constate.StateDeletionRequested, err)
	}
	return handler.HandleDeletionRequested(ctx, mongostopology)
}

// HandleDeleting delegates to the version-specific handler
func (h *Handler) HandleDeleting(ctx context.Context, mongostopology *akov2generated.MongosTopology) (constate.Result, error) {
	handler, err := h.getHandlerForResource(ctx, mongostopology)
	if err != nil {
		return constate.ErrorState(constate.StateDeleting, err)
	}
	return handler.HandleDeleting(ctx, mongostopology)
}

// For returns the resource and predicates for the controller
func (h *Handler) For() (client.Object, builder.Predicates) {
	obj := &akov2generated.MongosTopology{}
	return obj, builder.WithPredicates(h.predicates...)
}
func (h *Handler) SetupWithManager(mgr controllerruntime.Manager, rec reconcile.Reconciler, defaultOptions controller.Options) error {
	h.Client = mgr.GetClient()
	return controllerruntime.NewControllerManagedBy(mgr).Named("MongosTopology").For(h.For()).Watches(&akov2generated.Group{}, handler.EnqueueRequestsFromMapFunc(indexers.NewMongosTopologyByGroupMapFunc(h.Client)), builder.WithPredicates(predicate.ResourceVersionChangedPredicate{})).WithOptions(defaultOptions).Complete(rec)
}

// getSDKClientSet creates an Atlas SDK client set using credentials from the resource's connection secret
func (h *Handler) getSDKClientSet(ctx context.Context, mongostopology *akov2generated.MongosTopology) (*atlas.ClientSet, error) {
	var connectionSecretRef *client.ObjectKey
	if mongostopology.Spec.ConnectionSecretRef != nil {
		connectionSecretRef = &client.ObjectKey{
			Name:      mongostopology.Spec.ConnectionSecretRef.Name,
			Namespace: mongostopology.Namespace,
		}
	}

	connectionConfig, err := reconciler.GetConnectionConfig(ctx, h.Client, connectionSecretRef, &h.GlobalSecretRef)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve Atlas credentials: %w", err)
	}

	clientSet, err := h.AtlasProvider.SdkClientSet(ctx, connectionConfig.Credentials, h.Log)
	if err != nil {
		return nil, fmt.Errorf("failed to setup Atlas SDK client: %w", err)
	}

	return clientSet, nil
}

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
	"time"

	"go.uber.org/zap"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/cluster"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	akov2 "github.com/mongodb/mongodb-atlas-kubernetes/v2/api/v1"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/atlas"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/customresource"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/reconciler"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/indexer"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/pkg/ratelimit"
)

// AtlasMongosTopologyReconciler reconciles an AtlasMongosTopology object
type AtlasMongosTopologyReconciler struct {
	reconciler.AtlasReconciler
	Scheme                   *runtime.Scheme
	EventRecorder            record.EventRecorder
	GlobalPredicates         []predicate.Predicate
	ObjectDeletionProtection bool
	independentSyncPeriod    time.Duration
	maxConcurrentReconciles  int
}

// +kubebuilder:rbac:groups=atlas.mongodb.com,resources=atlasmongostopologies,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=atlas.mongodb.com,resources=atlasmongostopologies/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=atlas.mongodb.com,resources=atlasmongostopologies/finalizers,verbs=update
// +kubebuilder:rbac:groups=atlas.mongodb.com,namespace=default,resources=atlasmongostopologies,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=atlas.mongodb.com,namespace=default,resources=atlasmongostopologies/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=atlas.mongodb.com,namespace=default,resources=atlasmongostopologies/finalizers,verbs=update

// Reconcile Atlas Mongos Topology resources
func (r *AtlasMongosTopologyReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	r.Log.Infow("-> Starting AtlasMongosTopology reconciliation")

	mongosTopology := akov2.AtlasMongosTopology{}
	result := customresource.PrepareResource(ctx, r.Client, req, &mongosTopology, r.Log)
	if !result.IsOk() {
		return result.ReconcileResult()
	}
	return r.handleCustomResource(ctx, &mongosTopology)
}

// For prepares the controller for its target Custom Resource; Mongos Topologies
func (r *AtlasMongosTopologyReconciler) For() (client.Object, builder.Predicates) {
	return &akov2.AtlasMongosTopology{}, builder.WithPredicates(r.GlobalPredicates...)
}

// SetupWithManager sets up the controller with the Manager.
func (r *AtlasMongosTopologyReconciler) SetupWithManager(mgr ctrl.Manager, skipNameValidation bool) error {
	return ctrl.NewControllerManagedBy(mgr).
		Named("AtlasMongosTopology").
		For(r.For()).
		Watches(
			&akov2.AtlasProject{},
			handler.EnqueueRequestsFromMapFunc(r.mongosTopologyForProjectMapFunc()),
			builder.WithPredicates(predicate.ResourceVersionChangedPredicate{}),
		).
		Watches(
			&corev1.Secret{},
			handler.EnqueueRequestsFromMapFunc(r.mongosTopologyForCredentialMapFunc()),
			builder.WithPredicates(predicate.ResourceVersionChangedPredicate{}),
		).
		WithOptions(controller.TypedOptions[reconcile.Request]{
			RateLimiter:             ratelimit.NewRateLimiter[reconcile.Request](),
			SkipNameValidation:      new(skipNameValidation),
			MaxConcurrentReconciles: r.maxConcurrentReconciles}).
		Complete(r)
}

func (r *AtlasMongosTopologyReconciler) mongosTopologyForProjectMapFunc() handler.MapFunc {
	return indexer.ProjectsIndexMapperFunc(
		indexer.AtlasMongosTopologyByProjectIndex,
		func() *akov2.AtlasMongosTopologyList { return &akov2.AtlasMongosTopologyList{} },
		indexer.MongosTopologyRequests,
		r.Client,
		r.Log,
	)
}

func (r *AtlasMongosTopologyReconciler) mongosTopologyForCredentialMapFunc() handler.MapFunc {
	return indexer.CredentialsIndexMapperFunc(
		indexer.AtlasMongosTopologyCredentialsIndex,
		func() *akov2.AtlasMongosTopologyList { return &akov2.AtlasMongosTopologyList{} },
		indexer.MongosTopologyRequests,
		r.Client,
		r.Log,
	)
}

func NewAtlasMongosTopologyReconciler(c cluster.Cluster, predicates []predicate.Predicate, atlasProvider atlas.Provider, deletionProtection bool, logger *zap.Logger, independentSyncPeriod time.Duration, globalSecretRef client.ObjectKey, maxConcurrentReconciles int) *AtlasMongosTopologyReconciler {
	return &AtlasMongosTopologyReconciler{
		Client:                   c.GetClient(),
		Log:                      logger.Named("controllers").Named("AtlasMongosTopology").Sugar(),
		GlobalSecretRef:          globalSecretRef,
		AtlasProvider:            atlasProvider,
		Scheme:                   c.GetScheme(),
		EventRecorder:            c.GetEventRecorderFor("AtlasMongosTopology"),
		GlobalPredicates:         predicates,
		ObjectDeletionProtection: deletionProtection,
		independentSyncPeriod:    independentSyncPeriod,
		maxConcurrentReconciles:  maxConcurrentReconciles,
	}
}

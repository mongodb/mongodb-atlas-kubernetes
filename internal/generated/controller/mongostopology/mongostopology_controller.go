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
	"fmt"

	constate "github.com/crd2go/constate"
	crapi "github.com/crd2go/crapi"
	vpreviewsdk "github.com/mongodb/atlas-sdk-go/admin"
	zap "go.uber.org/zap"
	client "sigs.k8s.io/controller-runtime/pkg/client"
	cluster "sigs.k8s.io/controller-runtime/pkg/cluster"
	predicate "sigs.k8s.io/controller-runtime/pkg/predicate"

	akov2generated "github.com/mongodb/mongodb-atlas-kubernetes/v2/generated/v1"
	atlas "github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/atlas"
	reconciler "github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/reconciler"
	crds "github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/generated/crds"
	handler "github.com/mongodb/mongodb-atlas-kubernetes/v2/pkg/handler"
)

const (
	// crdVersion of the controler
	crdVersion = "v1"
)

var (
	// sdkVersions supported by this controller
	sdkVersions = []string{"vpreview"}
)

// +kubebuilder:rbac:groups=atlas.generated.mongodb.com,resources=mongostopologies,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=atlas.generated.mongodb.com,resources=mongostopologies/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=atlas.generated.mongodb.com,resources=mongostopologies/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch

// +kubebuilder:rbac:groups=atlas.generated.mongodb.com,namespace=default,resources=mongostopologies,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=atlas.generated.mongodb.com,namespace=default,resources=mongostopologies/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=atlas.generated.mongodb.com,namespace=default,resources=mongostopologies/finalizers,verbs=update
// +kubebuilder:rbac:groups="",namespace=default,resources=secrets,verbs=get;list;watch
// +kubebuilder:rbac:groups="",namespace=default,resources=events,verbs=create;patch

type Handler struct {
	constate.StateHandler[akov2generated.MongosTopology]
	reconciler.AtlasReconciler
	deletionProtection bool
	predicates         []predicate.Predicate
	translators        map[string]crapi.Translator
	handlervpreview    handler.VersionedHandlerFunc[vpreviewsdk.APIClient, akov2generated.MongosTopology]
}

func NewMongosTopologyReconciler(
	c cluster.Cluster,
	atlasProvider atlas.Provider,
	logger *zap.Logger,
	globalSecretRef client.ObjectKey,
	deletionProtection bool,
	reapplySupport bool,
	predicates []predicate.Predicate) (*constate.Reconciler[akov2generated.MongosTopology], error) {
	crd, err := crds.EmbeddedCRD("MongosTopology")
	if err != nil {
		return nil, fmt.Errorf("failed to read CRD for MongosTopology: %w", err)
	}
	translators, err := crapi.NewPerVersionTranslators(c.GetScheme(), crd, crdVersion, sdkVersions...)
	if err != nil {
		return nil, fmt.Errorf("failed to get translator set for MongosTopology: %w", err)
	}
	// Create main handler dispatcher
	mongostopologyHandler := &Handler{
		AtlasReconciler: reconciler.AtlasReconciler{
			AtlasProvider:   atlasProvider,
			Client:          c.GetClient(),
			GlobalSecretRef: globalSecretRef,
			Log:             logger.Named("controllers").Named("AtlasMongosTopology").Sugar(),
		},
		deletionProtection: deletionProtection,
		handlervpreview:    handlervpreviewFunc,
		predicates:         predicates,
		translators:        translators,
	}

	return constate.NewStateReconciler(mongostopologyHandler, constate.WithCluster[akov2generated.MongosTopology](c), constate.WithReapplySupport[akov2generated.MongosTopology](reapplySupport)), nil
}
func handlervpreviewFunc(kubeClient client.Client, atlasClient *vpreviewsdk.APIClient, translator crapi.Translator, deletionProtection bool) constate.StateHandler[akov2generated.MongosTopology] {
	return NewHandlervpreview(kubeClient, atlasClient, translator, deletionProtection)
}

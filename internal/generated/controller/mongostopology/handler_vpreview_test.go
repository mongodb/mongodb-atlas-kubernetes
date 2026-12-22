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

package mongostopology_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/crd2go/constate"
	crapi "github.com/crd2go/crapi"
	preview "github.com/mongodb/atlas-sdk-go/admin"
	previewmocks "github.com/mongodb/atlas-sdk-go/mockadmin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/runtime"
	client "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/yaml"

	akov2generated "github.com/mongodb/mongodb-atlas-kubernetes/v2/generated/v1"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/generated/controller/mongostopology"
	crds "github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/generated/crds"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/test/helper/cel"
)

const (
	testClusterName = "test-cluster"
	testNamespace   = "ns1"
	testGroupName   = "test-group"
	testGroupID     = "62b6e34b3d91647abb20e7b8"
)

func TestTopologyIdentityAdmission(t *testing.T) {
	crd, err := crds.EmbeddedCRD("MongosTopology")
	require.NoError(t, err)
	data, err := yaml.Marshal(crd)
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "mongostopology.yaml")
	require.NoError(t, os.WriteFile(path, data, 0600))
	validate, err := cel.VersionValidatorFromFile(t, path, "v1")
	require.NoError(t, err)
	version := crd.Spec.Versions[0].Schema.OpenAPIV3Schema.Properties["spec"].Properties["vpreview"]
	require.Contains(t, version.Required, "groupId")
	require.NotContains(t, version.Properties, "groupRef")

	object := func(groupID, clusterName string) map[string]any {
		return map[string]any{"spec": map[string]any{
			"connectionSecretRef": map[string]any{"name": "atlas-credentials"},
			"vpreview": map[string]any{
				"groupId": groupID,
				"entry":   map[string]any{"clusterName": clusterName},
			},
		}}
	}
	current := object(testGroupID, testClusterName)
	require.Empty(t, validate(current, nil))
	require.ErrorContains(t, validate(object(testGroupID, ""), nil).ToAggregate(), "clusterName cannot be empty")
	require.ErrorContains(t, validate(object("", testClusterName), nil).ToAggregate(), "groupId cannot be empty")
	require.ErrorContains(t, validate(object(testGroupID, "another-cluster"), current).ToAggregate(), "clusterName cannot be modified after creation")
	require.ErrorContains(t, validate(object("32b6e34b3d91647abb20e7b8", testClusterName), current).ToAggregate(), "groupId cannot be modified after creation")
	for _, path := range [][]string{{"spec"}, {"spec", "vpreview"}, {"spec", "vpreview", "entry"}, {"spec", "vpreview", "entry", "clusterName"}} {
		updated := object(testGroupID, testClusterName)
		parent := updated
		for _, key := range path[:len(path)-1] {
			parent = parent[key].(map[string]any)
		}
		delete(parent, path[len(path)-1])
		require.ErrorContains(t, validate(updated, current).ToAggregate(), "spec.vpreview.entry.clusterName is required", "removed %v", path)
	}
}

func TestHandleInitial(t *testing.T) {
	fixture := setupTestFixture(t)
	deletionProtection := false

	for _, tc := range []struct {
		title                   string
		mongosTopology          *akov2generated.MongosTopology
		kubeObjects             []client.Object
		atlasCreateTopologyFunc func() (*preview.MongosTopologyResponse, *http.Response, error)
		atlasGetTopologyFunc    func() (*preview.MongosTopologyResponse, *http.Response, error)
		interceptorFuncs        *interceptor.Funcs
		want                    constate.Result
		wantErr                 string
	}{
		{
			title:          "create mongos topology",
			mongosTopology: defaultTestTopology(testClusterName, testNamespace),
			atlasCreateTopologyFunc: func() (*preview.MongosTopologyResponse, *http.Response, error) {
				return activeTestTopology(), nil, nil
			},
			want: reenqueueResult(constate.StateCreating, "Creating Mongos Topology."),
		},
		{
			title:          "adopt existing topology",
			mongosTopology: withStatus(defaultTestTopology(testClusterName, testNamespace)),
			atlasCreateTopologyFunc: func() (*preview.MongosTopologyResponse, *http.Response, error) {
				apiErr := &preview.GenericOpenAPIError{}
				apiErr.SetModel(preview.ApiError{ErrorCode: "RESOURCE_ALREADY_EXISTS"})
				return nil, nil, apiErr
			},
			atlasGetTopologyFunc: func() (*preview.MongosTopologyResponse, *http.Response, error) {
				return activeTestTopology(), nil, nil
			},
			want: reenqueueResult(constate.StateCreating, "Adopting existing Mongos Topology test-cluster."),
		},
		{
			title:          "conflict without prior status is not adopted",
			mongosTopology: defaultTestTopology(testClusterName, testNamespace),
			atlasCreateTopologyFunc: func() (*preview.MongosTopologyResponse, *http.Response, error) {
				apiErr := &preview.GenericOpenAPIError{}
				apiErr.SetModel(preview.ApiError{ErrorCode: "RESOURCE_ALREADY_EXISTS"})
				return nil, nil, apiErr
			},
			want:    constate.Result{NextState: constate.StateInitial},
			wantErr: "failed to create mongos topology",
		},
		{
			title:          "atlas API error",
			mongosTopology: defaultTestTopology(testClusterName, testNamespace),
			atlasCreateTopologyFunc: func() (*preview.MongosTopologyResponse, *http.Response, error) {
				return nil, nil, fmt.Errorf("atlas API error: topology creation failed")
			},
			want:    constate.Result{NextState: constate.StateInitial},
			wantErr: "failed to create mongos topology",
		},
	} {
		t.Run(tc.title, func(t *testing.T) {
			fakeClient := fixture.buildFakeClient(tc.mongosTopology, nil, tc.interceptorFuncs)

			clustersAPI := previewmocks.NewClustersAPI(t)
			if tc.atlasCreateTopologyFunc != nil {
				topology, rsp, err := tc.atlasCreateTopologyFunc()
				req := preview.CreateGroupMongosTopologyApiRequest{ApiService: clustersAPI}
				clustersAPI.EXPECT().CreateGroupMongosTopologyWithParams(mock.Anything, mock.MatchedBy(func(params *preview.CreateGroupMongosTopologyApiParams) bool {
					return params.GroupId == testGroupID && params.MongosTopologyCreateRequest.GetClusterName() == testClusterName
				})).Return(req)
				clustersAPI.EXPECT().CreateGroupMongosTopologyExecute(req).Return(topology, rsp, err)
			}
			if tc.atlasGetTopologyFunc != nil {
				topology, rsp, err := tc.atlasGetTopologyFunc()
				req := preview.GetGroupMongosTopologyApiRequest{ApiService: clustersAPI}
				clustersAPI.EXPECT().GetGroupMongosTopologyWithParams(mock.Anything, mock.Anything).Return(req)
				clustersAPI.EXPECT().GetGroupMongosTopologyExecute(req).Return(topology, rsp, err)
			}

			atlasClient := buildAtlasClient(clustersAPI)
			handler := fixture.buildHandler(fakeClient, atlasClient, deletionProtection)

			ctx := context.Background()
			got, err := handler.HandleInitial(ctx, tc.mongosTopology)
			assertError(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestHandleDeletionRequested(t *testing.T) {
	fixture := setupTestFixture(t)

	for _, tc := range []struct {
		title              string
		mongosTopology     *akov2generated.MongosTopology
		deletionProtection bool
		want               constate.Result
	}{
		{
			title:              "delete with protection disabled",
			mongosTopology:     withStatus(defaultTestTopology(testClusterName, testNamespace)),
			deletionProtection: false,
			want:               reenqueueResult(constate.StateDeleting, "Deleting Mongos Topology."),
		},
		{
			title: "delete with keep annotation",
			mongosTopology: withResourcePolicyKeep(
				withStatus(defaultTestTopology(testClusterName, testNamespace)),
			),
			deletionProtection: false,
			want:               nextStateResult(constate.StateDeleted, "Mongos Topology released."),
		},
		{
			title:              "delete with deletion protection enabled",
			mongosTopology:     withStatus(defaultTestTopology(testClusterName, testNamespace)),
			deletionProtection: true,
			want:               nextStateResult(constate.StateDeleted, "Mongos Topology released."),
		},
		{
			title:              "delete unmanaged topology",
			mongosTopology:     defaultTestTopology(testClusterName, testNamespace),
			deletionProtection: false,
			want:               nextStateResult(constate.StateDeleted, "Mongos Topology is unmanaged."),
		},
	} {
		t.Run(tc.title, func(t *testing.T) {
			fakeClient := fixture.buildFakeClient(tc.mongosTopology, []client.Object{}, nil)

			handler := fixture.buildHandler(fakeClient, buildAtlasClient(previewmocks.NewClustersAPI(t)), tc.deletionProtection)

			ctx := context.Background()
			got, err := handler.HandleDeletionRequested(ctx, tc.mongosTopology)
			assertError(t, err, "")
			require.Equal(t, tc.want, got)
		})
	}
}

func TestHandleDeleting(t *testing.T) {
	fixture := setupTestFixture(t)

	for _, tc := range []struct {
		title                   string
		mongosTopology          *akov2generated.MongosTopology
		atlasDeleteTopologyFunc func() (*http.Response, error)
		want                    constate.Result
		wantErr                 string
	}{
		{
			title:          "delete accepted",
			mongosTopology: withStatus(defaultTestTopology(testClusterName, testNamespace)),
			atlasDeleteTopologyFunc: func() (*http.Response, error) {
				return nil, nil
			},
			want: nextStateResult(constate.StateDeleted, "Deleted."),
		},
		{
			title:          "topology already gone from Atlas",
			mongosTopology: withStatus(defaultTestTopology(testClusterName, testNamespace)),
			atlasDeleteTopologyFunc: func() (*http.Response, error) {
				apiErr := &preview.GenericOpenAPIError{}
				apiErr.SetModel(preview.ApiError{ErrorCode: "NOT_FOUND"})
				return nil, apiErr
			},
			want: nextStateResult(constate.StateDeleted, "Deleted."),
		},
		{
			title:          "cluster and staged topology already gone from Atlas",
			mongosTopology: withStatus(defaultTestTopology(testClusterName, testNamespace)),
			atlasDeleteTopologyFunc: func() (*http.Response, error) {
				apiErr := &preview.GenericOpenAPIError{}
				apiErr.SetModel(preview.ApiError{ErrorCode: "CLUSTER_NOT_FOUND"})
				return nil, apiErr
			},
			want: nextStateResult(constate.StateDeleted, "Deleted."),
		},
		{
			title:          "transition in progress requeues",
			mongosTopology: withStatus(defaultTestTopology(testClusterName, testNamespace)),
			atlasDeleteTopologyFunc: func() (*http.Response, error) {
				apiErr := &preview.GenericOpenAPIError{}
				apiErr.SetModel(preview.ApiError{ErrorCode: "MONGOS_TOPOLOGY_TRANSITION_IN_PROGRESS"})
				return nil, apiErr
			},
			want:    constate.Result{NextState: constate.StateDeleting},
			wantErr: "mongos topology transition in progress",
		},
	} {
		t.Run(tc.title, func(t *testing.T) {
			fakeClient := fixture.buildFakeClient(tc.mongosTopology, []client.Object{}, nil)

			clustersAPI := previewmocks.NewClustersAPI(t)
			if tc.atlasDeleteTopologyFunc != nil {
				rsp, err := tc.atlasDeleteTopologyFunc()
				req := preview.DeleteGroupMongosTopologyApiRequest{ApiService: clustersAPI}
				clustersAPI.EXPECT().DeleteGroupMongosTopologyWithParams(mock.Anything, &preview.DeleteGroupMongosTopologyApiParams{
					GroupId: testGroupID, ClusterName: testClusterName,
				}).Return(req)
				clustersAPI.EXPECT().DeleteGroupMongosTopologyExecute(req).Return(rsp, err)
			}

			handler := fixture.buildHandler(fakeClient, buildAtlasClient(clustersAPI), false)

			ctx := context.Background()
			got, err := handler.HandleDeleting(ctx, tc.mongosTopology)
			assertError(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestHandleCreatingDoesNotAdvanceStateTracker(t *testing.T) {
	fixture := setupTestFixture(t)

	// A spec edit bumped the generation while Atlas was still applying the previous
	// request. The GET-based status refresh must not mark this generation as reconciled,
	// otherwise the idle state would skip sending the pending spec.
	topology := defaultTestTopology(testClusterName, testNamespace)
	topology.Generation = 2
	topology.Annotations = map[string]string{constate.AnnotationStateTracker: "stale-tracker"}
	topology = withStatus(topology)

	fakeClient := fixture.buildFakeClient(topology, nil, nil)

	clustersAPI := previewmocks.NewClustersAPI(t)
	req := preview.GetGroupMongosTopologyApiRequest{ApiService: clustersAPI}
	clustersAPI.EXPECT().GetGroupMongosTopologyWithParams(mock.Anything, mock.Anything).Return(req)
	clustersAPI.EXPECT().GetGroupMongosTopologyExecute(req).Return(activeTestTopology(), nil, nil)

	handler := fixture.buildHandler(fakeClient, buildAtlasClient(clustersAPI), false)

	got, err := handler.HandleCreating(context.Background(), topology)
	require.NoError(t, err)
	require.Equal(t, nextStateResult(constate.StateCreated, "Upserted Mongos Topology."), got)
	assert.Equal(t, "stale-tracker", topology.Annotations[constate.AnnotationStateTracker],
		"GET-based status refresh must not advance the state tracker for a generation that was not sent to Atlas")
}

func TestHandleImportRequested(t *testing.T) {
	fixture := setupTestFixture(t)
	for _, tc := range []struct {
		name       string
		annotation string
		wantErr    string
	}{
		{name: "matching cluster name", annotation: testClusterName},
		{name: "mismatched cluster name", annotation: "another-cluster", wantErr: "must match"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			topology := defaultTestTopology(testClusterName, testNamespace)
			topology.Annotations = map[string]string{"mongodb.com/external-name": tc.annotation}
			kubeClient := fixture.buildFakeClient(topology, []client.Object{}, &interceptor.Funcs{
				Patch: func(context.Context, client.WithWatch, client.Object, client.Patch, ...client.PatchOption) error {
					t.Fatal("import must not patch the spec")
					return nil
				},
			})
			clustersAPI := previewmocks.NewClustersAPI(t)
			if tc.wantErr == "" {
				req := preview.GetGroupMongosTopologyApiRequest{ApiService: clustersAPI}
				clustersAPI.EXPECT().GetGroupMongosTopologyWithParams(mock.Anything, &preview.GetGroupMongosTopologyApiParams{
					GroupId: testGroupID, ClusterName: testClusterName,
				}).Return(req)
				clustersAPI.EXPECT().GetGroupMongosTopologyExecute(req).Return(activeTestTopology(), nil, nil)
			}
			handler := fixture.buildHandler(kubeClient, buildAtlasClient(clustersAPI), false)
			ctx := context.Background()
			got, err := handler.HandleImportRequested(ctx, topology)
			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				require.Equal(t, constate.StateImportRequested, got.NextState)
				return
			}
			require.NoError(t, err)
			require.Equal(t, constate.StateImported, got.NextState)
		})
	}
}

// Helper functions

// testFixture holds common test dependencies
type testFixture struct {
	scheme     *runtime.Scheme
	translator crapi.Translator
}

// setupTestFixture creates a test fixture with common dependencies
func setupTestFixture(t *testing.T) *testFixture {
	fixture := &testFixture{
		scheme: createTestScheme(t),
	}

	tr, err := translatorFromEmbeddedCRD(fixture.scheme, "MongosTopology", "v1", "vpreview")
	require.NoError(t, err)
	fixture.translator = tr

	return fixture
}

// buildFakeClient creates a fake Kubernetes client with the given objects and optional interceptor
func (f *testFixture) buildFakeClient(topology *akov2generated.MongosTopology, kubeObjects []client.Object, funcs *interceptor.Funcs) client.Client {
	allObjects := kubeObjects
	clientBuilder := fake.NewClientBuilder().WithScheme(f.scheme)

	if funcs != nil {
		clientBuilder = clientBuilder.WithInterceptorFuncs(*funcs)
	}

	if topology != nil {
		allObjects = append([]client.Object{topology}, kubeObjects...)
		clientBuilder = clientBuilder.WithObjects(allObjects...).WithStatusSubresource(topology)
	} else {
		clientBuilder = clientBuilder.WithObjects(allObjects...)
	}

	return clientBuilder.Build()
}

// buildHandler creates a handler with the given dependencies
func (f *testFixture) buildHandler(fakeClient client.Client, atlasClient *preview.APIClient, deletionProtection bool) *mongostopology.Handlervpreview {
	return mongostopology.NewHandlervpreview(fakeClient, atlasClient, f.translator, deletionProtection)
}

// buildAtlasClient creates an Atlas API client with the given mock API
func buildAtlasClient(clustersAPI *previewmocks.ClustersAPI) *preview.APIClient {
	return &preview.APIClient{
		ClustersAPI: clustersAPI,
	}
}

func defaultTestTopology(name, namespace string) *akov2generated.MongosTopology {
	return &akov2generated.MongosTopology{
		Name:      name,
		Namespace: namespace,
		Spec: akov2generated.MongosTopologySpec{
			Vpreview: &akov2generated.Vpreview{
				GroupId:     testGroupID,
				Entry: &akov2generated.VpreviewEntry{
					ClusterName:  new(name),
					InstanceSize: new("M30"),
				},
			},
		},
	}
}

func activeTestTopology() *preview.MongosTopologyResponse {
	return &preview.MongosTopologyResponse{
		ClusterName: new(testClusterName),
		Status:      new("ACTIVE"),
	}
}

func withStatus(topology *akov2generated.MongosTopology) *akov2generated.MongosTopology {
	topology.Status = akov2generated.MongosTopologyStatus{
		Vpreview: &akov2generated.MongosTopologyStatusVpreview{},
	}
	return topology
}

func withResourcePolicyKeep(topology *akov2generated.MongosTopology) *akov2generated.MongosTopology {
	if topology.Annotations == nil {
		topology.Annotations = make(map[string]string)
	}
	topology.Annotations["mongodb.com/atlas-resource-policy"] = "keep"
	return topology
}

func reenqueueResult(state constate.ResourceState, msg string) constate.Result {
	return constate.Result{
		RequeueAfter: constate.DefaultRequeueTime,
		NextState:    state,
		StateMsg:     msg,
	}
}

func nextStateResult(nextState constate.ResourceState, msg string) constate.Result {
	return constate.Result{
		NextState: nextState,
		StateMsg:  msg,
	}
}

func assertError(t *testing.T, err error, wantErr string) {
	t.Helper()
	if wantErr == "" {
		require.NoError(t, err)
		return
	}
	require.Error(t, err)
	assert.Contains(t, err.Error(), wantErr)
}

// loadExperimentalCRD loads the MongosTopology CRD from the CRDs embedded in the
// operator binary, the same source the reconciler uses.
func loadExperimentalCRD(kind string) (*apiextensionsv1.CustomResourceDefinition, error) {
	return crds.EmbeddedCRD(kind)
}

func translatorFromEmbeddedCRD(scheme *runtime.Scheme, kind, apiVersion, majorVersion string) (crapi.Translator, error) {
	crd, err := loadExperimentalCRD(kind)
	if err != nil {
		return nil, err
	}

	tr, err := crapi.NewTranslator(scheme, crd, apiVersion, majorVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to get translator for %s: %w", kind, err)
	}
	return tr, nil
}

func createTestScheme(t *testing.T) *runtime.Scheme {
	scheme := runtime.NewScheme()
	require.NoError(t, akov2generated.AddToScheme(scheme))
	return scheme
}

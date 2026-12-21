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
	"github.com/crd2go/crd2go/k8s"
	preview "github.com/mongodb/atlas-sdk-go/admin"
	previewmocks "github.com/mongodb/atlas-sdk-go/mockadmin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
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

func TestClusterNameAdmission(t *testing.T) {
	crd, err := crds.EmbeddedCRD("MongosTopology")
	require.NoError(t, err)
	data, err := yaml.Marshal(crd)
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "mongostopology.yaml")
	require.NoError(t, os.WriteFile(path, data, 0600))
	validate, err := cel.VersionValidatorFromFile(t, path, "v1")
	require.NoError(t, err)
	version := crd.Spec.Versions[0].Schema.OpenAPIV3Schema.Properties["spec"].Properties["vpreview"]
	require.Equal(t, new(int64(1)), version.Properties["entry"].Properties["clusterName"].MinLength)

	spec := map[string]any{"groupRef": map[string]any{"name": testGroupName}}
	object := map[string]any{"spec": map[string]any{"vpreview": spec}}
	require.ErrorContains(t, validate(object, nil).ToAggregate(), "spec.vpreview.entry.clusterName is required")
	spec["entry"] = map[string]any{}
	require.ErrorContains(t, validate(object, nil).ToAggregate(), "spec.vpreview.entry.clusterName is required")
	spec["entry"] = map[string]any{"clusterName": testClusterName}
	require.Empty(t, validate(object, nil))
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
			kubeObjects: []client.Object{
				defaultTestGroup(testGroupName, testNamespace, nil),
			},
			atlasCreateTopologyFunc: func() (*preview.MongosTopologyResponse, *http.Response, error) {
				return activeTestTopology(), nil, nil
			},
			want: reenqueueResult(constate.StateCreating, "Creating Mongos Topology."),
		},
		{
			title:          "adopt existing topology",
			mongosTopology: withStatus(setGroupRef(defaultTestTopology(testClusterName, testNamespace), testGroupName)),
			kubeObjects: []client.Object{
				defaultTestGroup(testGroupName, testNamespace, new(testGroupID)),
			},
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
			kubeObjects: []client.Object{
				defaultTestGroup(testGroupName, testNamespace, nil),
			},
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
			kubeObjects: []client.Object{
				defaultTestGroup(testGroupName, testNamespace, new(testGroupID)),
			},
			atlasCreateTopologyFunc: func() (*preview.MongosTopologyResponse, *http.Response, error) {
				return nil, nil, fmt.Errorf("atlas API error: topology creation failed")
			},
			want:    constate.Result{NextState: constate.StateInitial},
			wantErr: "failed to create mongos topology",
		},
		{
			title:          "missing group",
			mongosTopology: setGroupRef(defaultTestTopology(testClusterName, testNamespace), "not-found"),
			want:           constate.Result{NextState: constate.StateInitial},
			wantErr:        "failed to get dependencies: failed to get Group",
		},
	} {
		t.Run(tc.title, func(t *testing.T) {
			fakeClient := fixture.buildFakeClient(tc.mongosTopology, tc.kubeObjects, tc.interceptorFuncs)

			clustersAPI := previewmocks.NewClustersAPI(t)
			if tc.atlasCreateTopologyFunc != nil {
				topology, rsp, err := tc.atlasCreateTopologyFunc()
				req := preview.CreateGroupMongosTopologyApiRequest{ApiService: clustersAPI}
				clustersAPI.EXPECT().CreateGroupMongosTopologyWithParams(mock.Anything, mock.Anything).Return(req)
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
			mongosTopology:     withStatus(setGroupRef(defaultTestTopology(testClusterName, testNamespace), testGroupName)),
			deletionProtection: false,
			want:               reenqueueResult(constate.StateDeleting, "Deleting Mongos Topology."),
		},
		{
			title: "delete with keep annotation",
			mongosTopology: withResourcePolicyKeep(
				withStatus(setGroupRef(defaultTestTopology(testClusterName, testNamespace), testGroupName)),
			),
			deletionProtection: false,
			want:               nextStateResult(constate.StateDeleted, "Mongos Topology released."),
		},
		{
			title:              "delete with deletion protection enabled",
			mongosTopology:     withStatus(setGroupRef(defaultTestTopology(testClusterName, testNamespace), testGroupName)),
			deletionProtection: true,
			want:               nextStateResult(constate.StateDeleted, "Mongos Topology released."),
		},
		{
			title:              "delete unmanaged topology",
			mongosTopology:     setGroupRef(defaultTestTopology(testClusterName, testNamespace), testGroupName),
			deletionProtection: false,
			want:               nextStateResult(constate.StateDeleted, "Mongos Topology is unmanaged."),
		},
	} {
		t.Run(tc.title, func(t *testing.T) {
			fakeClient := fixture.buildFakeClient(tc.mongosTopology, []client.Object{
				defaultTestGroup(testGroupName, testNamespace, new(testGroupID)),
			}, nil)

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
			mongosTopology: withStatus(setGroupRef(defaultTestTopology(testClusterName, testNamespace), testGroupName)),
			atlasDeleteTopologyFunc: func() (*http.Response, error) {
				return nil, nil
			},
			want: nextStateResult(constate.StateDeleted, "Deleted."),
		},
		{
			title: "changed cluster reference prevents Atlas deletion",
			mongosTopology: func() *akov2generated.MongosTopology {
				topology := withStatus(setGroupRef(defaultTestTopology(testClusterName, testNamespace), testGroupName))
				topology.Spec.Vpreview.Entry.ClusterName = new("renamed-cluster")
				return topology
			}(),
			want:    constate.Result{NextState: constate.StateDeleting},
			wantErr: "clusterName cannot be modified after creation",
		},
		{
			title: "changed resolved project prevents Atlas deletion",
			mongosTopology: func() *akov2generated.MongosTopology {
				topology := withStatus(setGroupRef(defaultTestTopology(testClusterName, testNamespace), testGroupName))
				topology.Status.Vpreview.GroupId = new("32b6e34b3d91647abb20e7b8")
				return topology
			}(),
			want:    constate.Result{NextState: constate.StateDeleting},
			wantErr: "restore the Atlas project reference",
		},
		{
			title: "missing recorded project prevents Atlas deletion",
			mongosTopology: func() *akov2generated.MongosTopology {
				topology := withStatus(setGroupRef(defaultTestTopology(testClusterName, testNamespace), testGroupName))
				topology.Status.Vpreview.GroupId = nil
				return topology
			}(),
			want:    constate.Result{NextState: constate.StateDeleting},
			wantErr: "without a recorded Atlas project ID",
		},
		{
			title: "missing recorded cluster name prevents Atlas deletion",
			mongosTopology: func() *akov2generated.MongosTopology {
				topology := withStatus(setGroupRef(defaultTestTopology(testClusterName, testNamespace), testGroupName))
				topology.Status.Vpreview.ClusterName = nil
				return topology
			}(),
			want:    constate.Result{NextState: constate.StateDeleting},
			wantErr: "cannot delete mongos topology without a recorded clusterName",
		},
		{
			title:          "topology already gone from Atlas",
			mongosTopology: withStatus(setGroupRef(defaultTestTopology(testClusterName, testNamespace), testGroupName)),
			atlasDeleteTopologyFunc: func() (*http.Response, error) {
				apiErr := &preview.GenericOpenAPIError{}
				apiErr.SetModel(preview.ApiError{ErrorCode: "NOT_FOUND"})
				return nil, apiErr
			},
			want: nextStateResult(constate.StateDeleted, "Deleted."),
		},
		{
			title:          "cluster and staged topology already gone from Atlas",
			mongosTopology: withStatus(setGroupRef(defaultTestTopology(testClusterName, testNamespace), testGroupName)),
			atlasDeleteTopologyFunc: func() (*http.Response, error) {
				apiErr := &preview.GenericOpenAPIError{}
				apiErr.SetModel(preview.ApiError{ErrorCode: "CLUSTER_NOT_FOUND"})
				return nil, apiErr
			},
			want: nextStateResult(constate.StateDeleted, "Deleted."),
		},
		{
			title:          "transition in progress requeues",
			mongosTopology: withStatus(setGroupRef(defaultTestTopology(testClusterName, testNamespace), testGroupName)),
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
			fakeClient := fixture.buildFakeClient(tc.mongosTopology, []client.Object{
				defaultTestGroup(testGroupName, testNamespace, new(testGroupID)),
			}, nil)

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
	topology = withStatus(setGroupRef(topology, testGroupName))

	fakeClient := fixture.buildFakeClient(topology, []client.Object{
		defaultTestGroup(testGroupName, testNamespace, new(testGroupID)),
	}, nil)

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
		omitEntry  bool
		wantErr    string
	}{
		{name: "matching cluster name", annotation: testClusterName},
		{name: "mismatched cluster name", annotation: "another-cluster", wantErr: "must match"},
		{name: "missing entry", annotation: testClusterName, omitEntry: true, wantErr: "must match"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			topology := setGroupRef(defaultTestTopology(testClusterName, testNamespace), testGroupName)
			topology.Annotations = map[string]string{"mongodb.com/external-name": tc.annotation}
			if tc.omitEntry {
				topology.Spec.Vpreview.Entry = nil
			}
			kubeClient := fixture.buildFakeClient(topology, []client.Object{
				defaultTestGroup(testGroupName, testNamespace, new(testGroupID)),
			}, &interceptor.Funcs{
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
			stored := &akov2generated.MongosTopology{}
			require.NoError(t, kubeClient.Get(ctx, client.ObjectKeyFromObject(topology), stored))
			require.NotNil(t, stored.Status.Vpreview)
			require.Equal(t, new(testGroupID), stored.Status.Vpreview.GroupId)
		})
	}
}

func TestValidateImmutableFields(t *testing.T) {
	fixture := setupTestFixture(t)

	renamed := withStatus(setGroupRef(defaultTestTopology(testClusterName, testNamespace), testGroupName))
	renamed.Status.Vpreview.ClusterName = new(testClusterName)
	*renamed.Spec.Vpreview.Entry.ClusterName = "renamed-cluster"
	fakeClient := fixture.buildFakeClient(renamed, []client.Object{
		defaultTestGroup(testGroupName, testNamespace, new(testGroupID)),
	}, nil)

	clustersAPI := previewmocks.NewClustersAPI(t)
	handler := fixture.buildHandler(fakeClient, buildAtlasClient(clustersAPI), false)

	got, err := handler.HandleCreated(context.Background(), renamed)
	require.ErrorContains(t, err, "clusterName cannot be modified after creation")
	require.Equal(t, constate.Result{NextState: constate.StateCreated}, got)
}

func TestHandleCreatedRejectsChangedProject(t *testing.T) {
	fixture := setupTestFixture(t)
	topology := withStatus(setGroupRef(defaultTestTopology(testClusterName, testNamespace), testGroupName))
	topology.Annotations = map[string]string{constate.AnnotationStateTracker: constate.ComputeStateTracker(topology)}
	kubeClient := fixture.buildFakeClient(topology, []client.Object{
		defaultTestGroup(testGroupName, testNamespace, new("32b6e34b3d91647abb20e7b8")),
	}, nil)
	handler := fixture.buildHandler(kubeClient, buildAtlasClient(previewmocks.NewClustersAPI(t)), false)

	got, err := handler.HandleCreated(context.Background(), topology)
	require.ErrorContains(t, err, "restore the Atlas project reference")
	require.Equal(t, constate.StateCreated, got.NextState)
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
				Entry: &akov2generated.VpreviewEntry{
					ClusterName:  new(name),
					InstanceSize: new("M30"),
				},
			},
		},
	}
}

func defaultTestGroup(name, namespace string, id *string) *akov2generated.Group {
	return &akov2generated.Group{
		Kind:       "Group",
		APIVersion: "atlas.generated.mongodb.com/v1",
		Name:       name,
		Namespace:  namespace,
		Status: akov2generated.GroupStatus{
			V20250312: &akov2generated.GroupStatusV20250312{
				Id: id,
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

func setGroupRef(topology *akov2generated.MongosTopology, groupRef string) *akov2generated.MongosTopology {
	topology.Spec.Vpreview.GroupRef = &k8s.LocalReference{Name: groupRef}
	return topology
}

func withStatus(topology *akov2generated.MongosTopology) *akov2generated.MongosTopology {
	topology.Status = akov2generated.MongosTopologyStatus{
		Vpreview: &akov2generated.MongosTopologyStatusVpreview{
			ClusterName: new(testClusterName),
			GroupId:     new(testGroupID),
		},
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
	require.NoError(t, corev1.AddToScheme(scheme))
	return scheme
}

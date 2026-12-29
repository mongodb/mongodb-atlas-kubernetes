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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest"
	corev1 "k8s.io/api/core/v1"
	k8serrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/mongodb/mongodb-atlas-kubernetes/v2/api"
	akov2 "github.com/mongodb/mongodb-atlas-kubernetes/v2/api/v1"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/api/v1/common"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/api/v1/status"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/atlas"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/customresource"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/workflow"
	atlasmock "github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/mocks/atlas"
	akomock "github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/mocks/translation"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/translation/mongostopology"
)

const (
	testProjectID   = "project-id"
	testClusterName = "cluster0"
)

var errTestFail = errors.New("failure")

func testSpec() akov2.AtlasMongosTopologySpec {
	return akov2.AtlasMongosTopologySpec{
		ClusterName:  testClusterName,
		InstanceSize: "M30",
		RegionPlacements: []akov2.MongosRegionPlacement{
			{ProviderName: "AWS", RegionName: "US_EAST_1", NodeCount: 2},
		},
	}
}

func TestReconcileUsesLegacyProjectCredentials(t *testing.T) {
	topology := &akov2.AtlasMongosTopology{Name: "topology", Namespace: "release", Spec: testSpec()}
	topology.Spec.ProjectRef = &common.ResourceRefNamespaced{Name: "project"}
	project := akov2.NewProject("release", "project", "atlas-project")
	project.Spec.ConnectionSecret = &common.ResourceRefNamespaced{Name: "atlas-key", Namespace: "operator"}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "atlas-key", Namespace: "operator"},
		Data: map[string][]byte{
			"orgId":         []byte("test-org"),
			"publicApiKey":  []byte("test-public"),
			"privateApiKey": []byte("test-private"),
		},
	}
	kubeClient := testK8sClient(t, topology, project, secret)
	r := testReconciler(kubeClient, zaptest.NewLogger(t).Sugar())
	r.AtlasProvider = &atlasmock.TestProvider{
		IsSupportedFunc: func() bool { return true },
		SdkClientSetFunc: func(_ context.Context, credentials *atlas.Credentials, _ *zap.SugaredLogger) (*atlas.ClientSet, error) {
			assert.Equal(t, &atlas.APIKeys{PublicKey: "test-public", PrivateKey: "test-private"}, credentials.APIKeys)
			return nil, errTestFail
		},
	}

	_, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(topology)})
	require.ErrorIs(t, err, errTestFail)
}

func atlasTopology(atlasStatus string, nodeCount int) *mongostopology.MongosTopology {
	placements := []akov2.MongosRegionPlacement{
		{ProviderName: "AWS", RegionName: "US_EAST_1", NodeCount: nodeCount},
	}
	return &mongostopology.MongosTopology{
		ClusterName:               testClusterName,
		InstanceSize:              "M30",
		RegionPlacements:          placements,
		Status:                    atlasStatus,
		EffectiveInstanceSize:     "M30",
		EffectiveRegionPlacements: placements,
	}
}

func TestHandle(t *testing.T) {
	deletionTime := metav1.Now()
	keepAnnotation := map[string]string{customresource.ResourcePolicyAnnotation: customresource.ResourcePolicyKeep}
	readyCondition := api.TrueCondition(api.MongosTopologyReady).
		WithMessageRegexp(fmt.Sprintf("Mongos topology for cluster %s is ready", testClusterName))
	pending := func(msg string) []api.Condition {
		return []api.Condition{
			api.FalseCondition(api.ReadyType),
			api.FalseCondition(api.MongosTopologyReady).
				WithReason(string(workflow.MongosTopologyPending)).
				WithMessageRegexp(msg),
		}
	}

	for _, tc := range []struct {
		title          string
		annotations    map[string]string
		unmanaged      bool
		projectID      string
		deleted        bool
		service        func(*akomock.MongosTopologyServiceMock)
		wantResult     ctrl.Result
		wantErr        string
		wantFinalizers []string
		wantConditions []api.Condition
		wantStatus     string
		wantProjectID  string
	}{
		{
			title:     "creates the topology when Atlas has none",
			unmanaged: true,
			service: func(s *akomock.MongosTopologyServiceMock) {
				s.EXPECT().Get(mock.Anything, testProjectID, testClusterName).Return(nil, mongostopology.ErrNotFound)
				s.EXPECT().Create(mock.Anything, testProjectID, mock.Anything).Return(atlasTopology("CREATING", 2), nil)
			},
			wantResult:     ctrl.Result{RequeueAfter: workflow.DefaultRetry},
			wantFinalizers: []string{customresource.FinalizerLabel},
			wantConditions: pending("Atlas is creating the mongos topology"),
		},
		{
			title: "reports a create failure",
			service: func(s *akomock.MongosTopologyServiceMock) {
				s.EXPECT().Get(mock.Anything, testProjectID, testClusterName).Return(nil, mongostopology.ErrNotFound)
				s.EXPECT().Create(mock.Anything, testProjectID, mock.Anything).Return(nil, errTestFail)
			},
			wantErr:        "failed to create mongos topology: failure",
			wantFinalizers: []string{customresource.FinalizerLabel},
			wantConditions: []api.Condition{
				api.FalseCondition(api.ReadyType).
					WithReason(string(workflow.MongosTopologyNotConfigured)).
					WithMessageRegexp("failed to create mongos topology: failure"),
			},
		},
		{
			title: "reports a get failure without creating",
			service: func(s *akomock.MongosTopologyServiceMock) {
				s.EXPECT().Get(mock.Anything, testProjectID, testClusterName).Return(nil, errTestFail)
			},
			wantErr:        "failed to get mongos topology: failure",
			wantFinalizers: []string{customresource.FinalizerLabel},
			wantConditions: []api.Condition{
				api.FalseCondition(api.ReadyType).
					WithReason(string(workflow.MongosTopologyNotConfigured)).
					WithMessageRegexp("failed to get mongos topology: failure"),
			},
		},
		{
			title: "waits while Atlas applies a change",
			service: func(s *akomock.MongosTopologyServiceMock) {
				s.EXPECT().Get(mock.Anything, testProjectID, testClusterName).Return(atlasTopology("UPDATING", 3), nil)
			},
			wantResult:     ctrl.Result{RequeueAfter: workflow.DefaultRetry},
			wantFinalizers: []string{customresource.FinalizerLabel},
			wantConditions: pending("Mongos topology is UPDATING"),
			wantStatus:     "UPDATING",
		},
		{
			title: "is ready when Atlas matches the spec",
			service: func(s *akomock.MongosTopologyServiceMock) {
				s.EXPECT().Get(mock.Anything, testProjectID, testClusterName).Return(atlasTopology(mongostopology.StatusActive, 2), nil)
			},
			wantResult:     ctrl.Result{},
			wantFinalizers: []string{customresource.FinalizerLabel},
			wantConditions: []api.Condition{readyCondition, api.TrueCondition(api.ReadyType)},
			wantStatus:     mongostopology.StatusActive,
		},
		{
			title:     "adopts an existing topology without an annotation",
			unmanaged: true,
			service: func(s *akomock.MongosTopologyServiceMock) {
				s.EXPECT().Get(mock.Anything, testProjectID, testClusterName).Return(atlasTopology(mongostopology.StatusActive, 2), nil)
			},
			wantFinalizers: []string{customresource.FinalizerLabel},
			wantConditions: []api.Condition{readyCondition, api.TrueCondition(api.ReadyType)},
			wantStatus:     mongostopology.StatusActive,
			wantProjectID:  testProjectID,
		},
		{
			title: "stays pending while the topology waits for its cluster",
			service: func(s *akomock.MongosTopologyServiceMock) {
				s.EXPECT().Get(mock.Anything, testProjectID, testClusterName).Return(atlasTopology("PENDING_CLUSTER_CREATION", 2), nil)
			},
			wantResult:     ctrl.Result{RequeueAfter: workflow.DefaultRetry},
			wantFinalizers: []string{customresource.FinalizerLabel},
			wantConditions: pending("Mongos topology is staged until cluster cluster0 is created"),
			wantStatus:     "PENDING_CLUSTER_CREATION",
		},
		{
			title: "updates Atlas when the spec drifts",
			service: func(s *akomock.MongosTopologyServiceMock) {
				s.EXPECT().Get(mock.Anything, testProjectID, testClusterName).Return(atlasTopology(mongostopology.StatusActive, 3), nil)
				s.EXPECT().Update(mock.Anything, testProjectID, mock.MatchedBy(func(desired *mongostopology.MongosTopology) bool {
					return desired.RegionPlacements[0].NodeCount == 2
				})).Return(atlasTopology("UPDATING", 2), nil)
			},
			wantResult:     ctrl.Result{RequeueAfter: workflow.DefaultRetry},
			wantFinalizers: []string{customresource.FinalizerLabel},
			wantConditions: pending("Atlas is updating the mongos topology"),
			wantStatus:     "UPDATING",
		},
		{
			title: "requeues when Atlas rejects an update during a transition",
			service: func(s *akomock.MongosTopologyServiceMock) {
				s.EXPECT().Get(mock.Anything, testProjectID, testClusterName).Return(atlasTopology(mongostopology.StatusActive, 3), nil)
				s.EXPECT().Update(mock.Anything, testProjectID, mock.Anything).Return(nil, mongostopology.ErrTransitionInProgress)
			},
			wantResult:     ctrl.Result{RequeueAfter: workflow.DefaultRetry},
			wantFinalizers: []string{customresource.FinalizerLabel},
			wantConditions: pending("Waiting for the previous mongos topology transition to finish"),
		},
		{
			title:   "deletes the topology when deletion protection is off",
			deleted: true,
			service: func(s *akomock.MongosTopologyServiceMock) {
				s.EXPECT().Get(mock.Anything, testProjectID, testClusterName).Return(atlasTopology(mongostopology.StatusActive, 2), nil)
				s.EXPECT().Delete(mock.Anything, testProjectID, testClusterName).Return(nil)
			},
			wantResult: ctrl.Result{},
		},
		{
			title:       "keeps the topology in Atlas with the keep policy",
			annotations: keepAnnotation,
			deleted:     true,
			wantResult:  ctrl.Result{},
		},
		{
			title:     "releases an unmanaged resource without deleting in Atlas",
			deleted:   true,
			unmanaged: true,
		},
		{
			title:          "rejects deletion after the reference resolves to a different project",
			deleted:        true,
			projectID:      "other-project",
			wantFinalizers: []string{customresource.FinalizerLabel},
			wantErr:        "project reference resolves to other-project, expected project-id",
			wantConditions: []api.Condition{api.FalseCondition(api.ReadyType).
				WithReason(string(workflow.MongosTopologyNotConfigured)).
				WithMessageRegexp("project reference resolves to other-project, expected project-id")},
		},
		{
			title:   "releases the resource when Atlas has no topology",
			deleted: true,
			service: func(s *akomock.MongosTopologyServiceMock) {
				s.EXPECT().Get(mock.Anything, testProjectID, testClusterName).Return(nil, mongostopology.ErrNotFound)
			},
			wantResult: ctrl.Result{},
		},
		{
			title:   "requeues a delete rejected during a transition",
			deleted: true,
			service: func(s *akomock.MongosTopologyServiceMock) {
				s.EXPECT().Get(mock.Anything, testProjectID, testClusterName).Return(atlasTopology("UPDATING", 2), nil)
				s.EXPECT().Delete(mock.Anything, testProjectID, testClusterName).Return(mongostopology.ErrTransitionInProgress)
			},
			wantResult:     ctrl.Result{RequeueAfter: workflow.DefaultRetry},
			wantFinalizers: []string{customresource.FinalizerLabel},
			wantConditions: pending("Waiting for the mongos topology transition to finish before deleting"),
		},
	} {
		t.Run(tc.title, func(t *testing.T) {
			mongosTopology := &akov2.AtlasMongosTopology{
				Name:        "topology",
				Namespace:   "default",
				Annotations: tc.annotations,
				Spec:        testSpec(),
			}
			if !tc.unmanaged || tc.deleted {
				mongosTopology.Finalizers = []string{customresource.FinalizerLabel}
			}
			if tc.deleted {
				mongosTopology.DeletionTimestamp = &deletionTime
			}
			if !tc.unmanaged {
				mongosTopology.Status.ProjectID = testProjectID
			}
			k8sClient := testK8sClient(t, mongosTopology)
			service := akomock.NewMongosTopologyServiceMock(t)
			if tc.service != nil {
				tc.service(service)
			}
			projectID := tc.projectID
			if projectID == "" {
				projectID = testProjectID
			}
			ctx := context.Background()
			logger := zaptest.NewLogger(t).Sugar()
			workflowCtx := workflow.NewContext(logger, nil, ctx, mongosTopology)
			r := testReconciler(k8sClient, logger)

			result, err := r.handle(workflowCtx, &reconcileRequest{
				projectID:      projectID,
				mongosTopology: mongosTopology,
				service:        service,
			})

			if tc.wantErr != "" {
				assert.EqualError(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tc.wantResult, result)
			stored := getMongosTopology(t, ctx, k8sClient, client.ObjectKeyFromObject(mongosTopology))
			assert.Equal(t, tc.wantFinalizers, stored.GetFinalizers())
			assert.Equal(t, cleanConditions(tc.wantConditions), cleanConditions(workflowCtx.Conditions()))
			observed := appliedStatus(workflowCtx)
			assert.Equal(t, tc.wantStatus, observed.Status)
			if tc.wantProjectID != "" {
				assert.Equal(t, tc.wantProjectID, observed.ProjectID)
			}
		})
	}
}

func TestCreatePersistsFinalizerBeforeCallingAtlas(t *testing.T) {
	for _, tc := range []struct {
		name         string
		interceptors interceptor.Funcs
		wantError    string
	}{
		{name: "success"},
		{
			name: "finalizer patch fails",
			interceptors: interceptor.Funcs{
				Patch: func(context.Context, client.WithWatch, client.Object, client.Patch, ...client.PatchOption) error {
					return errTestFail
				},
			},
			wantError: "failure",
		},
		{
			name: "ownership status patch fails",
			interceptors: interceptor.Funcs{
				SubResourcePatch: func(context.Context, client.Client, string, client.Object, client.Patch, ...client.SubResourcePatchOption) error {
					return errTestFail
				},
			},
			wantError: "failed to save created mongos topology status: failure",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			topology := &akov2.AtlasMongosTopology{Name: "topology", Namespace: "default", Spec: testSpec()}
			kubeClient := testK8sClient(t, topology)
			r := testReconciler(interceptor.NewClient(kubeClient, tc.interceptors), zaptest.NewLogger(t).Sugar())
			service := akomock.NewMongosTopologyServiceMock(t)
			key := client.ObjectKeyFromObject(topology)
			if tc.interceptors.Patch == nil {
				service.EXPECT().Create(mock.Anything, testProjectID, mock.Anything).
					Run(func(ctx context.Context, _ string, _ *mongostopology.MongosTopology) {
						stored := getMongosTopology(t, ctx, kubeClient, key)
						require.Contains(t, stored.Finalizers, customresource.FinalizerLabel)
					}).Return(atlasTopology("CREATING", 2), nil).Once()
			}

			workflowCtx := workflow.NewContext(r.Log, nil, t.Context(), topology)
			result, err := r.create(workflowCtx, &reconcileRequest{projectID: testProjectID, mongosTopology: topology, service: service})
			stored := getMongosTopology(t, t.Context(), kubeClient, key)
			if tc.wantError != "" {
				require.ErrorIs(t, err, errTestFail)
				require.EqualError(t, err, tc.wantError)
				assert.Empty(t, stored.Status.ProjectID)
				if tc.interceptors.Patch == nil {
					assert.Contains(t, stored.Finalizers, customresource.FinalizerLabel)
				}
				return
			}
			require.NoError(t, err)
			assert.Equal(t, workflow.DefaultRetry, result.RequeueAfter)
			assert.Equal(t, testProjectID, stored.Status.ProjectID)
			assert.Equal(t, "CREATING", stored.Status.Status)
			require.Len(t, stored.Status.Conditions, 2)
			assert.ElementsMatch(t, []api.ConditionType{api.ReadyType, api.MongosTopologyReady},
				[]api.ConditionType{stored.Status.Conditions[0].Type, stored.Status.Conditions[1].Type})
		})
	}
}

func testK8sClient(t *testing.T, objects ...client.Object) client.WithWatch {
	testScheme := runtime.NewScheme()
	require.NoError(t, akov2.AddToScheme(testScheme))
	require.NoError(t, corev1.AddToScheme(testScheme))
	return fake.NewClientBuilder().
		WithScheme(testScheme).
		WithObjects(objects...).
		WithStatusSubresource(objects...).
		Build()
}

func testReconciler(k8sClient client.Client, logger *zap.SugaredLogger) *AtlasMongosTopologyReconciler {
	return &AtlasMongosTopologyReconciler{
		Client:        k8sClient,
		Log:           logger,
		EventRecorder: record.NewFakeRecorder(10),
	}
}

func getMongosTopology(t *testing.T, ctx context.Context, k8sClient client.Client, key client.ObjectKey) *akov2.AtlasMongosTopology {
	mongosTopology := &akov2.AtlasMongosTopology{}
	if err := k8sClient.Get(ctx, key, mongosTopology); err != nil {
		require.True(t, k8serrors.IsNotFound(err), "unexpected error: %v", err)
		return &akov2.AtlasMongosTopology{}
	}
	return mongosTopology
}

func appliedStatus(workflowCtx *workflow.Context) status.AtlasMongosTopologyStatus {
	topologyStatus := status.AtlasMongosTopologyStatus{}
	for _, option := range workflowCtx.StatusOptions() {
		option.(status.AtlasMongosTopologyStatusOption)(&topologyStatus)
	}
	return topologyStatus
}

func cleanConditions(inputs []api.Condition) []api.Condition {
	outputs := make([]api.Condition, 0, len(inputs))
	for _, condition := range inputs {
		clean := condition
		clean.LastTransitionTime = metav1.Time{}
		outputs = append(outputs, clean)
	}
	return outputs
}

// Copyright 2025 MongoDB Inc
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package e2e2_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	preview "github.com/mongodb/atlas-sdk-go/admin"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.mongodb.org/atlas-sdk/v20261209001/admin"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/mongodb/mongodb-atlas-kubernetes/v2/api"
	akov2 "github.com/mongodb/mongodb-atlas-kubernetes/v2/api/v1"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/api/v1/common"
	atlasctrl "github.com/mongodb/mongodb-atlas-kubernetes/v2/internal/controller/atlas"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/test/helper/control"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/test/helper/e2e2/kube"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/test/helper/e2e2/operator"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/test/helper/e2e2/resources"
)

const (
	AtlasMongosTopologyCRDName = "atlasmongostopologies.atlas.mongodb.com"
	atlasDeploymentCRDName     = "atlasdeployments.atlas.mongodb.com"

	// The sequential setup, spec, and cleanup waits leave time under the 120-minute suite limit.
	mongosProjectTimeout          = 5 * time.Minute
	mongosTopologyCreateTimeout   = 5 * time.Minute
	mongosTopologyUpdateTimeout   = 20 * time.Minute
	mongosTopologyDeleteTimeout   = 10 * time.Minute
	mongosClusterCreateTimeout    = 40 * time.Minute
	mongosClusterDeleteTimeout    = 20 * time.Minute
	mongosTopologyPollingInterval = 30 * time.Second
)

var _ = Describe("Atlas Mongos Topology", Ordered, Label("atlasmongostopology"), func() {
	var ako operator.Operator
	var kubeClient client.Client
	var atlasClient *preview.APIClient
	var clusterClient *admin.APIClient

	var testNamespace *corev1.Namespace
	var atlasProject *akov2.AtlasProject
	var deployment *akov2.AtlasDeployment
	var mongosTopology *akov2.AtlasMongosTopology
	var groupID string
	var ctx = suiteCtx

	projectName := fmt.Sprintf("mongos-topology-project-%s", rand.String(6))
	clusterName := fmt.Sprintf("mongos-topology-cluster-%s", rand.String(6))
	regionName := "US_EAST_1"

	deleteResource := func(resource client.Object, timeout time.Duration) {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		Expect(client.IgnoreNotFound(kubeClient.Delete(cleanupCtx, resource))).To(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(resources.CheckResourceDeleted(cleanupCtx, kubeClient, resource)).To(Succeed())
		}).WithContext(cleanupCtx).WithTimeout(timeout).WithPolling(mongosTopologyPollingInterval).Should(Succeed())
	}

	_ = BeforeAll(func() {
		By("Should start the operator", func() {
			ako = runTestAKO(DefaultGlobalCredentials, control.MustEnvVar("OPERATOR_NAMESPACE"), false)
			// Finalizers need the operator to keep running after the suite is interrupted.
			ako.Start(context.Background(), GinkgoT())

			DeferCleanup(func() {
				if ako != nil {
					ako.Stop(GinkgoT())
				}
			})
		})

		By("Should create a kubernetes client", func() {
			testClient, err := kube.NewTestClient()
			Expect(err).To(Succeed())
			kubeClient = testClient
			Expect(kube.AssertCRDNames(ctx, kubeClient, AtlasProjectCRDName, atlasDeploymentCRDName, AtlasMongosTopologyCRDName)).To(Succeed())
		})

		By("Should create the Atlas clients", func() {
			atlasClient, clusterClient = newMongosTestAtlasClients()
		})

		By("Should create namespace and copy credentials", func() {
			Expect(ako.Running()).To(BeTrue(), "Operator must be running")

			testNamespace = &corev1.Namespace{
				Name: fmt.Sprintf("mongos-topology-ns-%s", rand.String(6))}
			Expect(kubeClient.Create(ctx, testNamespace)).To(Succeed())
			DeferCleanup(deleteResource, testNamespace, time.Minute)
			Expect(resources.CopyCredentialsToNamespace(
				ctx,
				kubeClient,
				DefaultGlobalCredentials,
				control.MustEnvVar("OPERATOR_NAMESPACE"),
				testNamespace.Name, GinkGoFieldOwner),
			).To(Succeed())
		})

		By("Should create an Atlas Project", func() {
			atlasProject = &akov2.AtlasProject{
				Name:      "mongos-topology-project",
				Namespace: testNamespace.Name,
				Spec: akov2.AtlasProjectSpec{
					Name: projectName,
				},
			}
			Expect(kubeClient.Create(ctx, atlasProject)).To(Succeed())
			DeferCleanup(deleteResource, atlasProject, mongosProjectTimeout)

			Eventually(func(g Gomega) {
				project := &akov2.AtlasProject{}
				g.Expect(kubeClient.Get(ctx, client.ObjectKeyFromObject(atlasProject), project)).To(Succeed())
				g.Expect(isReady(project.Status.Conditions)).To(BeTrue())
			}).WithContext(ctx).WithTimeout(mongosProjectTimeout).WithPolling(10 * time.Second).Should(Succeed())

			Expect(kubeClient.Get(ctx, client.ObjectKeyFromObject(atlasProject), atlasProject)).To(Succeed())
			Expect(atlasProject.Status.ID).NotTo(BeEmpty())
			groupID = atlasProject.Status.ID
		})
	})

	// getTopologyStatus reads the latest status.status of the CR.
	getTopologyStatus := func(g Gomega) string {
		topology := &akov2.AtlasMongosTopology{}
		g.Expect(kubeClient.Get(ctx, client.ObjectKeyFromObject(mongosTopology), topology)).To(Succeed())
		return topology.Status.Status
	}

	// getAtlasTopology reads the mongos topology from the Atlas API.
	getAtlasTopology := func(g Gomega) *preview.MongosTopologyResponse {
		topology, _, err := atlasClient.ClustersAPI.GetGroupMongosTopology(ctx, groupID, clusterName).Execute()
		g.Expect(err).NotTo(HaveOccurred())
		return topology
	}

	nodeCountInAtlas := func(g Gomega) int {
		topology := getAtlasTopology(g)
		placements := topology.GetRegionPlacements()
		g.Expect(placements).NotTo(BeEmpty())
		return placements[0].GetNodeCount()
	}

	It("Manages the dedicated mongos tier of a sharded cluster end to end", func() {
		// Register cluster cleanup first so the topology is deleted while its cluster still exists.
		DeferCleanup(func() {
			if deployment == nil {
				return
			}
			cleanupCtx, cancel := context.WithTimeout(context.Background(), mongosClusterDeleteTimeout)
			defer cancel()
			Expect(client.IgnoreNotFound(kubeClient.Delete(cleanupCtx, deployment))).To(Succeed())
			// Atlas accepts cluster deletion asynchronously. The project can only be deleted after the cluster is gone.
			Eventually(func(g Gomega) {
				g.Expect(resources.CheckResourceDeleted(cleanupCtx, kubeClient, deployment)).To(Succeed())
				_, response, err := clusterClient.ClustersAPI.GetCluster(cleanupCtx, groupID, clusterName).Execute()
				g.Expect(response).NotTo(BeNil(), "checking cluster deletion: %v", err)
				g.Expect(response.StatusCode).To(Equal(http.StatusNotFound), "waiting for Atlas to delete cluster %s: %v", clusterName, err)
				g.Expect(admin.IsErrorCode(err, "CLUSTER_NOT_FOUND")).To(BeTrue(), "expected cluster not found, got: %v", err)
			}).WithContext(cleanupCtx).WithTimeout(mongosClusterDeleteTimeout).WithPolling(mongosTopologyPollingInterval).Should(Succeed())
		})

		By("Creating the CR for a cluster that does not exist yet", func() {
			mongosTopology = &akov2.AtlasMongosTopology{
				Name:      "mongos-topology",
				Namespace: testNamespace.Name,
				Spec: akov2.AtlasMongosTopologySpec{
					ProjectDualReference: akov2.ProjectDualReference{
						ProjectRef: &common.ResourceRefNamespaced{Name: atlasProject.Name},
					},
					ClusterName:  clusterName,
					InstanceSize: "M30",
					RegionPlacements: []akov2.MongosRegionPlacement{{
						ProviderName: "AWS",
						RegionName:   regionName,
						NodeCount:    2,
					}},
				},
			}
			Expect(kubeClient.Create(ctx, mongosTopology)).To(Succeed())
			DeferCleanup(deleteResource, mongosTopology, mongosTopologyDeleteTimeout)
		})

		By("Checking the topology is staged with PENDING_CLUSTER_CREATION", func() {
			Eventually(getTopologyStatus).
				WithContext(ctx).
				WithTimeout(mongosTopologyCreateTimeout).
				WithPolling(mongosTopologyPollingInterval).
				Should(Equal("PENDING_CLUSTER_CREATION"))
		})

		By("Creating a sharded AtlasDeployment for the staged topology", func() {
			deployment = akov2.DefaultAWSDeployment(testNamespace.Name, atlasProject.Name).WithInstanceSize("M30")
			deployment.Spec.DeploymentSpec.Name = clusterName
			deployment.Spec.DeploymentSpec.ClusterType = "SHARDED"
			deployment.Spec.DeploymentSpec.ReplicationSpecs[0].NumShards = 2
			Expect(kubeClient.Create(ctx, deployment)).To(Succeed())
		})

		By("Waiting for the deployment to be Ready and the topology to be ACTIVE", func() {
			Eventually(func(g Gomega) {
				g.Expect(kubeClient.Get(ctx, client.ObjectKeyFromObject(deployment), deployment)).To(Succeed())
				g.Expect(isReady(deployment.Status.Conditions)).To(BeTrue(),
					"AtlasDeployment conditions: %+v", deployment.Status.Conditions)
				topology := &akov2.AtlasMongosTopology{}
				g.Expect(kubeClient.Get(ctx, client.ObjectKeyFromObject(mongosTopology), topology)).To(Succeed())
				g.Expect(topology.Status.Status).To(Equal("ACTIVE"))
				g.Expect(isReady(topology.Status.Conditions)).To(BeTrue())

				placements := getAtlasTopology(g).GetRegionPlacements()
				g.Expect(placements).To(HaveLen(1))
				g.Expect(placements[0].GetProviderName()).To(Equal("AWS"))
				g.Expect(placements[0].GetRegionName()).To(Equal(regionName))
				g.Expect(placements[0].GetNodeCount()).To(Equal(2))
			}).WithContext(ctx).
				WithTimeout(mongosClusterCreateTimeout).
				WithPolling(mongosTopologyPollingInterval).
				Should(Succeed())
		})

		By("Scaling the mongos node count up", func() {
			topology := &akov2.AtlasMongosTopology{}
			Expect(kubeClient.Get(ctx, client.ObjectKeyFromObject(mongosTopology), topology)).To(Succeed())
			topology.Spec.RegionPlacements[0].NodeCount = 3
			Expect(kubeClient.Update(ctx, topology)).To(Succeed())
		})

		By("Checking Atlas receives the new node count", func() {
			Eventually(func(g Gomega) {
				g.Expect(nodeCountInAtlas(g)).To(Equal(3))
				topology := &akov2.AtlasMongosTopology{}
				g.Expect(kubeClient.Get(ctx, client.ObjectKeyFromObject(mongosTopology), topology)).To(Succeed())
				g.Expect(topology.Status.Status).To(Equal("ACTIVE"))
				g.Expect(isReady(topology.Status.Conditions)).To(BeTrue())
				g.Expect(topology.Status.ObservedGeneration).To(Equal(topology.Generation))
			}).WithContext(ctx).
				WithTimeout(mongosTopologyUpdateTimeout).
				WithPolling(mongosTopologyPollingInterval).
				Should(Succeed())
		})

		By("Deleting the CR and checking the topology is removed from Atlas", func() {
			Expect(kubeClient.Delete(ctx, mongosTopology)).To(Succeed())
			Eventually(func(g Gomega) {
				g.Expect(resources.CheckResourceDeleted(ctx, kubeClient, mongosTopology)).To(Succeed())

				_, _, err := atlasClient.ClustersAPI.GetGroupMongosTopology(ctx, groupID, clusterName).Execute()
				g.Expect(preview.IsErrorCode(err, "MONGOS_TOPOLOGY_NOT_DEDICATED") ||
					preview.IsErrorCode(err, "RESOURCE_NOT_FOUND")).To(BeTrue(), "expected the topology to be gone, got: %v", err)
				cluster, _, err := clusterClient.ClustersAPI.GetCluster(ctx, groupID, clusterName).Execute()
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(cluster.GetName()).To(Equal(clusterName))
			}).WithContext(ctx).
				WithTimeout(mongosTopologyDeleteTimeout).
				WithPolling(mongosTopologyPollingInterval).
				Should(Succeed())
		})
	})
})

func isReady(conditions []api.Condition) bool {
	for _, condition := range conditions {
		if condition.Type == api.ReadyType {
			return condition.Status == corev1.ConditionTrue
		}
	}
	return false
}

// newMongosTestAtlasClients uses the same Atlas endpoint as runTestAKO for both API versions.
func newMongosTestAtlasClients() (*preview.APIClient, *admin.APIClient) {
	publicKey := os.Getenv("MCLI_PUBLIC_API_KEY")
	Expect(publicKey).NotTo(BeEmpty(), "MCLI_PUBLIC_API_KEY environment variable must be set")

	privateKey := os.Getenv("MCLI_PRIVATE_API_KEY")
	Expect(privateKey).NotTo(BeEmpty(), "MCLI_PRIVATE_API_KEY environment variable must be set")

	client, err := preview.NewClient(
		preview.UseBaseURL(defaultAtlasDomain),
		preview.UseDigestAuth(publicKey, privateKey),
	)
	Expect(err).ToNot(HaveOccurred())

	clusterClient, err := atlasctrl.NewClient(defaultAtlasDomain, publicKey, privateKey)
	Expect(err).ToNot(HaveOccurred())

	return client, clusterClient
}

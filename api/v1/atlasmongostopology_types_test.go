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

package v1

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/mongodb/mongodb-atlas-kubernetes/v2/api/v1/common"
	"github.com/mongodb/mongodb-atlas-kubernetes/v2/test/helper/cel"
)

func TestMongosTopologyCELChecks(t *testing.T) {
	topology := func(clusterName string) *AtlasMongosTopology {
		return &AtlasMongosTopology{
			Spec: AtlasMongosTopologySpec{
				ProjectDualReference: ProjectDualReference{
					ProjectRef: &common.ResourceRefNamespaced{Name: "some-project"},
				},
				ClusterName: clusterName,
			},
		}
	}

	for _, tc := range []struct {
		title          string
		old, obj       *AtlasMongosTopology
		expectedErrors []string
	}{
		{
			title: "cluster name can be set on creation",
			obj:   topology("cluster0"),
		},
		{
			title: "unchanged cluster name is accepted",
			old:   topology("cluster0"),
			obj:   topology("cluster0"),
		},
		{
			title:          "cluster name cannot change",
			old:            topology("cluster0"),
			obj:            topology("cluster1"),
			expectedErrors: []string{"spec.clusterName: Invalid value: \"cluster1\": clusterName cannot be modified after creation"},
		},
	} {
		t.Run(tc.title, func(t *testing.T) {
			unstructuredOldObject, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&tc.old)
			require.NoError(t, err)
			unstructuredObject, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&tc.obj)
			require.NoError(t, err)

			crdPath := "../../config/crd/bases/atlas.mongodb.com_atlasmongostopologies.yaml"
			validator, err := cel.VersionValidatorFromFile(t, crdPath, "v1")
			assert.NoError(t, err)
			errs := validator(unstructuredObject, unstructuredOldObject)

			require.Equal(t, tc.expectedErrors, cel.ErrorListAsStrings(errs))
		})
	}
}

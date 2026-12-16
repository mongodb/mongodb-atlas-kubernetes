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

package tags_test

import (
	"testing"

	"github.com/mongodb/mongodb-atlas-kubernetes/v2/test/helper/tags"
)

func TestTestTagsDefaultsAndExtra(t *testing.T) {
	tagValues := tags.TestTags(func(key, value *string) tags.Tag {
		return tags.Tag{Key: *key, Value: *value}
	}, tags.Tag{Key: "extra", Value: "value"})

	want := []tags.Tag{
		{Key: tags.OwnerTag, Value: tags.AKOTeam},
		{Key: tags.OwnerEmailTag, Value: tags.AKOEmail},
		{Key: tags.CostCenterTag, Value: tags.AKOCostCenter},
		{Key: tags.EnvironmentTag, Value: tags.AKOEnvTest},
		{Key: tags.MongoDBOwnerTag, Value: tags.AKOEmail},
		{Key: tags.MongoDBEnvTag, Value: tags.MongoDBEnvTest},
		{Key: "extra", Value: "value"},
	}
	if len(tagValues) != len(want) {
		t.Fatalf("got %d tags, want %d", len(tagValues), len(want))
	}
	for i := range want {
		if tagValues[i] != want[i] {
			t.Errorf("tag %d = %#v, want %#v", i, tagValues[i], want[i])
		}
	}
}

func TestTestTagsUseFreshPointers(t *testing.T) {
	var pointers []*string
	tags.TestTags(func(key, value *string) struct{} {
		pointers = append(pointers, key, value)
		return struct{}{}
	})
	seen := make(map[*string]bool)
	for _, pointer := range pointers {
		if seen[pointer] {
			t.Errorf("pointer %p is shared", pointer)
		}
		seen[pointer] = true
	}
}

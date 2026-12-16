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

package tags

const (
	OwnerTag       = "Owner"
	OwnerEmailTag  = "OwnerEmail"
	CostCenterTag  = "CostCenter"
	EnvironmentTag = "Environment"

	MongoDBOwnerTag = "mongodb-owner"
	MongoDBEnvTag   = "mongodb-env"

	AKOTeam        = "AKO Atlas Kubernetes Operator Team"
	AKOEmail       = "kubernetes-atlas-team@mongodb.com"
	AKOCostCenter  = "TBD - AKO or core team"
	AKOEnvTest     = "nonprod"
	MongoDBEnvTest = "test"
)

// Tag is a key/value pair used to tag test resources.
type Tag struct {
	Key, Value string
}

var defaultTags = [...]Tag{
	{Key: OwnerTag, Value: AKOTeam},
	{Key: OwnerEmailTag, Value: AKOEmail},
	{Key: CostCenterTag, Value: AKOCostCenter},
	{Key: EnvironmentTag, Value: AKOEnvTest},
	{Key: MongoDBOwnerTag, Value: AKOEmail},
	{Key: MongoDBEnvTag, Value: MongoDBEnvTest},
}

// TestTags returns fresh tags for tests, followed by any additional tags.
func TestTags[T any](convert func(key, value *string) T, extra ...Tag) []T {
	result := make([]T, 0, len(defaultTags)+len(extra))
	appendTag := func(tag Tag) {
		key, value := new(tag.Key), new(tag.Value)
		result = append(result, convert(key, value))
	}
	for _, tag := range defaultTags {
		appendTag(tag)
	}
	for _, tag := range extra {
		appendTag(tag)
	}
	return result
}

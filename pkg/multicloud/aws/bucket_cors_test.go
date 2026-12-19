// Copyright 2019 Yunion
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

package aws

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

func TestAwsApiInt32ToOutputNil(t *testing.T) {
	if got := AwsApiInt32ToOutput(nil); got != 0 {
		t.Fatalf("AwsApiInt32ToOutput(nil) = %d, want 0", got)
	}
	v := int32(3000)
	if got := AwsApiInt32ToOutput(&v); got != 3000 {
		t.Fatalf("AwsApiInt32ToOutput(&3000) = %d, want 3000", got)
	}
}

func TestAwsCORSRulesToCloudNilMaxAgeSeconds(t *testing.T) {
	maxAge := int32(120)
	rules := []types.CORSRule{
		{
			AllowedOrigins: []string{"*"},
			AllowedMethods: []string{"GET"},
			AllowedHeaders: []string{"*"},
		},
		{
			AllowedOrigins: []string{"https://example.com"},
			AllowedMethods: []string{"GET", "PUT"},
			MaxAgeSeconds:  &maxAge,
			ExposeHeaders:  []string{"ETag"},
		},
	}

	got := awsCORSRulesToCloud(rules)
	if len(got) != 2 {
		t.Fatalf("got %d rules, want 2", len(got))
	}
	if got[0].MaxAgeSeconds != 0 {
		t.Fatalf("nil MaxAgeSeconds converted to %d, want 0", got[0].MaxAgeSeconds)
	}
	if got[0].Id != "0" {
		t.Fatalf("first rule id = %q, want 0", got[0].Id)
	}
	if got[1].MaxAgeSeconds != 120 {
		t.Fatalf("MaxAgeSeconds = %d, want 120", got[1].MaxAgeSeconds)
	}
	if len(got[1].ExposeHeaders) != 1 || got[1].ExposeHeaders[0] != "ETag" {
		t.Fatalf("ExposeHeaders = %#v, want [ETag]", got[1].ExposeHeaders)
	}
}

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

package aliyun

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/auth/credentials"
)

// redirectTransport rewrites every request URL to the httptest server while
// keeping the original Host header, so requests aimed at hardcoded Aliyun
// domains (e.g. slb.aliyuncs.com in fetchLBRegions) reach the test server.
type redirectTransport struct {
	inner    *http.Transport
	testHost string
}

func (t *redirectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r2 := req.Clone(req.Context())
	r2.URL.Scheme = "https"
	r2.URL.Host = t.testHost
	return t.inner.RoundTrip(r2)
}

// TestConcurrentLbRequestEndpointFetch reproduces the fatal
// "concurrent map writes" crash in (*SRegion).fetchLBRegions: lbRequest may
// be called concurrently from multiple sync goroutines on the same region,
// while lbEndpints is lazily populated by fetchLBRegions. Without the
// endpointsLock guard, concurrent goroutines both observe an empty cache,
// both fetch DescribeRegions and both write the map (and readers of
// lbEndpints race with those writes).
//
// The DescribeRegions response deliberately omits cn-test so that every
// lbRequest fails the endpoint lookup and returns before issuing the
// per-call API request; the only SDK traffic is then the single
// DescribeRegions fetch, which lbRequest runs under endpointsLock. That
// matters because a shared sdk.Client rewrites httpClient.Timeout on every
// request (setTimeout), racing with the getTimeout and http.Client deadline
// reads of the same field when requests are issued concurrently — an
// SDK-level race that is unfixed upstream and would otherwise trip the race
// detector on the shared client.
func TestConcurrentLbRequestEndpointFetch(t *testing.T) {
	var describeRegionsCalls atomic.Int64
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("Action") == "DescribeRegions" {
			describeRegionsCalls.Add(1)
			// Deliberately omit cn-test: lbRequest then fails the endpoint
			// lookup and returns before issuing the per-call API request.
			fmt.Fprint(w, `{"RequestId":"test","Regions":{"Region":[{"RegionId":"cn-other","RegionEndpoint":"slb.cn-other.aliyuncs.com"}]}}`)
			return
		}
		fmt.Fprint(w, `{"RequestId":"test","PageNumber":1,"PageSize":50,"TotalCount":0,"Acls":{"Acl":[]}}`)
	}))
	defer server.Close()

	serverHost := strings.TrimPrefix(server.URL, "https://")

	// fetchLBRegions hardcodes the slb.aliyuncs.com domain, so redirect every
	// request to the test server regardless of the target domain. The wrapper
	// must not be a plain *http.Transport: sdk.Client.DoActionWithSigner
	// overwrites DialContext/TLSClientConfig on transports of that exact type.
	transport := &redirectTransport{
		inner: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
		testHost: serverHost,
	}

	sdkClient, err := sdk.NewClientWithOptions(
		"cn-test",
		&sdk.Config{Transport: transport, Timeout: 10 * time.Second},
		credentials.NewAccessKeyCredential("test-access-key", "test-access-secret"),
	)
	if err != nil {
		t.Fatal(err)
	}
	sdkClient.SetHTTPSInsecure(true)
	// The endpoint-miss design above keeps the SDK traffic down to the single
	// locked DescribeRegions fetch, so httpClient.Timeout — rewritten
	// unconditionally by sdk.Client.setTimeout on every request — is only
	// ever touched by one goroutine and cannot race with concurrent readers.

	region := &SRegion{
		RegionId:  "cn-test",
		client:    &SAliyunClient{AliyunClientConfig: &AliyunClientConfig{}},
		sdkClient: sdkClient,
	}

	const (
		goroutines = 32
		rounds     = 20
	)
	var wg sync.WaitGroup
	errs := make(chan error, goroutines)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < rounds; j++ {
				// cn-test is absent from the endpoint cache, so every call
				// must fail with the endpoint-miss error.
				_, err := region.lbRequest("DescribeAccessControlLists", map[string]string{"RegionId": "cn-test"})
				if err == nil || !strings.Contains(err.Error(), "failed to find endpoint") {
					errs <- fmt.Errorf("lbRequest: want endpoint-miss error, got %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("lbRequest: %v", err)
	}

	if got := describeRegionsCalls.Load(); got != 1 {
		t.Errorf("DescribeRegions called %d times, want 1 (endpoint cache should be fetched exactly once)", got)
	}
	region.client.endpointsLock.Lock()
	ep := region.lbEndpints["cn-other"]
	region.client.endpointsLock.Unlock()
	if ep != "slb.cn-other.aliyuncs.com" {
		t.Errorf("lbEndpints[cn-other] = %q, want %q", ep, "slb.cn-other.aliyuncs.com")
	}
}

// TestConcurrentGetchMongoSkus reproduces the same fatal
// "concurrent map writes" crash for the mongoSkus lazy cache: GetVcpuCount /
// GetVmemSizeMb call GetchMongoSkus concurrently from multiple sync
// goroutines on the same region. Without the endpointsLock guard, concurrent
// goroutines both observe an empty cache, both fetch DescribeAvailableResource
// and both write self.mongoSkus (and readers race with those writes).
//
// GetchMongoSkus runs the DescribeAvailableResource fetch under
// endpointsLock, so the shared sdk.Client only ever sees that single request
// and the httpClient.Timeout race described in TestConcurrentLbRequestEndpointFetch
// does not apply.
func TestConcurrentGetchMongoSkus(t *testing.T) {
	var describeAvailableResourceCalls atomic.Int64
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("Action") == "DescribeAvailableResource" {
			describeAvailableResourceCalls.Add(1)
			fmt.Fprint(w, `{"RequestId":"test","SupportedDBTypes":{"SupportedDBType":[{"AvailableZones":{"AvailableZone":[{"SupportedEngineVersions":{"SupportedEngineVersion":[{"SupportedEngines":{"SupportedEngine":[{"SupportedNodeTypes":{"SupportedNodeType":[{"AvailableResources":{"AvailableResource":[{"InstanceClassRemark":"4核32G","InstanceClass":"mdb.shard.2x.large.w"}]}}]}}]}}]}}]}}]}}]}}`)
			return
		}
		fmt.Fprint(w, `{"RequestId":"test","TotalCount":0,"ResourceGroups":{"ResourceGroup":[]}}`)
	}))
	defer server.Close()

	serverHost := strings.TrimPrefix(server.URL, "https://")

	transport := &redirectTransport{
		inner: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
		testHost: serverHost,
	}

	sdkClient, err := sdk.NewClientWithOptions(
		"cn-test",
		&sdk.Config{Transport: transport, Timeout: 10 * time.Second},
		credentials.NewAccessKeyCredential("test-access-key", "test-access-secret"),
	)
	if err != nil {
		t.Fatal(err)
	}
	sdkClient.SetHTTPSInsecure(true)

	region := &SRegion{
		RegionId:  "cn-test",
		client:    &SAliyunClient{AliyunClientConfig: &AliyunClientConfig{}},
		sdkClient: sdkClient,
	}

	db := &SMongoDB{region: region, DBInstanceClass: "mdb.shard.2x.large.w"}

	const (
		goroutines = 32
		rounds     = 20
	)
	var wg sync.WaitGroup
	errs := make(chan error, goroutines)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < rounds; j++ {
				if vcpu := db.GetVcpuCount(); vcpu != 4 {
					errs <- fmt.Errorf("GetVcpuCount() = %d, want 4", vcpu)
					return
				}
				if vmem := db.GetVmemSizeMb(); vmem != 32*1024 {
					errs <- fmt.Errorf("GetVmemSizeMb() = %d, want %d", vmem, 32*1024)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}

	if got := describeAvailableResourceCalls.Load(); got != 1 {
		t.Errorf("DescribeAvailableResource called %d times, want 1 (sku cache should be fetched exactly once)", got)
	}
	region.client.endpointsLock.Lock()
	sku, ok := region.mongoSkus["mdb.shard.2x.large.w"]
	region.client.endpointsLock.Unlock()
	if !ok || sku.CpuCount != 4 || sku.MemSizeGb != 32 {
		t.Errorf("mongoSkus[mdb.shard.2x.large.w] = %+v (ok=%t), want {CpuCount:4 MemSizeGb:32}", sku, ok)
	}
}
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
	"testing"
	"time"

	"yunion.io/x/jsonutils"
)

func TestSelectDBUnmarshalAndConvert(t *testing.T) {
	body := []byte(`{
		"RequestId": "06758CAB-1204-5852-A471-29C87D5C1D0F",
		"PageNumber": 1,
		"PageSize": 100,
		"TotalRecordCount": 1,
		"Items": [
			{
				"connectionString": "",
				"DBInstanceId": "selectdb-cn-7213cjv0001",
				"Description": "test",
				"Engine": "selectdb",
				"EngineVersion": "2.4",
				"EngineMinorVersion": "3.0.1",
				"InstanceUsedType": "Instance",
				"RegionId": "cn-beijing",
				"ZoneId": "cn-beijing-h",
				"ChargeType": "Prepaid",
				"Category": "basic",
				"Status": "ACTIVATION",
				"VpcId": "vpc-bp175iuvg8nxqraf2test",
				"VswitchId": "vsw-bp18iztwqrs8qj2nc6nyu",
				"ResourceCpu": 8,
				"ResourceMemory": 64,
				"ScaleMin": 0,
				"ScaleMax": 0,
				"StorageSize": 400,
				"StorageType": "cloud_essd",
				"ObjectStoreSize": 0,
				"ExpireTime": "2023-09-17T00:00Z",
				"LockMode": 0,
				"GmtCreated": "2023-08-14T03:00:42Z",
				"GmtModified": "2023-08-17T09:58Z",
				"ResourceGroupId": "rg-aekzbck4asz3dsa",
				"DeployScheme": "multi_az",
				"Serverless": false,
				"TdeEnabled": true,
				"ClusterCount": 1
			}
		]
	}`)
	resp, err := jsonutils.Parse(body)
	if err != nil {
		t.Fatalf("jsonutils.Parse: %v", err)
	}
	part := struct {
		TotalRecordCount int
		Items            []SSelectDBInstance
	}{}
	err = resp.Unmarshal(&part)
	if err != nil {
		t.Fatalf("resp.Unmarshal: %v", err)
	}
	if part.TotalRecordCount != 1 || len(part.Items) != 1 {
		t.Fatalf("unexpected page: total=%d items=%d", part.TotalRecordCount, len(part.Items))
	}
	raw := part.Items[0]
	if raw.GmtCreated.IsZero() {
		t.Fatalf("GmtCreated not parsed: %q", raw.GmtCreated)
	}
	if raw.ExpireTime.IsZero() {
		t.Fatalf("ExpireTime(no-second ISO) not parsed: %q", raw.ExpireTime)
	}
	instance := convertSelectDBInstance(raw)
	if instance.DBInstanceId != "selectdb-cn-7213cjv0001" {
		t.Fatalf("DBInstanceId: %s", instance.DBInstanceId)
	}
	if instance.GetId() != "selectdb-cn-7213cjv0001" || instance.GetGlobalId() != "selectdb-cn-7213cjv0001" {
		t.Fatalf("id mismatch")
	}
	if instance.GetName() != "test" {
		t.Fatalf("GetName: %s", instance.GetName())
	}
	if instance.GetEngine() != "selectdb" {
		t.Fatalf("GetEngine: %s", instance.GetEngine())
	}
	if instance.GetEngineVersion() != "2.4" {
		t.Fatalf("GetEngineVersion: %s", instance.GetEngineVersion())
	}
	if instance.GetStatus() != "running" {
		t.Fatalf("GetStatus(ACTIVATION): %s", instance.GetStatus())
	}
	if instance.GetCategory() != "basic" {
		t.Fatalf("GetCategory: %s", instance.GetCategory())
	}
	if instance.GetBillingType() != "prepaid" {
		t.Fatalf("GetBillingType(Prepaid): %s", instance.GetBillingType())
	}
	if instance.GetVcpuCount() != 8 || instance.GetVmemSizeMB() != 64*1024 {
		t.Fatalf("cpu/mem: %d %d", instance.GetVcpuCount(), instance.GetVmemSizeMB())
	}
	if instance.GetDiskSizeGB() != 400 {
		t.Fatalf("disk: %d", instance.GetDiskSizeGB())
	}
	if instance.GetStorageType() != "cloud_essd" {
		t.Fatalf("storageType: %s", instance.GetStorageType())
	}
	if instance.VpcId != "vpc-bp175iuvg8nxqraf2test" || instance.VSwitchId != "vsw-bp18iztwqrs8qj2nc6nyu" {
		t.Fatalf("network mismatch: %s %s", instance.VpcId, instance.VSwitchId)
	}
	if instance.GetCreatedAt().IsZero() {
		t.Fatalf("GetCreatedAt zero")
	}
	if instance.GetExpiredAt().IsZero() {
		t.Fatalf("GetExpiredAt zero")
	}
}

func TestSelectDBGetPortFromNetInfo(t *testing.T) {
	db := &SDBInstance{
		DBInstanceId: "selectdb-cn-0yf52wn6m01",
		netInfo: []SDBInstanceNetwork{
			{
				ConnectionString: "selectdb-cn-0yf52wn6m01-webui.selectdbfe.rds.aliyuncs.com",
				IPType:           "Public",
				Port:             0,
			},
			{
				ConnectionString: "selectdb-cn-0yf52wn6m01.selectdbfe.rds.aliyuncs.com",
				IPType:           "Private",
				Port:             9030,
			},
		},
	}
	if got := db.GetPort(); got != 9030 {
		t.Fatalf("GetPort: got %d want 9030", got)
	}
}

func TestSelectDBConnectionStrPreferMySQLPublic(t *testing.T) {
	db := &SDBInstance{
		DBInstanceId: "selectdb-cn-0yf52wn6m01",
		netInfo: []SDBInstanceNetwork{
			{
				ConnectionString: "selectdb-cn-0yf52wn6m01-webui.selectdbfe.rds.aliyuncs.com",
				IPType:           "Public",
				Port:             0,
			},
			{
				ConnectionString: "selectdb-cn-0yf52wn6m01.selectdbfe.rds.aliyuncs.com",
				IPType:           "Private",
				Port:             9030,
			},
		},
	}
	if got := db.GetConnectionStr(); got != "" {
		t.Fatalf("webui-only public should not be DB public addr, got %s", got)
	}
	if got := db.GetInternalConnectionStr(); got != "selectdb-cn-0yf52wn6m01.selectdbfe.rds.aliyuncs.com" {
		t.Fatalf("GetInternalConnectionStr: %s", got)
	}

	db.netInfo = append([]SDBInstanceNetwork{{
		ConnectionString: "selectdb-cn-0yf52wn6m01-public.selectdbfe.rds.aliyuncs.com",
		IPType:           "Public",
		Port:             9030,
	}}, db.netInfo...)
	if got := db.GetConnectionStr(); got != "selectdb-cn-0yf52wn6m01-public.selectdbfe.rds.aliyuncs.com" {
		t.Fatalf("GetConnectionStr prefer mysql public: %s", got)
	}
}

func TestSelectDBPostpaidExpireCleared(t *testing.T) {
	raw := SSelectDBInstance{
		DBInstanceId:   "selectdb-cn-test",
		ChargeType:     "Postpaid",
		ResourceMemory: 32,
		ExpireTime:     time.Date(2126, 12, 8, 16, 0, 0, 0, time.UTC),
	}
	instance := convertSelectDBInstance(raw)
	if !instance.GetExpiredAt().IsZero() {
		t.Fatalf("postpaid ExpireTime should be cleared, got %v", instance.GetExpiredAt())
	}
	if instance.GetBillingType() != "postpaid" {
		t.Fatalf("GetBillingType: %s", instance.GetBillingType())
	}
	if instance.GetVmemSizeMB() != 32*1024 {
		t.Fatalf("GetVmemSizeMB: %d", instance.GetVmemSizeMB())
	}
}

func TestSelectDBStatusMapping(t *testing.T) {
	cases := map[string]string{
		"CREATING":                   "deploying",
		"ORDER_PREPARING":            "deploying",
		"ACTIVATION":                 "running",
		"ACTIVE":                     "running",
		"RESOURCE_CHANGING":          "change_config",
		"READONLY_RESOURCE_CHANGING": "change_config",
		"DELETING":                   "deleting",
		"Deleting":                   "deleting",
		"Running":                    "running",
	}
	for in, want := range cases {
		db := &SDBInstance{DBInstanceStatus: in}
		if got := db.GetStatus(); got != want {
			t.Fatalf("status %s: got %s want %s", in, got, want)
		}
	}
}

func TestSelectDBInstanceIdRouting(t *testing.T) {
	if !isSelectDBInstanceId("selectdb-cn-7213cjv0001") {
		t.Fatalf("selectdb- prefix should route to SelectDB")
	}
	if isSelectDBInstanceId("rm-bp1234567890") {
		t.Fatalf("rm- prefix should not route to SelectDB")
	}
}

func TestSelectDBEndpoint(t *testing.T) {
	cases := map[string]string{
		"cn-hangzhou":    "selectdb.aliyuncs.com",
		"cn-heyuan":      "selectdb.aliyuncs.com",
		"ap-northeast-2": "selectdb.aliyuncs.com",
		"cn-beijing":     "selectdb.cn-beijing.aliyuncs.com",
		"ap-southeast-1": "selectdb.ap-southeast-1.aliyuncs.com",
	}
	for region, want := range cases {
		if got := selectdbEndpoint(region); got != want {
			t.Fatalf("endpoint %s: got %s want %s", region, got, want)
		}
	}
}

func TestSelectDBNetInfoConvert(t *testing.T) {
	body := []byte(`{
		"RequestId": "test",
		"DBInstanceNetInfos": [
			{
				"NetType": "VPC",
				"VpcInstanceId": "vpc-bp175iuvg8nxqraf2test",
				"VpcId": "vpc-bp175iuvg8nxqraf2test",
				"VswitchId": "vsw-bp18iztwqrs8qj2nc6nyu",
				"UserVisible": true,
				"ConnectionString": "selectdb-cn-7213cjv0001-internal.selectdb.aliyuncs.com",
				"Ip": "192.168.0.1",
				"PortList": [
					{"Protocol": "HttpPort", "Port": 8080},
					{"Protocol": "MySQLPort", "Port": 9030}
				],
				"ClusterId": "selectdb-cn-7213cjv0001-be"
			},
			{
				"NetType": "PUBLIC",
				"UserVisible": true,
				"ConnectionString": "selectdb-cn-7213cjv0001-public.selectdb.aliyuncs.com",
				"Ip": "47.98.1.1",
				"PortList": [
					{"Protocol": "HttpPort", "Port": 8080},
					{"Protocol": "MySQLPort", "Port": 9030}
				]
			}
		]
	}`)
	resp, err := jsonutils.Parse(body)
	if err != nil {
		t.Fatalf("jsonutils.Parse: %v", err)
	}
	raw := struct {
		DBInstanceNetInfos []SSelectDBNetInfo
	}{}
	err = resp.Unmarshal(&raw)
	if err != nil {
		t.Fatalf("resp.Unmarshal: %v", err)
	}
	nets := convertSelectDBNetInfos(raw.DBInstanceNetInfos)
	if len(nets) != 2 {
		t.Fatalf("netinfos: %d", len(nets))
	}
	if nets[0].IPType != "Private" || nets[0].ConnectionString != "selectdb-cn-7213cjv0001-internal.selectdb.aliyuncs.com" || nets[0].Port != 9030 {
		t.Fatalf("vpc netinfo: %+v", nets[0])
	}
	if nets[1].IPType != "Public" || nets[1].ConnectionString != "selectdb-cn-7213cjv0001-public.selectdb.aliyuncs.com" {
		t.Fatalf("public netinfo: %+v", nets[1])
	}
}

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

package ucloud

import (
	"fmt"
	"strings"
	"time"

	"yunion.io/x/jsonutils"
	"yunion.io/x/pkg/errors"

	billing_api "yunion.io/x/cloudmux/pkg/apis/billing"
	api "yunion.io/x/cloudmux/pkg/apis/compute"
	"yunion.io/x/cloudmux/pkg/cloudprovider"
	"yunion.io/x/cloudmux/pkg/multicloud"
)

var umemProtocols = []string{"redis", "memcache"}

type SUMemAddress struct {
	IP            string `json:"IP"`
	PrivateDomain string `json:"PrivateDomain"`
	PublicIp      string `json:"PublicIp"`
	Port          int    `json:"Port"`
}

// https://docs.ucloud.cn/api/umem-api/describe_umem
type SElasticcache struct {
	multicloud.SElasticcacheBase
	UcloudTags

	region *SRegion

	Zone              string         `json:"Zone"`
	SlaveZone         string         `json:"SlaveZone"`
	RewriteTime       int            `json:"RewriteTime"`
	VPCId             string         `json:"VPCId"`
	SubnetId          string         `json:"SubnetId"`
	ResourceId        string         `json:"ResourceId"`
	Name              string         `json:"Name"`
	CreateTime        int64          `json:"CreateTime"`
	ExpireTime        int64          `json:"ExpireTime"`
	Type              string         `json:"Type"`
	Protocol          string         `json:"Protocol"`
	Size              int            `json:"Size"`
	UsedSize          int            `json:"UsedSize"`
	State             string         `json:"State"`
	ChargeType        string         `json:"ChargeType"`
	Address           []SUMemAddress `json:"Address"`
	ResourceType      string         `json:"ResourceType"`
	ConfigId          string         `json:"ConfigId"`
	HighAvailability  string         `json:"HighAvailability"`
	Version           string         `json:"Version"`
	IsHighPerformance bool           `json:"IsHighPerformance"`
	IsRWMode          bool           `json:"IsRWMode"`
	HasPassword       bool           `json:"HasPassword"`
	AutoRenew         int            `json:"AutoRenew"`
	MachineType       string         `json:"MachineType"`
}

var _ cloudprovider.ICloudElasticcache = (*SElasticcache)(nil)

func (self *SRegion) GetIElasticcaches() ([]cloudprovider.ICloudElasticcache, error) {
	caches, err := self.GetElasticcaches("")
	if err != nil {
		return nil, err
	}
	ret := make([]cloudprovider.ICloudElasticcache, 0, len(caches))
	for i := range caches {
		caches[i].region = self
		ret = append(ret, &caches[i])
	}
	return ret, nil
}

func (self *SRegion) GetIElasticcacheById(id string) (cloudprovider.ICloudElasticcache, error) {
	cache, err := self.GetElasticcache(id)
	if err != nil {
		return nil, err
	}
	return cache, nil
}

func (self *SRegion) GetElasticcache(id string) (*SElasticcache, error) {
	if len(id) == 0 {
		return nil, cloudprovider.ErrNotFound
	}
	caches, err := self.GetElasticcaches(id)
	if err != nil {
		return nil, err
	}
	for i := range caches {
		if caches[i].ResourceId == id {
			return &caches[i], nil
		}
	}
	return nil, errors.Wrapf(cloudprovider.ErrNotFound, "GetElasticcache %s", id)
}

func (self *SRegion) GetElasticcaches(id string) ([]SElasticcache, error) {
	ret := make([]SElasticcache, 0)
	seen := map[string]bool{}
	for _, protocol := range umemProtocols {
		params := NewUcloudParams()
		params.Set("Protocol", protocol)
		if len(id) > 0 {
			params.Set("ResourceId", id)
		}
		part := make([]SElasticcache, 0)
		err := self.DoListAll("DescribeUMem", params, &part)
		if err != nil {
			if len(id) > 0 {
				continue
			}
			return nil, errors.Wrapf(err, "DescribeUMem %s", protocol)
		}
		for i := range part {
			if len(part[i].ResourceId) == 0 || seen[part[i].ResourceId] {
				continue
			}
			if len(id) > 0 && part[i].ResourceId != id {
				continue
			}
			seen[part[i].ResourceId] = true
			part[i].region = self
			ret = append(ret, part[i])
		}
	}
	return ret, nil
}

func (self *SElasticcache) GetId() string {
	return self.ResourceId
}

func (self *SElasticcache) GetName() string {
	if len(self.Name) > 0 {
		return self.Name
	}
	return self.ResourceId
}

func (self *SElasticcache) GetGlobalId() string {
	return self.GetId()
}

func (self *SElasticcache) GetProjectId() string {
	return self.region.client.projectId
}

func (self *SElasticcache) GetStatus() string {
	switch self.State {
	case "Running", "ReplicateDone":
		return api.ELASTIC_CACHE_STATUS_RUNNING
	case "Starting", "Creating":
		return api.ELASTIC_CACHE_STATUS_DEPLOYING
	case "CreateFail":
		return api.ELASTIC_CACHE_STATUS_CREATE_FAILED
	case "Deleting":
		return api.ELASTIC_CACHE_STATUS_DELETING
	case "DeleteFail":
		return api.ELASTIC_CACHE_STATUS_ERROR
	case "Resizing", "ClusterUpgrading", "DelayUpgrade":
		return api.ELASTIC_CACHE_STATUS_CHANGING
	case "ResizeFail":
		return api.ELASTIC_CACHE_STATUS_CHANGE_FAILED
	case "Restarting":
		return api.ELASTIC_CACHE_STATUS_RESTARTING
	case "ISolation":
		return api.ELASTIC_CACHE_STATUS_INACTIVE
	case "Replicating", "SlaveRecovering", "Disasting":
		return api.ELASTIC_CACHE_STATUS_MIGRATING
	case "VersionUpgrading":
		return api.ELASTIC_CACHE_STATUS_MAJORVERSIONUPGRADING
	case "SSLSwitching":
		return api.ELASTIC_CACHE_STATUS_SSLMODIFYING
	case "SetPassword":
		return api.ELASTIC_CACHE_STATUS_CHANGING
	default:
		if len(self.State) == 0 {
			return api.ELASTIC_CACHE_STATUS_UNKNOWN
		}
		return strings.ToLower(self.State)
	}
}

func (self *SElasticcache) Refresh() error {
	cache, err := self.region.GetElasticcache(self.ResourceId)
	if err != nil {
		return err
	}
	return jsonutils.Update(self, cache)
}

func (self *SElasticcache) GetBillingType() string {
	switch self.ChargeType {
	case "Year", "Month":
		return billing_api.BILLING_TYPE_PREPAID
	default:
		return billing_api.BILLING_TYPE_POSTPAID
	}
}

func (self *SElasticcache) GetCreatedAt() time.Time {
	if self.CreateTime <= 0 {
		return time.Time{}
	}
	return time.Unix(self.CreateTime, 0)
}

func (self *SElasticcache) GetExpiredAt() time.Time {
	if strings.EqualFold(self.ChargeType, "Year") || strings.EqualFold(self.ChargeType, "Month") {
		if self.ExpireTime > 0 {
			return time.Unix(self.ExpireTime, 0)
		}
	}
	return time.Time{}
}

func (self *SElasticcache) IsAutoRenew() bool {
	return self.AutoRenew == 1
}

func (self *SElasticcache) GetInstanceType() string {
	if len(self.MachineType) > 0 {
		return self.MachineType
	}
	if self.Size > 0 {
		return fmt.Sprintf("%dGB", self.Size)
	}
	if len(self.ConfigId) > 0 {
		return self.ConfigId
	}
	return self.ResourceType
}

func (self *SElasticcache) GetCapacityMB() int {
	return self.Size * 1024
}

func (self *SElasticcache) GetArchType() string {
	if self.IsRWMode {
		return api.ELASTIC_CACHE_ARCH_TYPE_RWSPLIT
	}
	switch strings.ToLower(self.ResourceType) {
	case "distributed":
		return api.ELASTIC_CACHE_ARCH_TYPE_CLUSTER
	}
	if strings.EqualFold(self.Type, "double") || strings.EqualFold(self.HighAvailability, "enable") {
		return api.ELASTIC_CACHE_ARCH_TYPE_MASTER
	}
	return api.ELASTIC_CACHE_ARCH_TYPE_SINGLE
}

func (self *SElasticcache) GetNodeType() string {
	if strings.EqualFold(self.Type, "double") || strings.EqualFold(self.HighAvailability, "enable") {
		return api.ELASTIC_CACHE_NODE_TYPE_DOUBLE
	}
	return api.ELASTIC_CACHE_NODE_TYPE_SINGLE
}

func (self *SElasticcache) GetEngine() string {
	if strings.EqualFold(self.Protocol, "memcache") || strings.EqualFold(self.Protocol, "memcached") {
		return api.ELASTIC_CACHE_ENGINE_MEMCACHED
	}
	return api.ELASTIC_CACHE_ENGINE_REDIS
}

func (self *SElasticcache) GetEngineVersion() string {
	return self.Version
}

func (self *SElasticcache) GetVpcId() string {
	return self.VPCId
}

func (self *SElasticcache) GetZoneId() string {
	if len(self.Zone) == 0 {
		return ""
	}
	return fmt.Sprintf("%s/%s", self.region.GetGlobalId(), self.Zone)
}

func (self *SElasticcache) GetNetworkType() string {
	return api.LB_NETWORK_TYPE_VPC
}

func (self *SElasticcache) GetNetworkId() string {
	return self.SubnetId
}

func (self *SElasticcache) firstAddress() SUMemAddress {
	if len(self.Address) == 0 {
		return SUMemAddress{}
	}
	return self.Address[0]
}

func (self *SElasticcache) GetPrivateDNS() string {
	return self.firstAddress().PrivateDomain
}

func (self *SElasticcache) GetPrivateIpAddr() string {
	return self.firstAddress().IP
}

func (self *SElasticcache) GetPrivateConnectPort() int {
	port := self.firstAddress().Port
	if port > 0 {
		return port
	}
	if self.GetEngine() == api.ELASTIC_CACHE_ENGINE_MEMCACHED {
		return 11211
	}
	return 6379
}

func (self *SElasticcache) GetPublicDNS() string {
	return ""
}

func (self *SElasticcache) GetPublicIpAddr() string {
	return self.firstAddress().PublicIp
}

func (self *SElasticcache) GetPublicConnectPort() int {
	if len(self.GetPublicIpAddr()) == 0 {
		return 0
	}
	return self.GetPrivateConnectPort()
}

func (self *SElasticcache) GetMaintainStartTime() string {
	return fmt.Sprintf("%02d:00", self.RewriteTime)
}

func (self *SElasticcache) GetMaintainEndTime() string {
	end := (self.RewriteTime + 1) % 24
	return fmt.Sprintf("%02d:00", end)
}

func (self *SElasticcache) GetAuthMode() string {
	if self.HasPassword {
		return "on"
	}
	return "off"
}

func (self *SElasticcache) GetSecurityGroupIds() ([]string, error) {
	return []string{}, nil
}

func (self *SElasticcache) GetICloudElasticcacheAccounts() ([]cloudprovider.ICloudElasticcacheAccount, error) {
	return []cloudprovider.ICloudElasticcacheAccount{}, nil
}

func (self *SElasticcache) GetICloudElasticcacheAcls() ([]cloudprovider.ICloudElasticcacheAcl, error) {
	return []cloudprovider.ICloudElasticcacheAcl{}, nil
}

func (self *SElasticcache) GetICloudElasticcacheBackups() ([]cloudprovider.ICloudElasticcacheBackup, error) {
	return []cloudprovider.ICloudElasticcacheBackup{}, nil
}

func (self *SElasticcache) GetICloudElasticcacheParameters() ([]cloudprovider.ICloudElasticcacheParameter, error) {
	return []cloudprovider.ICloudElasticcacheParameter{}, nil
}

func (self *SElasticcache) GetICloudElasticcacheAccount(accountId string) (cloudprovider.ICloudElasticcacheAccount, error) {
	return nil, cloudprovider.ErrNotSupported
}

func (self *SElasticcache) GetICloudElasticcacheAcl(aclId string) (cloudprovider.ICloudElasticcacheAcl, error) {
	return nil, cloudprovider.ErrNotSupported
}

func (self *SElasticcache) GetICloudElasticcacheBackup(backupId string) (cloudprovider.ICloudElasticcacheBackup, error) {
	return nil, cloudprovider.ErrNotSupported
}

func (self *SElasticcache) Restart() error {
	return cloudprovider.ErrNotSupported
}

func (self *SElasticcache) Delete() error {
	return cloudprovider.ErrNotSupported
}

func (self *SElasticcache) ChangeInstanceSpec(spec string) error {
	return cloudprovider.ErrNotSupported
}

func (self *SElasticcache) SetMaintainTime(maintainStartTime, maintainEndTime string) error {
	return cloudprovider.ErrNotSupported
}

func (self *SElasticcache) AllocatePublicConnection(port int) (string, error) {
	return "", cloudprovider.ErrNotSupported
}

func (self *SElasticcache) ReleasePublicConnection() error {
	return cloudprovider.ErrNotSupported
}

func (self *SElasticcache) CreateAccount(account cloudprovider.SCloudElasticCacheAccountInput) (cloudprovider.ICloudElasticcacheAccount, error) {
	return nil, cloudprovider.ErrNotSupported
}

func (self *SElasticcache) CreateAcl(aclName, securityIps string) (cloudprovider.ICloudElasticcacheAcl, error) {
	return nil, cloudprovider.ErrNotSupported
}

func (self *SElasticcache) CreateBackup(desc string) (cloudprovider.ICloudElasticcacheBackup, error) {
	return nil, cloudprovider.ErrNotSupported
}

func (self *SElasticcache) FlushInstance(input cloudprovider.SCloudElasticCacheFlushInstanceInput) error {
	return cloudprovider.ErrNotSupported
}

func (self *SElasticcache) UpdateAuthMode(noPasswordAccess bool, password string) error {
	return cloudprovider.ErrNotSupported
}

func (self *SElasticcache) UpdateInstanceParameters(config jsonutils.JSONObject) error {
	return cloudprovider.ErrNotSupported
}

func (self *SElasticcache) UpdateBackupPolicy(config cloudprovider.SCloudElasticCacheBackupPolicyUpdateInput) error {
	return cloudprovider.ErrNotSupported
}

func (self *SElasticcache) UpdateSecurityGroups(secgroupIds []string) error {
	return cloudprovider.ErrNotSupported
}

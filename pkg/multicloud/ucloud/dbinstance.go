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

var udbClassTypes = []string{"sql", "postgresql", "sqlserver"}

// https://docs.ucloud.cn/api/udb-api/describe_udb_instance
type SDBInstance struct {
	multicloud.SDBInstanceBase
	UcloudTags

	region *SRegion

	Zone                          string        `json:"Zone"`
	BackupZone                    string        `json:"BackupZone"`
	AutoRenew                     int           `json:"AutoRenew"`
	StorageClass                  string        `json:"StorageClass"`
	SpecificationClass            string        `json:"SpecificationClass"`
	DBId                          string        `json:"DBId"`
	Name                          string        `json:"Name"`
	DBTypeId                      string        `json:"DBTypeId"`
	AdminUser                     string        `json:"AdminUser"`
	VirtualIP                     string        `json:"VirtualIP"`
	VPCId                         string        `json:"VPCId"`
	SubnetId                      string        `json:"SubnetId"`
	InstanceType                  string        `json:"InstanceType"`
	Port                          int           `json:"Port"`
	SrcDBId                       string        `json:"SrcDBId"`
	State                         string        `json:"State"`
	CreateTime                    int64         `json:"CreateTime"`
	ExpiredTime                   int64         `json:"ExpiredTime"`
	ChargeType                    string        `json:"ChargeType"`
	MemoryLimit                   int           `json:"MemoryLimit"`
	DiskSpace                     int           `json:"DiskSpace"`
	Role                          string        `json:"Role"`
	DiskUsedSize                  float64       `json:"DiskUsedSize"`
	InstanceMode                  string        `json:"InstanceMode"`
	MachineType                   string        `json:"MachineType"`
	CPU                           int           `json:"CPU"`
	DBSubVersion                  string        `json:"DBSubVersion"`
	LocalMaintainableWindowTicker string        `json:"LocalMaintainableWindowTicker"`
	MaintainableWindowDuration    int           `json:"MaintainableWindowDuration"`
	Slaves                        []SDBInstance `json:"DataSet"`
}

var _ cloudprovider.ICloudDBInstance = (*SDBInstance)(nil)

func (self *SRegion) GetIDBInstances() ([]cloudprovider.ICloudDBInstance, error) {
	instances, err := self.GetDBInstances("")
	if err != nil {
		return nil, err
	}
	ret := make([]cloudprovider.ICloudDBInstance, 0, len(instances))
	for i := range instances {
		instances[i].region = self
		ret = append(ret, &instances[i])
	}
	return ret, nil
}

func (self *SRegion) GetIDBInstanceById(instanceId string) (cloudprovider.ICloudDBInstance, error) {
	instance, err := self.GetDBInstance(instanceId)
	if err != nil {
		return nil, err
	}
	return instance, nil
}

func (self *SRegion) GetDBInstance(id string) (*SDBInstance, error) {
	if len(id) == 0 {
		return nil, cloudprovider.ErrNotFound
	}
	params := NewUcloudParams()
	params.Set("DBId", id)
	params.Set("IncludeSlaves", "true")
	instances := make([]SDBInstance, 0)
	err := self.DoAction("DescribeUDBInstance", params, &instances)
	if err != nil {
		return nil, errors.Wrapf(err, "DescribeUDBInstance")
	}
	for i := range instances {
		if instances[i].DBId == id {
			instances[i].region = self
			return &instances[i], nil
		}
		for j := range instances[i].Slaves {
			if instances[i].Slaves[j].DBId == id {
				slave := instances[i].Slaves[j]
				slave.region = self
				if len(slave.SrcDBId) == 0 {
					slave.SrcDBId = instances[i].DBId
				}
				return &slave, nil
			}
		}
	}
	return nil, errors.Wrapf(cloudprovider.ErrNotFound, "GetDBInstance %s", id)
}

func (self *SRegion) GetDBInstances(id string) ([]SDBInstance, error) {
	if len(id) > 0 {
		instance, err := self.GetDBInstance(id)
		if err != nil {
			return nil, err
		}
		return []SDBInstance{*instance}, nil
	}

	ret := make([]SDBInstance, 0)
	seen := map[string]bool{}
	appendInstance := func(instance SDBInstance) {
		if len(instance.DBId) == 0 || seen[instance.DBId] {
			return
		}
		seen[instance.DBId] = true
		instance.region = self
		ret = append(ret, instance)
	}

	for _, classType := range udbClassTypes {
		params := NewUcloudParams()
		params.Set("ClassType", classType)
		part := make([]SDBInstance, 0)
		err := self.DoListAll("DescribeUDBInstance", params, &part)
		if err != nil {
			return nil, errors.Wrapf(err, "DescribeUDBInstance %s", classType)
		}
		for i := range part {
			appendInstance(part[i])
			for j := range part[i].Slaves {
				slave := part[i].Slaves[j]
				if len(slave.SrcDBId) == 0 {
					slave.SrcDBId = part[i].DBId
				}
				appendInstance(slave)
			}
		}
	}
	return ret, nil
}

func (self *SDBInstance) GetId() string {
	return self.DBId
}

func (self *SDBInstance) GetName() string {
	if len(self.Name) > 0 {
		return self.Name
	}
	return self.DBId
}

func (self *SDBInstance) GetGlobalId() string {
	return self.GetId()
}

func (self *SDBInstance) GetProjectId() string {
	return self.region.client.projectId
}

func (self *SDBInstance) GetStatus() string {
	switch self.State {
	case "Running":
		return api.DBINSTANCE_RUNNING
	case "Init", "Starting":
		return api.DBINSTANCE_DEPLOYING
	case "Fail":
		return api.DBINSTANCE_CREATE_FAILED
	case "Shutdown", "Shutoff":
		return api.DBINSTANCE_MAINTENANCE
	case "Delete":
		return api.DBINSTANCE_DELETING
	case "Upgrading", "VersionUpgrading", "MajorVersionUpgrading",
		"VersionUpgradeWaitForSwitch", "MajorVersionUpgradeWaitForSwitch":
		return api.DBINSTANCE_UPGRADING
	case "Promoting", "Remakeing":
		return api.DBINSTANCE_MIGRATING
	case "Recovering":
		return api.DBINSTANCE_RESTORING
	case "UpdatingSSL":
		return api.DBINSTANCE_CHANGE_CONFIG
	case "Recover fail", "RemakeFail", "VersionUpgradeFail", "MajorVersionUpgradeFail", "UpdateSSLFail":
		return api.DBINSTANCE_UNKNOWN
	default:
		if len(self.State) == 0 {
			return api.DBINSTANCE_UNKNOWN
		}
		return self.State
	}
}

func (self *SDBInstance) Refresh() error {
	instance, err := self.region.GetDBInstance(self.DBId)
	if err != nil {
		return err
	}
	return jsonutils.Update(self, instance)
}

func (self *SDBInstance) GetBillingType() string {
	switch self.ChargeType {
	case "Year", "Month":
		return billing_api.BILLING_TYPE_PREPAID
	default:
		return billing_api.BILLING_TYPE_POSTPAID
	}
}

func (self *SDBInstance) GetCreatedAt() time.Time {
	if self.CreateTime <= 0 {
		return time.Time{}
	}
	return time.Unix(self.CreateTime, 0)
}

func (self *SDBInstance) GetExpiredAt() time.Time {
	if strings.EqualFold(self.ChargeType, "Year") || strings.EqualFold(self.ChargeType, "Month") {
		if self.ExpiredTime > 0 {
			return time.Unix(self.ExpiredTime, 0)
		}
	}
	return time.Time{}
}

func (self *SDBInstance) IsAutoRenew() bool {
	return self.AutoRenew == 1
}

func (self *SDBInstance) GetMasterInstanceId() string {
	if strings.EqualFold(self.Role, "slave") {
		return self.SrcDBId
	}
	return ""
}

func (self *SDBInstance) GetSecurityGroupIds() ([]string, error) {
	return []string{}, nil
}

func (self *SDBInstance) GetPort() int {
	return self.Port
}

func (self *SDBInstance) GetEngine() string {
	dbType := strings.ToLower(self.DBTypeId)
	switch {
	case strings.HasPrefix(dbType, "postgresql"):
		return api.DBINSTANCE_TYPE_POSTGRESQL
	case strings.HasPrefix(dbType, "sqlserver"):
		return api.DBINSTANCE_TYPE_SQLSERVER
	case strings.HasPrefix(dbType, "mariadb"):
		return api.DBINSTANCE_TYPE_MARIADB
	case strings.HasPrefix(dbType, "percona"):
		return api.DBINSTANCE_TYPE_PERCONA
	default:
		return api.DBINSTANCE_TYPE_MYSQL
	}
}

func (self *SDBInstance) GetEngineVersion() string {
	version := self.DBSubVersion
	if len(version) == 0 {
		version = self.DBTypeId
	}
	parts := strings.SplitN(version, "-", 2)
	if len(parts) == 2 {
		return parts[1]
	}
	return version
}

func (self *SDBInstance) GetInstanceType() string {
	if len(self.MachineType) > 0 {
		return self.MachineType
	}
	if len(self.InstanceType) > 0 {
		return self.InstanceType
	}
	return fmt.Sprintf("%dC%dMB", self.GetVcpuCount(), self.GetVmemSizeMB())
}

func (self *SDBInstance) GetVcpuCount() int {
	return self.CPU
}

func (self *SDBInstance) GetVmemSizeMB() int {
	return self.MemoryLimit
}

func (self *SDBInstance) GetDiskSizeGB() int {
	return self.DiskSpace
}

func (self *SDBInstance) GetDiskSizeUsedMB() int {
	if self.DiskUsedSize <= 0 {
		return 0
	}
	return int(self.DiskUsedSize * 1024)
}

func (self *SDBInstance) GetCategory() string {
	if strings.EqualFold(self.Role, "slave") {
		return api.HUAWEI_DBINSTANCE_CATEGORY_REPLICA
	}
	if strings.EqualFold(self.InstanceMode, "HA") {
		return api.ALIYUN_DBINSTANCE_CATEGORY_HA
	}
	return api.ALIYUN_DBINSTANCE_CATEGORY_BASIC
}

func (self *SDBInstance) GetStorageType() string {
	if len(self.StorageClass) > 0 {
		return self.StorageClass
	}
	return self.InstanceType
}

func (self *SDBInstance) GetMaintainTime() string {
	return self.LocalMaintainableWindowTicker
}

func (self *SDBInstance) GetConnectionStr() string {
	return ""
}

func (self *SDBInstance) GetInternalConnectionStr() string {
	if len(self.VirtualIP) == 0 {
		return ""
	}
	if self.Port > 0 {
		return fmt.Sprintf("%s:%d", self.VirtualIP, self.Port)
	}
	return self.VirtualIP
}

func (self *SDBInstance) zoneGlobalId(zoneId string) string {
	if len(zoneId) == 0 {
		return ""
	}
	return fmt.Sprintf("%s/%s", self.region.GetGlobalId(), zoneId)
}

func (self *SDBInstance) GetZone1Id() string {
	return self.zoneGlobalId(self.Zone)
}

func (self *SDBInstance) GetZone2Id() string {
	if len(self.BackupZone) == 0 || self.BackupZone == self.Zone {
		return ""
	}
	return self.zoneGlobalId(self.BackupZone)
}

func (self *SDBInstance) GetZone3Id() string {
	return ""
}

func (self *SDBInstance) GetIVpcId() string {
	return self.VPCId
}

func (self *SDBInstance) GetDBNetworks() ([]cloudprovider.SDBInstanceNetwork, error) {
	if len(self.VirtualIP) == 0 || len(self.SubnetId) == 0 {
		return []cloudprovider.SDBInstanceNetwork{}, nil
	}
	return []cloudprovider.SDBInstanceNetwork{
		{
			IP:        self.VirtualIP,
			NetworkId: self.SubnetId,
		},
	}, nil
}

func (self *SDBInstance) GetIDBInstanceParameters() ([]cloudprovider.ICloudDBInstanceParameter, error) {
	return []cloudprovider.ICloudDBInstanceParameter{}, nil
}

func (self *SDBInstance) GetIDBInstanceDatabases() ([]cloudprovider.ICloudDBInstanceDatabase, error) {
	return []cloudprovider.ICloudDBInstanceDatabase{}, nil
}

func (self *SDBInstance) GetIDBInstanceAccounts() ([]cloudprovider.ICloudDBInstanceAccount, error) {
	return []cloudprovider.ICloudDBInstanceAccount{}, nil
}

func (self *SDBInstance) GetIDBInstanceBackups() ([]cloudprovider.ICloudDBInstanceBackup, error) {
	return []cloudprovider.ICloudDBInstanceBackup{}, nil
}

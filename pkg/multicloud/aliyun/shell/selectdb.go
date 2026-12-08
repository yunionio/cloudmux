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

package shell

import (
	"yunion.io/x/pkg/util/shellutils"

	"yunion.io/x/cloudmux/pkg/multicloud/aliyun"
)

func init() {
	type SelectDBListOptions struct {
		Id []string `help:"IDs of SelectDB instances to show"`
	}
	shellutils.R(&SelectDBListOptions{}, "selectdb-list", "List SelectDB instances", func(cli *aliyun.SRegion, args *SelectDBListOptions) error {
		instances, err := cli.GetSelectDBInstances(args.Id)
		if err != nil {
			return err
		}
		printList(instances, 0, 0, 0, []string{})
		return nil
	})

	type SelectDBIdOptions struct {
		ID string `help:"ID of SelectDB instance"`
	}
	shellutils.R(&SelectDBIdOptions{}, "selectdb-show", "Show SelectDB instance", func(cli *aliyun.SRegion, args *SelectDBIdOptions) error {
		instance, err := cli.GetSelectDBInstance(args.ID)
		if err != nil {
			return err
		}
		printObject(instance)
		return nil
	})

	shellutils.R(&SelectDBIdOptions{}, "selectdb-network-list", "List SelectDB instance network info", func(cli *aliyun.SRegion, args *SelectDBIdOptions) error {
		networks, err := cli.GetSelectDBInstanceNetInfo(args.ID)
		if err != nil {
			return err
		}
		printList(networks, 0, 0, 0, []string{})
		return nil
	})

	shellutils.R(&SelectDBIdOptions{}, "selectdb-delete", "Delete SelectDB instance (postpaid only)", func(cli *aliyun.SRegion, args *SelectDBIdOptions) error {
		return cli.DeleteSelectDBInstance(args.ID)
	})
}

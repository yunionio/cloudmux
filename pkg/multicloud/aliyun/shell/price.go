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
	type RenewalPriceOptions struct {
		ID               string `help:"Instance ID"`
		Duration         string `help:"Renewal duration, e.g. 1M, 3M, 1Y. Default 1M"`
		ExpectedRenewDay int    `help:"Unified expiration day (1-28). Conflicts with --duration"`
	}
	shellutils.R(&RenewalPriceOptions{}, "describe-renewal-price", "Query renewal price of prepaid ECS resources", func(cli *aliyun.SRegion, args *RenewalPriceOptions) error {
		info, err := cli.DescribeRenewalPrice(&aliyun.SDescribeRenewalPriceOptions{
			ResourceId:       args.ID,
			Duration:         args.Duration,
			ExpectedRenewDay: args.ExpectedRenewDay,
		})
		if err != nil {
			return err
		}
		printObject(info)
		return nil
	})
}

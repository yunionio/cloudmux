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
	"strconv"

	"yunion.io/x/pkg/errors"
	"yunion.io/x/pkg/util/billing"
)

// https://help.aliyun.com/zh/ecs/developer-reference/api-ecs-2014-05-26-describerenewalprice

type SDescribeRenewalPriceOptions struct {
	ResourceId       string
	ResourceType     string
	Duration         string // e.g. 1M, 1Y
	ExpectedRenewDay int
}

func parseRenewalDuration(duration string) (int, string, error) {
	if len(duration) == 0 {
		return 0, "", nil
	}
	bc, err := billing.ParseBillingCycle(duration)
	if err != nil {
		return 0, "", errors.Wrapf(err, "invalid duration %s, expect 1M or 1Y", duration)
	}
	switch bc.Unit {
	case billing.BillingCycleMonth:
		if bc.Count < 1 || bc.Count > 9 {
			return 0, "", errors.Errorf("invalid duration %s, month period must be 1-9", duration)
		}
		return bc.Count, "Month", nil
	case billing.BillingCycleYear:
		if bc.Count < 1 || bc.Count > 3 {
			return 0, "", errors.Errorf("invalid duration %s, year period must be 1-3", duration)
		}
		return bc.Count, "Year", nil
	default:
		return 0, "", errors.Errorf("invalid duration %s, expect 1M or 1Y", duration)
	}
}

type SRenewalPriceRule struct {
	Description string
	RuleId      int64
}

type SRenewalPriceDetail struct {
	Resource      string
	OriginalPrice float64
	DiscountPrice float64
	TradePrice    float64
	SubRules      struct {
		Rule []SRenewalPriceRule
	}
}

type SRenewalPrice struct {
	OriginalPrice float64
	DiscountPrice float64
	Currency      string
	TradePrice    float64
	DetailInfos   struct {
		DetailInfo []SRenewalPriceDetail
	}
}

type SMarketplaceImagePrice struct {
	Currency      string
	OriginalPrice float64
	DiscountPrice float64
	TradePrice    float64
}

type SRenewalRelatedPrice struct {
	MarketplaceImagePrice SMarketplaceImagePrice
}

type SRenewalPriceInfo struct {
	Price SRenewalPrice
	Rules struct {
		Rule []SRenewalPriceRule
	}
	RelatedPrice SRenewalRelatedPrice
}

func (region *SRegion) DescribeRenewalPrice(opts *SDescribeRenewalPriceOptions) (*SRenewalPriceInfo, error) {
	if opts == nil || len(opts.ResourceId) == 0 {
		return nil, errors.Error("missing resource id")
	}
	if len(opts.Duration) > 0 && opts.ExpectedRenewDay > 0 {
		return nil, errors.Error("Duration and ExpectedRenewDay cannot be set at the same time")
	}

	period, priceUnit, err := parseRenewalDuration(opts.Duration)
	if err != nil {
		return nil, err
	}

	params := map[string]string{
		"RegionId":   region.RegionId,
		"ResourceId": opts.ResourceId,
	}
	if len(opts.ResourceType) > 0 {
		params["ResourceType"] = opts.ResourceType
	}
	if opts.ExpectedRenewDay > 0 {
		params["ExpectedRenewDay"] = strconv.Itoa(opts.ExpectedRenewDay)
	} else {
		if period > 0 {
			params["Period"] = strconv.Itoa(period)
		}
		if len(priceUnit) > 0 {
			params["PriceUnit"] = priceUnit
		}
	}

	resp, err := region.ecsRequest("DescribeRenewalPrice", params)
	if err != nil {
		return nil, errors.Wrap(err, "DescribeRenewalPrice")
	}

	info := SRenewalPriceInfo{}
	err = resp.Unmarshal(&info, "PriceInfo")
	if err != nil {
		return nil, errors.Wrap(err, "resp.Unmarshal")
	}
	return &info, nil
}

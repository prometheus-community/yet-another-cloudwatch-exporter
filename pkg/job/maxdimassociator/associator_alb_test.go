// Copyright The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package maxdimassociator

import (
	"testing"

	"github.com/grafana/regexp"
	"github.com/prometheus/common/promslog"
	"github.com/stretchr/testify/require"

	"github.com/prometheus-community/yet-another-cloudwatch-exporter/pkg/model"
)

func TestAssociatorSkipsUnmatchedTargetGroupWhenOnlyALBsMatch(t *testing.T) {
	regexps := []model.DimensionsRegexp{
		{
			Regexp:          regexp.MustCompile(`:loadbalancer/(?P<LoadBalancer>[^/]+/[^/]+/[^/]+)$`),
			DimensionsNames: []string{"LoadBalancer"},
		},
		{
			Regexp:          regexp.MustCompile(`:(?P<TargetGroup>targetgroup/[^/]+/[^/]+)$`),
			DimensionsNames: []string{"TargetGroup"},
		},
	}

	albResource := &model.TaggedResource{
		ARN:       "arn:aws:elasticloadbalancing:ap-northeast-2:123456789012:loadbalancer/app/my-alb/1234567890abcdef",
		Namespace: "AWS/ApplicationELB",
		Region:    "ap-northeast-2",
	}

	// Only ALBs matched searchTags; no TargetGroups matched.
	assoc := NewAssociator(promslog.NewNopLogger(), regexps, []*model.TaggedResource{albResource})

	// Metric with only TargetGroup dimension must be skipped instead of emitted as global.
	res, skip := assoc.AssociateMetricToResource(&model.Metric{
		Namespace:  "AWS/ApplicationELB",
		MetricName: "RequestCountPerTarget",
		Dimensions: []model.Dimension{
			{Name: "TargetGroup", Value: "targetgroup/untagged-tg/abcdef1234567890"},
		},
	})
	require.True(t, skip)
	require.Nil(t, res)

	// Metric with both LoadBalancer and TargetGroup still matches the tagged ALB.
	res, skip = assoc.AssociateMetricToResource(&model.Metric{
		Namespace:  "AWS/ApplicationELB",
		MetricName: "RequestCountPerTarget",
		Dimensions: []model.Dimension{
			{Name: "LoadBalancer", Value: "app/my-alb/1234567890abcdef"},
			{Name: "TargetGroup", Value: "targetgroup/tg-on-tagged-alb/abcdef1234567890"},
		},
	})
	require.False(t, skip)
	require.Equal(t, albResource, res)

	// Metric with no dimensions stays global.
	res, skip = assoc.AssociateMetricToResource(&model.Metric{
		Namespace:  "AWS/ApplicationELB",
		MetricName: "GlobalMetric",
	})
	require.False(t, skip)
	require.Nil(t, res)
}

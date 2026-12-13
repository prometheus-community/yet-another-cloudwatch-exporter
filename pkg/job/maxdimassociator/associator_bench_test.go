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
	"fmt"
	"testing"

	"github.com/prometheus/common/promslog"
	"github.com/stretchr/testify/require"

	"github.com/prometheus-community/yet-another-cloudwatch-exporter/pkg/config"
	"github.com/prometheus-community/yet-another-cloudwatch-exporter/pkg/model"
)

// benchmarkResources builds count resources for a namespace out of ARN templates.
// Every %d in a template is replaced by the resource number.
func benchmarkResources(namespace string, count int, templates ...string) []*model.TaggedResource {
	resources := make([]*model.TaggedResource, 0, count)
	for i := 0; i < count; i++ {
		tmpl := templates[i%len(templates)]
		resources = append(resources, &model.TaggedResource{
			Namespace: namespace,
			ARN:       fmt.Sprintf(tmpl, i, i),
		})
	}
	return resources
}

// BenchmarkNewAssociator measures building the associator for a discovery job,
// which runs every ARN regexp of a namespace over all the resources the Tagging API returned.
func BenchmarkNewAssociator(b *testing.B) {
	benchmarks := []struct {
		namespace string
		resources []*model.TaggedResource
	}{
		{"AWS/EC2", benchmarkResources("AWS/EC2", 5000, "arn:aws:ec2:us-east-1:123456789012:instance/i-%016x")},
		{"AWS/ECS", benchmarkResources("AWS/ECS", 5000,
			"arn:aws:ecs:us-east-1:123456789012:cluster/cluster-%d",
			"arn:aws:ecs:us-east-1:123456789012:service/cluster-%d/service-%d")},
		{"AWS/RDS", benchmarkResources("AWS/RDS", 5000,
			"arn:aws:rds:us-east-1:123456789012:db:database-%d",
			"arn:aws:rds:us-east-1:123456789012:cluster:cluster-%d")},
		{"AWS/ApplicationELB", benchmarkResources("AWS/ApplicationELB", 5000,
			"arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/lb-%d/50dc6c495c0c9188",
			"arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/tg-%d/73e2d6bc24d8a067")},
		{"AWS/SQS", benchmarkResources("AWS/SQS", 5000, "arn:aws:sqs:us-east-1:123456789012:queue-%d")},
		{"AWS/Lambda", benchmarkResources("AWS/Lambda", 5000, "arn:aws:lambda:us-east-1:123456789012:function:fn-%d")},
		{"AWS/ApiGateway", benchmarkResources("AWS/ApiGateway", 5000,
			"arn:aws:apigateway:us-east-1::/restapis/api%d",
			"arn:aws:apigateway:us-east-1::/restapis/api%d/stages/prod",
			"arn:aws:apigateway:us-east-1::/apis/http%d",
			"arn:aws:apigateway:us-east-1::/apis/http%d/stages/dev")},
	}

	logger := promslog.NewNopLogger()

	for _, bm := range benchmarks {
		matchers := config.SupportedServices.GetService(bm.namespace).ToModelDimensionsRegexp()

		// the same dimensions with the matcher removed, so that the regexp does the work
		regexpOnly := make([]model.DimensionsRegexp, len(matchers))
		for i, dr := range matchers {
			regexpOnly[i] = model.DimensionsRegexp{Regexp: dr.Regexp, DimensionsNames: dr.DimensionsNames}
		}

		b.Run(bm.namespace+"/regexp", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				NewAssociator(logger, regexpOnly, bm.resources)
			}
		})
		b.Run(bm.namespace+"/matcher", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				NewAssociator(logger, matchers, bm.resources)
			}
		})
	}
}

// TestAssociatorMatchersAgreeWithRegexps builds associators with and without the
// fast matchers over a mixed set of resources and checks that they associate
// metrics in the same way.
func TestAssociatorMatchersAgreeWithRegexps(t *testing.T) {
	resources := benchmarkResources("AWS/ECS", 40,
		"arn:aws:ecs:us-east-1:123456789012:cluster/cluster-%d",
		"arn:aws:ecs:us-east-1:123456789012:service/cluster-%d/service-%d",
		"arn:aws:ecs:us-east-1:123456789012:task/cluster-%d/%d")
	logger := promslog.NewNopLogger()

	matchers := config.SupportedServices.GetService("AWS/ECS").ToModelDimensionsRegexp()
	regexpOnly := make([]model.DimensionsRegexp, len(matchers))
	for i, dr := range matchers {
		regexpOnly[i] = model.DimensionsRegexp{Regexp: dr.Regexp, DimensionsNames: dr.DimensionsNames}
	}

	fast := NewAssociator(logger, matchers, resources)
	slow := NewAssociator(logger, regexpOnly, resources)

	metrics := []*model.Metric{
		{Namespace: "AWS/ECS", Dimensions: []model.Dimension{{Name: "ClusterName", Value: "cluster-0"}}},
		{Namespace: "AWS/ECS", Dimensions: []model.Dimension{{Name: "ClusterName", Value: "cluster-1"}, {Name: "ServiceName", Value: "service-1"}}},
		{Namespace: "AWS/ECS", Dimensions: []model.Dimension{{Name: "ClusterName", Value: "cluster-9"}, {Name: "ServiceName", Value: "nope"}}},
		{Namespace: "AWS/ECS", Dimensions: []model.Dimension{{Name: "ClusterName", Value: "missing"}}},
		{Namespace: "AWS/ECS", Dimensions: []model.Dimension{{Name: "Other", Value: "x"}}},
		{Namespace: "AWS/ECS"},
	}

	for _, m := range metrics {
		wantRes, wantSkip := slow.AssociateMetricToResource(m)
		gotRes, gotSkip := fast.AssociateMetricToResource(m)
		require.Equal(t, wantSkip, gotSkip, "metric %v", m.Dimensions)
		require.Equal(t, wantRes, gotRes, "metric %v", m.Dimensions)
	}
}

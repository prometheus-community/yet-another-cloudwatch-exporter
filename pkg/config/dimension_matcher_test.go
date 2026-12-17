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
package config

import (
	"strings"
	"testing"

	"github.com/grafana/regexp"
	"github.com/stretchr/testify/require"

	"github.com/prometheus-community/yet-another-cloudwatch-exporter/pkg/model"
)

// trickyARNs are inputs meant to trip up a hand written matcher: nested slashes
// and colons, empty segments, trailing separators, newlines and non ASCII text.
var trickyARNs = []string{
	"",
	"arn",
	":",
	"/",
	"::",
	":cluster/",
	":cluster//",
	":cluster/a/b/c",
	"arn:aws:ecs:us-east-1:123456789012:cluster/",
	"arn:aws:ecs:us-east-1:123456789012:cluster//double",
	"arn:aws:ecs:us-east-1:123456789012:cluster/a/b",
	"arn:aws:ecs:us-east-1:123456789012:service//svc",
	"arn:aws:ecs:us-east-1:123456789012:service/c/",
	"arn:aws:ecs:us-east-1:123456789012:service/c/s/extra",
	"arn:aws:ecs:us-east-1:123456789012:cluster/a:b",
	"arn:aws:ecs:us-east-1:123456789012:cluster/name\nwith-newline",
	"arn:aws:ecs:us-east-1:123456789012:cluster/name\n",
	"arn:aws:logs:us-east-1:123456789012:log-group:/with/slashes:and:colons:*",
	"arn:aws:logs:us-east-1:123456789012:log-group:",
	"arn:aws:logs:us-east-1:123456789012:log-group:line1\nline2",
	"arn:aws:lambda:us-east-1:123456789012:function:fn:1:2",
	"arn:aws:lambda:us-east-1:123456789012:function:",
	"arn:aws:s3:::",
	"arn:aws:s3:::bucket/with/slash",
	"arn:aws:sns:::topic",
	"arn:aws:sqs:us-east-1:123456789012:q:",
	"arn:aws:ec2:us-east-1:123456789012:transit-gateway-attachment/",
	"arn:aws:ec2:us-east-1:123456789012:///",
	"arn:aws:ec2:us-east-1:123456789012:capacity-reservation/cr-1",
	"arn:aws:ec2:us-east-1:123456789012:capacity-reservation/",
	"arn:aws:events:us-east-1:123456789012:rule/aws.partner/a/b/c/rule",
	"arn:aws:events:us-east-1:123456789012:rule/awsXpartner/a/b",
	"arn:aws:events:us-east-1:123456789012:rule/bus/rule/with/slashes",
	"arn:aws:mediaconnect:us-east-1:123456789012:flow:id:name:flow:again",
	"arn:aws:mediaconvert:us-east-1:123456789012:queues/",
	"queues/mediaconvert:x:y:",
	"::mediaconvert::queues/",
	"arn:aws:globalaccelerator::123456789012:accelerator/a/listener/l/endpoint-group/",
	"arn:aws:globalaccelerator::123456789012:accelerator/a/listener/l/endpoint-group/g/h",
	"arn:aws:apigateway:us-east-1::/restapis/a/stages/",
	"arn:aws:apigateway:us-east-1::/restapis//stages/s",
	"sgw-1/",
	"/gateway-name",
	"sgw-1/name:with:colons",
	"a/b/c/d",
	"arn:aws:cassandra:us-east-1:123456789012:/keyspace/k/",
	"arn:aws:cassandra:us-east-1:123456789012:/keyspace//table/t",
	"arn:aws:s3:::bücher-日本語",
	"arn:aws:ecs:us-east-1:123456789012:cluster/ü/日",
	"arn:aws:ecs:us-east-1:123456789012:cluster/\xff\xfe",
	"arn:aws:ecs:us-east-1:123456789012:cluster/ok\xc3",
	"\xc3\x28",
	strings.Repeat(":", 600),
	strings.Repeat("/", 600),
	strings.Repeat(":a", 400) + ":mediaconvert:" + strings.Repeat(":b", 400),
	strings.Repeat(":x/", 300) + "queues/",
	"arn:aws:logs:us-east-1:123456789012:log-group:" + strings.Repeat("g/", 500),
}

// allFixtureARNs returns every fixture ARN plus the tricky ones.
func allFixtureARNs() []string {
	arns := append([]string{}, trickyARNs...)
	for _, svc := range SupportedServices {
		arns = append(arns, arnFixtures[svc.Namespace]...)
	}
	return arns
}

// TestArnFixturesCoverEveryRegexp makes sure the fixtures stay in sync with services.go.
func TestArnFixturesCoverEveryRegexp(t *testing.T) {
	for _, svc := range SupportedServices {
		if len(svc.DimensionRegexps) == 0 {
			continue
		}
		fixtures := arnFixtures[svc.Namespace]
		if len(fixtures) == 0 {
			// Services added later may not have fixtures yet. They simply
			// aren't covered by the parity tests until someone adds them.
			t.Logf("no ARN fixtures for namespace %s", svc.Namespace)
			continue
		}

		for _, re := range svc.DimensionRegexps {
			matched := false
			for _, arn := range fixtures {
				if re.MatchString(arn) {
					matched = true
					break
				}
			}
			require.True(t, matched, "no fixture of %s matches %s", svc.Namespace, re.String())
		}
	}

	known := map[string]struct{}{}
	for _, svc := range SupportedServices {
		known[svc.Namespace] = struct{}{}
	}
	for ns := range arnFixtures {
		require.Contains(t, known, ns, "fixtures for unknown namespace")
	}
}

// TestDimensionMatcherParity checks that, for every regexp of every service, the
// matcher and the regexp agree on every ARN we know about, including the ARNs of
// other services. Both the dimension values and the nil result for a non match
// have to be identical.
func TestDimensionMatcherParity(t *testing.T) {
	arns := allFixtureARNs()

	for _, svc := range SupportedServices {
		for _, re := range svc.DimensionRegexps {
			m := newDimensionMatcher(re)

			t.Run(svc.Namespace+"/"+re.String(), func(t *testing.T) {
				for _, arn := range arns {
					require.Equal(t, re.FindStringSubmatch(arn), m.FindStringSubmatch(arn), "arn %q", arn)
				}
			})
		}
	}
}

// TestToModelDimensionsRegexpMatchers checks the model objects built for every service.
func TestToModelDimensionsRegexpMatchers(t *testing.T) {
	arns := allFixtureARNs()

	for _, svc := range SupportedServices {
		drs := svc.ToModelDimensionsRegexp()
		require.Len(t, drs, len(svc.DimensionRegexps))

		for i, dr := range drs {
			require.Same(t, svc.DimensionRegexps[i], dr.Regexp)
			require.NotNil(t, dr.Matcher)
			require.Len(t, dr.DimensionsNames, svc.DimensionRegexps[i].NumSubexp())

			for _, arn := range arns {
				got := dr.FindStringSubmatch(arn)
				want := dr.Regexp.FindStringSubmatch(arn)
				require.Equal(t, want, got, "namespace %s arn %q", svc.Namespace, arn)
			}
		}
	}
}

// TestDimensionMatcherExtractsValues pins down a few extractions by hand, so that
// parity with the regexp isn't the only thing the matcher is held to.
func TestDimensionMatcherExtractsValues(t *testing.T) {
	tests := []struct {
		namespace string
		arn       string
		// want holds the dimension values of the first regexp that matches
		want []string
	}{
		{"AWS/ECS", "arn:aws:ecs:us-east-1:123456789012:cluster/my-cluster", []string{"my-cluster"}},
		{"AWS/ECS", "arn:aws:ecs:us-east-1:123456789012:service/my-cluster/my-service", []string{"my-cluster", "my-service"}},
		{"AWS/ECS", "arn:aws:ecs:us-east-1:123456789012:service/legacy-service", nil},
		{"AWS/Lambda", "arn:aws:lambda:us-east-1:123456789012:function:fn:PROD", []string{"fn:PROD"}},
		{"AWS/S3", "arn:aws:s3:::my-bucket", []string{"my-bucket"}},
		{"AWS/SQS", "arn:aws:sqs:us-east-1:123456789012:my-queue.fifo", []string{"my-queue.fifo"}},
		{"AWS/Logs", "arn:aws:logs:us-east-1:123456789012:log-group:/aws/lambda/fn:*", []string{"/aws/lambda/fn:*"}},
		{"AWS/ApplicationELB", "arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/tg/73e2d6bc24d8a067", []string{"targetgroup/tg/73e2d6bc24d8a067"}},
		{"AWS/ApiGateway", "arn:aws:apigateway:us-east-1::/restapis/abc/stages/prod", []string{"abc", "prod"}},
		{"AWS/GlobalAccelerator", "arn:aws:globalaccelerator::123456789012:accelerator/a/listener/l/endpoint-group/g", []string{"a", "l", "g"}},
		{"AWS/DMS", "arn:aws:dms:us-east-1:123456789012:rep:REP/inst", []string{"inst"}},
		{"AWS/EC2CapacityReservations", "arn:aws:ec2:us-east-1:123456789012:capacity-reservation/", []string{""}},
		{"AWS/EC2CapacityReservations", "arn:aws:ec2:us-east-1:123456789012:capacity-reservation/cr-1", nil},
		{"AWS/StorageGateway", "sgw-1/my-gateway", []string{"sgw-1", "my-gateway"}},
		{"AWS/MediaConvert", "arn:aws:mediaconvert:us-east-1:123456789012:queues/Default", []string{"arn:aws:mediaconvert:us-east-1:123456789012:queues/Default"}},
		{"AWS/Events", "arn:aws:events:us-east-1:123456789012:rule/aws.partner/example.com/1234/my-bus/my-rule", []string{"example.com/1234/my-bus", "my-rule"}},
	}

	for _, tt := range tests {
		t.Run(tt.namespace+"/"+tt.arn, func(t *testing.T) {
			svc := SupportedServices.GetService(tt.namespace)
			require.NotNil(t, svc)

			var got []string
			for _, dr := range svc.ToModelDimensionsRegexp() {
				if match := dr.FindStringSubmatch(tt.arn); match != nil {
					got = match[1:]
					break
				}
			}
			require.Equal(t, tt.want, got)
		})
	}
}

// TestSupportedServicesUseFastMatchers guards against a pattern silently losing
// the fast path. Only the patterns listed here are allowed to use the regexp.
func TestSupportedServicesUseFastMatchers(t *testing.T) {
	// "." in "aws.partner" is a wildcard for the regexp, which dimensionMatcher doesn't model.
	allowedRegexpOnly := map[string]struct{}{
		`:rule/aws.partner/(?P<EventBusName>.+)/(?P<RuleName>[^/]+)$`: {},
	}

	for _, svc := range SupportedServices {
		for _, re := range svc.DimensionRegexps {
			_, allowed := allowedRegexpOnly[re.String()]
			compiled := compileDimensionMatcher(re) != nil
			require.Equal(t, !allowed, compiled, "namespace %s regexp %s", svc.Namespace, re.String())
		}
	}
}

func TestCompileDimensionMatcher(t *testing.T) {
	tests := []struct {
		pattern   string
		supported bool
	}{
		{`:cluster/(?P<Name>[^/]+)`, true},
		{`:cluster/(?P<Name>[^/]+)$`, true},
		{`^(?P<A>[^:/]+)/(?P<B>[^:]+)$`, true},
		{`(?P<Arn>.*)`, true},
		{`(?P<Arn>.+)`, true},
		{`(?P<Empty>)$`, true},
		{`^(?P<Flow>.*:flow:.*)$`, true},
		{`(?P<A>[^/]*)x`, true},
		// no named group at all
		{`:cluster/[^/]+`, false},
		// unnamed group
		{`:cluster/([^/]+)`, false},
		// alternation, optional parts, bounded repeats, classes, escapes
		{`(?P<A>a|b)`, false},
		{`(?P<A>[^/]+)?`, false},
		{`(?P<A>[^/]{2})`, false},
		{`(?P<A>[a-z]+)`, false},
		// a range inside a negated class
		{`(?P<A>[^a-z]+)`, false},
		{`(?P<A>[^a-]+)`, false},
		{`(?P<A>\d+)`, false},
		{`a\.b(?P<A>[^/]+)`, false},
		// a bare dot is a wildcard
		{`a.b(?P<A>[^/]+)`, false},
		// lazy and possessive quantifiers
		{`(?P<A>.+?)x`, false},
		// anchors in the middle
		{`(?P<A>[^/]+)$x`, false},
		{`x^(?P<A>[^/]+)`, false},
		// $ inside a group
		{`(?P<A>[^/]+$)`, false},
		// nested group
		{`(?P<A>(?P<B>[^/]+))`, false},
		// flags
		{`(?i)(?P<A>[^/]+)`, false},
		// non ASCII excluded characters or literals
		{"(?P<A>[^ü]+)", false},
		{"ü(?P<A>[^/]+)", false},
		// too many groups
		{`(?P<A>[^/]+)(?P<B>[^/]+)(?P<C>[^/]+)(?P<D>[^/]+)(?P<E>[^/]+)(?P<F>[^/]+)(?P<G>[^/]+)(?P<H>[^/]+)(?P<I>[^/]+)`, false},
	}

	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			re := regexp.MustCompile(tt.pattern)
			m := compileDimensionMatcher(re)
			require.Equal(t, tt.supported, m != nil)

			// either way the caller gets something that behaves like the regexp
			got := newDimensionMatcher(re)
			if tt.supported {
				require.IsType(t, &dimensionMatcher{}, got)
			} else {
				require.Same(t, re, got)
			}
		})
	}
}

// TestDimensionMatcherSemantics compares synthetic patterns with the regexp, to
// cover combinations that the AWS patterns don't use: backtracking runs, leftmost
// match selection, unanchored runs and several groups.
func TestDimensionMatcherSemantics(t *testing.T) {
	patterns := []string{
		`(?P<A>[^/]+)/(?P<B>[^/]+)`,
		`(?P<A>.*)/(?P<B>.*)`,
		`(?P<A>.+):(?P<B>.+)$`,
		`(?P<A>.*):(?P<B>[^:]*)$`,
		`^(?P<A>[^:]*):(?P<B>.*)$`,
		`x(?P<A>[^x]*)x`,
		`(?P<A>[^x]*)x(?P<B>[^y]*)y`,
		`ab(?P<A>.*)ab`,
		`(?P<A>.*)ab(?P<B>.*)ab`,
		`:(?P<A>[^:]+):(?P<B>[^:]+):`,
		`(?P<A>[^ab]+)(?P<B>[^b]+)b`,
		`(?P<A>)(?P<B>.*)`,
		`^(?P<A>.*)$`,
		`a(?P<A>.+)$`,
		`(?P<A>[^/]*)$`,
	}
	inputs := []string{
		"", "a", "ab", "abab", "ababab", "x", "xx", "xxx", "xyxy", "axbxcy", "a/b", "a/b/c", "/", "//", "a//b",
		"a:b", "a:b:c", ":a:b:", "::", ":a:b:c:d:", "abxab", "ab\nab", "a\nb/c", "a/b\nc", "x\nx",
		"café/x", "日/本", "bb", "abab:ab", strings.Repeat("a", 50), strings.Repeat("ab", 40),
		strings.Repeat("x", 80) + "y",
	}

	for _, p := range patterns {
		re := regexp.MustCompile(p)
		m := compileDimensionMatcher(re)
		require.NotNil(t, m, "pattern %s must compile", p)

		for _, in := range inputs {
			require.Equal(t, re.FindStringSubmatch(in), m.FindStringSubmatch(in), "pattern %s input %q", p, in)
		}
	}
}

// TestDimensionMatcherBudgetFallback uses an input that would make the backtracking
// explode, and checks that the answer still equals the regexp's.
func TestDimensionMatcherBudgetFallback(t *testing.T) {
	re := regexp.MustCompile(`(?P<A>.*a.*a.*a.*a.*a.*a)$`)
	m := compileDimensionMatcher(re)
	require.NotNil(t, m)

	for _, in := range []string{
		strings.Repeat("a", 300) + "b",
		strings.Repeat("a", 300),
		strings.Repeat("ab", 150),
	} {
		require.Equal(t, re.FindStringSubmatch(in), m.FindStringSubmatch(in))
	}
}

func TestDimensionsRegexpFindStringSubmatch(t *testing.T) {
	re := regexp.MustCompile(`:cluster/(?P<ClusterName>[^/]+)$`)
	arn := "arn:aws:ecs:us-east-1:123456789012:cluster/c1"

	// without a matcher, e.g. a DimensionsRegexp built by hand
	plain := model.DimensionsRegexp{Regexp: re, DimensionsNames: []string{"ClusterName"}}
	require.Equal(t, []string{":cluster/c1", "c1"}, plain.FindStringSubmatch(arn))
	require.Nil(t, plain.FindStringSubmatch("arn:aws:ecs:us-east-1:123456789012:service/c1"))

	// with a matcher
	fast := model.DimensionsRegexp{Regexp: re, DimensionsNames: []string{"ClusterName"}, Matcher: newDimensionMatcher(re)}
	require.Equal(t, plain.FindStringSubmatch(arn), fast.FindStringSubmatch(arn))
	require.Nil(t, fast.FindStringSubmatch("arn:aws:ecs:us-east-1:123456789012:service/c1"))

	// a matcher takes precedence over the regexp
	stub := model.DimensionsRegexp{Regexp: re, Matcher: stubMatcher{}}
	require.Equal(t, []string{"stub"}, stub.FindStringSubmatch(arn))
}

type stubMatcher struct{}

func (stubMatcher) FindStringSubmatch(string) []string { return []string{"stub"} }

func FuzzDimensionMatcher(f *testing.F) {
	for _, arn := range allFixtureARNs() {
		f.Add(arn)
	}

	type pair struct {
		re *regexp.Regexp
		m  *dimensionMatcher
	}
	var pairs []pair
	for _, svc := range SupportedServices {
		for _, re := range svc.DimensionRegexps {
			if m := compileDimensionMatcher(re); m != nil {
				pairs = append(pairs, pair{re, m})
			}
		}
	}

	f.Fuzz(func(t *testing.T, arn string) {
		for _, p := range pairs {
			if want, got := p.re.FindStringSubmatch(arn), p.m.FindStringSubmatch(arn); !equalStrings(want, got) {
				t.Fatalf("regexp %s arn %q: regexp %q, matcher %q", p.re.String(), arn, want, got)
			}
		}
	})
}

func equalStrings(a, b []string) bool {
	if (a == nil) != (b == nil) || len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// BenchmarkDimensionExtraction runs every regexp of a service over the service's
// ARN fixtures, stopping at the first one that matches, which is what the associator does
// for each resource.
func BenchmarkDimensionExtraction(b *testing.B) {
	for _, svc := range SupportedServices {
		if len(svc.DimensionRegexps) == 0 {
			continue
		}
		arns := arnFixtures[svc.Namespace]
		drs := svc.ToModelDimensionsRegexp()

		b.Run("regexp/"+svc.Namespace, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				for _, arn := range arns {
					for _, dr := range drs {
						if dr.Regexp.FindStringSubmatch(arn) != nil {
							break
						}
					}
				}
			}
		})

		b.Run("matcher/"+svc.Namespace, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				for _, arn := range arns {
					for _, dr := range drs {
						if dr.FindStringSubmatch(arn) != nil {
							break
						}
					}
				}
			}
		})
	}
}

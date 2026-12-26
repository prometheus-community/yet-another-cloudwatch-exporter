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
package clients

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
	"unsafe"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/amp"
	"github.com/aws/aws-sdk-go-v2/service/apigateway"
	"github.com/aws/aws-sdk-go-v2/service/apigatewayv2"
	"github.com/aws/aws-sdk-go-v2/service/autoscaling"
	"github.com/aws/aws-sdk-go-v2/service/databasemigrationservice"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/resourcegroupstaggingapi"
	"github.com/aws/aws-sdk-go-v2/service/storagegateway"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/prometheus/common/promslog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/atomic"

	cloudwatch_client "github.com/prometheus-community/yet-another-cloudwatch-exporter/pkg/clients/cloudwatch"
	"github.com/prometheus-community/yet-another-cloudwatch-exporter/pkg/model"
	"github.com/prometheus-community/yet-another-cloudwatch-exporter/pkg/promutil"
)

var jobsCfgWithDefaultRoleAndRegion1 = model.JobsConfig{
	DiscoveryJobs: []model.DiscoveryJob{
		{
			Roles:   []model.Role{{}},
			Regions: []string{"region1"},
		},
	},
}

func TestNewFactory_initializes_clients(t *testing.T) {
	role1 := model.Role{
		RoleArn:    "role1",
		ExternalID: "external1",
	}
	role2 := model.Role{
		RoleArn:    "role2",
		ExternalID: "external2",
	}
	role3 := model.Role{
		RoleArn:    "role3",
		ExternalID: "external3",
	}

	region1 := "region1"
	region2 := "region2"
	region3 := "region3"
	tests := []struct {
		name       string
		jobsCfg    model.JobsConfig
		onlyStatic *bool
	}{
		{
			name: "from discovery config",
			jobsCfg: model.JobsConfig{
				DiscoveryJobs: []model.DiscoveryJob{{
					Regions: []string{region1, region2, region3},
					Roles:   []model.Role{defaultRole, role1, role2, role3},
				}},
			},
			onlyStatic: aws.Bool(false),
		},
		{
			name: "from static config",
			jobsCfg: model.JobsConfig{
				StaticJobs: []model.StaticJob{{
					Regions: []string{region1, region2, region3},
					Roles:   []model.Role{defaultRole, role1, role2, role3},
				}},
			},
			onlyStatic: aws.Bool(true),
		},
		{
			name: "from custom config",
			jobsCfg: model.JobsConfig{
				CustomNamespaceJobs: []model.CustomNamespaceJob{{
					Regions: []string{region1, region2, region3},
					Roles:   []model.Role{defaultRole, role1, role2, role3},
				}},
			},
			onlyStatic: aws.Bool(true),
		},
		{
			name: "from all configs",
			jobsCfg: model.JobsConfig{
				DiscoveryJobs: []model.DiscoveryJob{{
					Regions: []string{region1, region2},
					Roles:   []model.Role{defaultRole, role1, role2},
				}},
				StaticJobs: []model.StaticJob{{
					Regions: []string{region2, region3},
					Roles:   []model.Role{defaultRole, role2, role3},
				}},
				CustomNamespaceJobs: []model.CustomNamespaceJob{{
					Regions: []string{region1, region3},
					Roles:   []model.Role{defaultRole, role1, role3},
				}},
			},
			onlyStatic: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			output, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), test.jobsCfg, false)
			require.NoError(t, err)

			assert.False(t, output.refreshed.Load())
			assert.False(t, output.cleared.Load())

			require.Len(t, output.clients, 4)
			assert.Contains(t, output.clients, defaultRole)
			assert.Contains(t, output.clients, role1)
			assert.Contains(t, output.clients, role2)
			assert.Contains(t, output.clients, role3)

			for role, regionalClients := range output.clients {
				require.Len(t, regionalClients, 3)

				assert.Contains(t, regionalClients, region1)
				assert.Contains(t, regionalClients, region2)
				assert.Contains(t, regionalClients, region3)

				for region, clients := range regionalClients {
					assert.NotNil(t, clients, "role %s region %s had nil clients", role, region)
					if test.onlyStatic != nil {
						assert.Equal(t, *test.onlyStatic, clients.onlyStatic, "role %s region %s had unexpected onlyStatic value", role, region)
					}

					assert.Equal(t, region, clients.awsConfig.Region)
				}
			}
		})
	}
}

func TestNewFactory_respects_stsregion(t *testing.T) {
	stsRegion := "custom-sts-region"
	cfg := model.JobsConfig{
		StsRegion: stsRegion,
		DiscoveryJobs: []model.DiscoveryJob{{
			Regions: []string{"region1"},
			Roles:   []model.Role{defaultRole},
		}},
	}

	output, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), cfg, false)
	require.NoError(t, err)
	require.Len(t, output.clients, 1)
	stsOptions := sts.Options{}
	output.stsOptions(&stsOptions)
	assert.Equal(t, stsRegion, stsOptions.Region)
}

func TestCachingFactory_Clear(t *testing.T) {
	cache := &CachingFactory{
		logger: promslog.NewNopLogger(),
		clients: map[model.Role]map[awsRegion]*cachedClients{
			defaultRole: {
				"region1": &cachedClients{
					awsConfig: nil,
					account:   testClient{},
				},
			},
		},
		refreshed: atomic.NewBool(true),
		cleared:   atomic.NewBool(false),
	}

	cache.Clear()
	assert.True(t, cache.cleared.Load())
	assert.False(t, cache.refreshed.Load())

	clients := cache.clients[defaultRole]["region1"]
	require.NotNil(t, clients)
	assert.Nil(t, clients.account)
}

func TestCachingFactory_Refresh(t *testing.T) {
	t.Run("creates all clients when config contains only discovery jobs", func(t *testing.T) {
		output, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfgWithDefaultRoleAndRegion1, false)
		require.NoError(t, err)

		output.Refresh()
		assert.False(t, output.cleared.Load())
		assert.True(t, output.refreshed.Load())

		clients := output.clients[defaultRole]["region1"]
		require.NotNil(t, clients)
		assert.NotNil(t, clients.account)
	})

	t.Run("does not create account when config is only static jobs", func(t *testing.T) {
		jobsCfg := model.JobsConfig{
			StaticJobs: []model.StaticJob{{
				Regions: []string{"region1"},
				Roles:   []model.Role{{}},
			}},
			CustomNamespaceJobs: []model.CustomNamespaceJob{{
				Regions: []string{"region1"},
				Roles:   []model.Role{{}},
			}},
		}

		output, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfg, false)
		require.NoError(t, err)

		output.Refresh()
		assert.False(t, output.cleared.Load())
		assert.True(t, output.refreshed.Load())

		clients := output.clients[defaultRole]["region1"]
		require.NotNil(t, clients)
		assert.Nil(t, clients.account)
	})
}

func TestCachingFactory_GetAccountClient(t *testing.T) {
	t.Run("refreshed cache does not create new client", func(t *testing.T) {
		jobsCfg := model.JobsConfig{
			DiscoveryJobs: []model.DiscoveryJob{{
				Roles:   []model.Role{{}},
				Regions: []string{"region1"},
			}},
		}

		output, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfg, false)
		require.NoError(t, err)

		output.Refresh()

		clients := output.clients[defaultRole]["region1"]
		require.NotNil(t, clients)
		assert.Equal(t, clients.account, output.GetAccountClient("region1", defaultRole))
	})

	t.Run("unrefreshed cache returns a client", func(t *testing.T) {
		jobsCfg := model.JobsConfig{
			DiscoveryJobs: []model.DiscoveryJob{{
				Roles:   []model.Role{{}},
				Regions: []string{"region1"},
			}},
		}

		output, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfg, false)
		require.NoError(t, err)

		clients := output.clients[defaultRole]["region1"]
		require.NotNil(t, clients)
		require.Nil(t, clients.account)

		client := output.GetAccountClient("region1", defaultRole)
		assert.Equal(t, clients.account, client)
	})
}

func TestCachingFactory_GetCloudwatchClient(t *testing.T) {
	t.Run("refreshed cache does not create new client", func(t *testing.T) {
		jobsCfg := model.JobsConfig{
			DiscoveryJobs: []model.DiscoveryJob{{
				Roles:   []model.Role{{}},
				Regions: []string{"region1"},
			}},
		}

		output, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfg, false)
		require.NoError(t, err)

		output.Refresh()

		clients := output.clients[defaultRole]["region1"]
		require.NotNil(t, clients)
		// Can't do equality comparison due to concurrency limiter
		assert.NotNil(t, output.GetCloudwatchClient("region1", defaultRole, cloudwatch_client.ConcurrencyConfig{SingleLimit: 1}))
	})

	t.Run("unrefreshed cache creates a new client", func(t *testing.T) {
		jobsCfg := model.JobsConfig{
			DiscoveryJobs: []model.DiscoveryJob{{
				Roles:   []model.Role{{}},
				Regions: []string{"region1"},
			}},
		}

		output, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfg, false)
		require.NoError(t, err)

		clients := output.clients[defaultRole]["region1"]
		require.NotNil(t, clients)

		assert.NotNil(t, output.GetCloudwatchClient("region1", defaultRole, cloudwatch_client.ConcurrencyConfig{SingleLimit: 1}))
	})
}

func TestCachingFactory_GetTaggingClient(t *testing.T) {
	t.Run("refreshed cache does not create new client", func(t *testing.T) {
		jobsCfg := model.JobsConfig{
			DiscoveryJobs: []model.DiscoveryJob{{
				Roles:   []model.Role{{}},
				Regions: []string{"region1"},
			}},
		}

		output, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfg, false)
		require.NoError(t, err)

		output.Refresh()

		clients := output.clients[defaultRole]["region1"]
		require.NotNil(t, clients)
		// Can't do equality comparison due to concurrency limiter
		assert.NotNil(t, output.GetTaggingClient("region1", defaultRole, 1))
	})

	t.Run("unrefreshed cache returns a client", func(t *testing.T) {
		jobsCfg := model.JobsConfig{
			DiscoveryJobs: []model.DiscoveryJob{{
				Roles:   []model.Role{{}},
				Regions: []string{"region1"},
			}},
		}

		output, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfg, false)
		require.NoError(t, err)

		clients := output.clients[defaultRole]["region1"]
		require.NotNil(t, clients)

		assert.NotNil(t, output.GetTaggingClient("region1", defaultRole, 1))
	})
}

func TestCachingFactory_createTaggingClient_DoesNotEnableFIPS(t *testing.T) {
	factory, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfgWithDefaultRoleAndRegion1, true)
	require.NoError(t, err)

	client := factory.createTaggingClient(factory.clients[defaultRole]["region1"].awsConfig)
	require.NotNil(t, client)

	options := getOptions[resourcegroupstaggingapi.Client, resourcegroupstaggingapi.Options](client)
	require.NotNil(t, options)

	assert.Equal(t, options.EndpointOptions.UseFIPSEndpoint, aws.FIPSEndpointStateUnset)
}

func TestCachingFactory_createAPIGatewayClient_EnablesFIPS(t *testing.T) {
	factory, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfgWithDefaultRoleAndRegion1, true)
	require.NoError(t, err)

	client := factory.createAPIGatewayClient(factory.clients[defaultRole]["region1"].awsConfig)
	require.NotNil(t, client)

	options := getOptions[apigateway.Client, apigateway.Options](client)
	require.NotNil(t, options)

	assert.Equal(t, options.EndpointOptions.UseFIPSEndpoint, aws.FIPSEndpointStateEnabled)
}

func TestCachingFactory_createAPIGatewayV2Client_EnablesFIPS(t *testing.T) {
	factory, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfgWithDefaultRoleAndRegion1, true)
	require.NoError(t, err)

	client := factory.createAPIGatewayV2Client(factory.clients[defaultRole]["region1"].awsConfig)
	require.NotNil(t, client)

	options := getOptions[apigatewayv2.Client, apigatewayv2.Options](client)
	require.NotNil(t, options)

	assert.Equal(t, options.EndpointOptions.UseFIPSEndpoint, aws.FIPSEndpointStateEnabled)
}

func TestCachingFactory_createAutoScalingClient_DoesNotEnableFIPS(t *testing.T) {
	factory, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfgWithDefaultRoleAndRegion1, true)
	require.NoError(t, err)

	client := factory.createAutoScalingClient(factory.clients[defaultRole]["region1"].awsConfig)
	require.NotNil(t, client)

	options := getOptions[autoscaling.Client, autoscaling.Options](client)
	require.NotNil(t, options)

	assert.Equal(t, options.EndpointOptions.UseFIPSEndpoint, aws.FIPSEndpointStateUnset)
}

func TestCachingFactory_createEC2Client_EnablesFIPS(t *testing.T) {
	factory, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfgWithDefaultRoleAndRegion1, true)
	require.NoError(t, err)

	client := factory.createEC2Client(factory.clients[defaultRole]["region1"].awsConfig)
	require.NotNil(t, client)

	options := getOptions[ec2.Client, ec2.Options](client)
	require.NotNil(t, options)

	assert.Equal(t, options.EndpointOptions.UseFIPSEndpoint, aws.FIPSEndpointStateEnabled)
}

func TestCachingFactory_createDMSClient_EnablesFIPS(t *testing.T) {
	factory, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfgWithDefaultRoleAndRegion1, true)
	require.NoError(t, err)

	client := factory.createDMSClient(factory.clients[defaultRole]["region1"].awsConfig)
	require.NotNil(t, client)

	options := getOptions[databasemigrationservice.Client, databasemigrationservice.Options](client)
	require.NotNil(t, options)

	assert.Equal(t, options.EndpointOptions.UseFIPSEndpoint, aws.FIPSEndpointStateEnabled)
}

func TestCachingFactory_createStorageGatewayClient_EnablesFIPS(t *testing.T) {
	factory, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfgWithDefaultRoleAndRegion1, true)
	require.NoError(t, err)

	client := factory.createStorageGatewayClient(factory.clients[defaultRole]["region1"].awsConfig)
	require.NotNil(t, client)

	options := getOptions[storagegateway.Client, storagegateway.Options](client)
	require.NotNil(t, options)

	assert.Equal(t, options.EndpointOptions.UseFIPSEndpoint, aws.FIPSEndpointStateEnabled)
}

func TestCachingFactory_createPrometheusClient_DoesNotEnableFIPS(t *testing.T) {
	factory, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfgWithDefaultRoleAndRegion1, true)
	require.NoError(t, err)

	client := factory.createPrometheusClient(factory.clients[defaultRole]["region1"].awsConfig)
	require.NotNil(t, client)

	options := getOptions[amp.Client, amp.Options](client)
	require.NotNil(t, options)

	assert.Equal(t, options.EndpointOptions.UseFIPSEndpoint, aws.FIPSEndpointStateUnset)
}

func TestRaceConditionRefreshClear(t *testing.T) {
	// Create a factory with the test config
	factory, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), model.JobsConfig{}, false)
	require.NoError(t, err)

	// Number of concurrent operations to perform
	iterations := 100

	// Use WaitGroup to synchronize goroutines
	var wg sync.WaitGroup
	wg.Add(iterations) // For both Refresh and Clear calls

	// Start function to run concurrent operations
	for i := 0; i < iterations; i++ {
		// Launch goroutine to call Refresh
		go func() {
			defer wg.Done()
			factory.Refresh()
			factory.Clear()
		}()
	}

	// Create a channel to signal completion
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	// Wait for either completion or timeout
	select {
	case <-done:
		// Test completed successfully
	case <-time.After(60 * time.Second):
		require.Fail(t, "Test timed out after 60 seconds")
	}
}

func TestAwsConfigForRegion_ConfiguresCredentialsCacheExpiryWindow(t *testing.T) {
	baseCfg := aws.Config{Region: "us-east-1"}
	role := model.Role{RoleArn: "arn:aws:iam::123456789012:role/test-role"}

	regionalCfg := awsConfigForRegion(role, &baseCfg, "us-west-2", func(_ *sts.Options) {})

	cache, ok := regionalCfg.Credentials.(*aws.CredentialsCache)
	require.True(t, ok, "expected assumed-role credentials to be wrapped in *aws.CredentialsCache")

	opts := getOptions[aws.CredentialsCache, aws.CredentialsCacheOptions](cache)
	assert.Equal(t, time.Minute, opts.ExpiryWindow)
	assert.Equal(t, 0.5, opts.ExpiryWindowJitterFrac)
}

func TestAwsConfigForRegion_RefreshesCredentialsBeforeExpiry(t *testing.T) {
	var calls atomic.Int32
	stsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := calls.Inc()
		// First token expires in 20s (still valid, but within the 30-60s proactive refresh window).
		// Second token expires in 15m (well outside the refresh window, so subsequent calls stay cached).
		expiry := time.Now().UTC().Add(15 * time.Minute)
		accessKey := "ASIASECOND0000000002"
		if n == 1 {
			expiry = time.Now().UTC().Add(20 * time.Second)
			accessKey = "ASIAFIRST00000000001"
		}
		w.Header().Set("Content-Type", "text/xml")
		_, _ = fmt.Fprintf(w, `<AssumeRoleResponse xmlns="https://sts.amazonaws.com/doc/2011-06-15/">
  <AssumeRoleResult>
    <Credentials>
      <AccessKeyId>%s</AccessKeyId>
      <SecretAccessKey>secret-%d</SecretAccessKey>
      <SessionToken>token-%d</SessionToken>
      <Expiration>%s</Expiration>
    </Credentials>
  </AssumeRoleResult>
</AssumeRoleResponse>`, accessKey, n, n, expiry.Format(time.RFC3339))
	}))
	defer stsServer.Close()

	baseCfg := aws.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("AKIASTATIC", "static-secret", ""),
	}
	role := model.Role{RoleArn: "arn:aws:iam::123456789012:role/test-role"}
	stsOpts := func(o *sts.Options) {
		o.BaseEndpoint = aws.String(stsServer.URL)
	}

	regionalCfg := awsConfigForRegion(role, &baseCfg, "us-west-2", stsOpts)

	// 1st Retrieve acquires the short-lived token (expires in 20s), which the cache marks
	// expired immediately after applying the 30-60s ExpiryWindow.
	creds1, err := regionalCfg.Credentials.Retrieve(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "ASIAFIRST00000000001", creds1.AccessKeyID)
	assert.Equal(t, int32(1), calls.Load())

	// 2nd Retrieve refreshes proactively before the 20s token actually expires.
	creds2, err := regionalCfg.Credentials.Retrieve(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "ASIASECOND0000000002", creds2.AccessKeyID)
	assert.Equal(t, int32(2), calls.Load())

	// 3rd Retrieve reuses the cached 15m token without calling STS again.
	creds3, err := regionalCfg.Credentials.Retrieve(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "ASIASECOND0000000002", creds3.AccessKeyID)
	assert.Equal(t, int32(2), calls.Load())
}

func TestNewFactory_ConfiguresBaseCredentialsCacheExpiryWindow(t *testing.T) {
	tokenPath := filepath.Join(t.TempDir(), "token")
	require.NoError(t, os.WriteFile(tokenPath, []byte("dummy-jwt-token"), 0o600))

	t.Setenv("AWS_ACCESS_KEY_ID", "")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "")
	t.Setenv("AWS_SESSION_TOKEN", "")
	t.Setenv("AWS_REGION", "us-east-1")
	t.Setenv("AWS_ROLE_ARN", "arn:aws:iam::123456789012:role/irsa-role")
	t.Setenv("AWS_WEB_IDENTITY_TOKEN_FILE", tokenPath)

	factory, err := NewFactory(promslog.NewNopLogger(), promutil.NewScrapeMetrics(nil), jobsCfgWithDefaultRoleAndRegion1, false)
	require.NoError(t, err)

	cache, ok := factory.clients[defaultRole]["region1"].awsConfig.Credentials.(*aws.CredentialsCache)
	require.True(t, ok, "expected base IRSA credentials to be wrapped in *aws.CredentialsCache")

	opts := getOptions[aws.CredentialsCache, aws.CredentialsCacheOptions](cache)
	assert.Equal(t, time.Minute, opts.ExpiryWindow)
	assert.Equal(t, 0.5, opts.ExpiryWindowJitterFrac)
}

// getOptions uses reflection to pull the unexported options field off of any AWS Client
// the options of the client carries around a lot of info about how the client will behave and is helpful for
// testing lower level sdk configuration
func getOptions[T any, V any](awsClient *T) V {
	field := reflect.ValueOf(awsClient).Elem().FieldByName("options")
	options := reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem().Interface().(V)
	return options
}

type testClient struct{}

func (t testClient) GetResources(_ context.Context, _ model.DiscoveryJob, _ string) ([]*model.TaggedResource, error) {
	return nil, nil
}

func (t testClient) GetAccount(_ context.Context) (string, error) {
	return "", nil
}

func (t testClient) GetAccountAlias(_ context.Context) (string, error) {
	return "", nil
}

func (t testClient) ListMetrics(_ context.Context, _ string, _ *model.MetricConfig, _ bool, _ func(page []*model.Metric)) error {
	return nil
}

func (t testClient) GetMetricData(_ context.Context, _ []*model.CloudwatchData, _ string, _ time.Time, _ time.Time) []cloudwatch_client.MetricDataResult {
	return nil
}

func (t testClient) GetMetricStatistics(_ context.Context, _ *slog.Logger, _ []model.Dimension, _ string, _ *model.MetricConfig) []*model.MetricStatisticsResult {
	return nil
}

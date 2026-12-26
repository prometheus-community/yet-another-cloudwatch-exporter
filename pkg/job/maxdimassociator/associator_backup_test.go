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

	"github.com/prometheus/common/promslog"
	"github.com/stretchr/testify/require"

	"github.com/prometheus-community/yet-another-cloudwatch-exporter/pkg/config"
	"github.com/prometheus-community/yet-another-cloudwatch-exporter/pkg/model"
)

var backupVaultSrc = &model.TaggedResource{
	ARN:       "arn:aws:backup:us-east-1:123456789012:backup-vault:vaultSrc",
	Namespace: "AWS/Backup",
	Region:    "us-east-1",
}

func TestAssociatorBackup(t *testing.T) {
	type args struct {
		dimensionRegexps []model.DimensionsRegexp
		resources        []*model.TaggedResource
		metric           *model.Metric
	}

	type testCase struct {
		name             string
		args             args
		expectedSkip     bool
		expectedResource *model.TaggedResource
	}

	backupRegexps := config.SupportedServices.GetService("AWS/Backup").ToModelDimensionsRegexp()

	testcases := []testCase{
		{
			name: "should match backup job metric for source vault in scraped region",
			args: args{
				dimensionRegexps: backupRegexps,
				resources:        []*model.TaggedResource{backupVaultSrc},
				metric: &model.Metric{
					MetricName: "NumberOfBackupJobsFailed",
					Namespace:  "AWS/Backup",
					Dimensions: []model.Dimension{
						{Name: "BackupVaultName", Value: "vaultSrc"},
					},
				},
			},
			expectedSkip:     false,
			expectedResource: backupVaultSrc,
		},
		{
			name: "should skip non-copy backup metric when vault is not in discovered resources",
			args: args{
				dimensionRegexps: backupRegexps,
				resources:        []*model.TaggedResource{backupVaultSrc},
				metric: &model.Metric{
					MetricName: "NumberOfBackupJobsFailed",
					Namespace:  "AWS/Backup",
					Dimensions: []model.Dimension{
						{Name: "BackupVaultName", Value: "unmatchedVault"},
					},
				},
			},
			expectedSkip:     true,
			expectedResource: nil,
		},
		{
			name: "should not skip NumberOfCopyJobsFailed emitted in source region for destination vault",
			args: args{
				dimensionRegexps: backupRegexps,
				resources:        []*model.TaggedResource{backupVaultSrc},
				metric: &model.Metric{
					MetricName: "NumberOfCopyJobsFailed",
					Namespace:  "AWS/Backup",
					Dimensions: []model.Dimension{
						{Name: "BackupVaultName", Value: "vaultDst"},
					},
				},
			},
			expectedSkip:     false,
			expectedResource: nil,
		},
		{
			name: "should not skip NumberOfCopyJobsFailed with BackupVaultName and ResourceType dimensions for destination vault",
			args: args{
				dimensionRegexps: backupRegexps,
				resources:        []*model.TaggedResource{backupVaultSrc},
				metric: &model.Metric{
					MetricName: "NumberOfCopyJobsFailed",
					Namespace:  "AWS/Backup",
					Dimensions: []model.Dimension{
						{Name: "BackupVaultName", Value: "vaultDst"},
						{Name: "ResourceType", Value: "RDS"},
					},
				},
			},
			expectedSkip:     false,
			expectedResource: nil,
		},
		{
			name: "should not skip NumberOfCopyJobsCompleted emitted in source region for destination vault",
			args: args{
				dimensionRegexps: backupRegexps,
				resources:        []*model.TaggedResource{backupVaultSrc},
				metric: &model.Metric{
					MetricName: "NumberOfCopyJobsCompleted",
					Namespace:  "AWS/Backup",
					Dimensions: []model.Dimension{
						{Name: "BackupVaultName", Value: "vaultDst"},
					},
				},
			},
			expectedSkip:     false,
			expectedResource: nil,
		},
		{
			name: "should still associate copy job metric when destination vault exists in scraped region",
			args: args{
				dimensionRegexps: backupRegexps,
				resources:        []*model.TaggedResource{backupVaultSrc},
				metric: &model.Metric{
					MetricName: "NumberOfCopyJobsCreated",
					Namespace:  "AWS/Backup",
					Dimensions: []model.Dimension{
						{Name: "BackupVaultName", Value: "vaultSrc"},
					},
				},
			},
			expectedSkip:     false,
			expectedResource: backupVaultSrc,
		},
		{
			name: "should not skip copy job metric with only ResourceType dimension",
			args: args{
				dimensionRegexps: backupRegexps,
				resources:        []*model.TaggedResource{backupVaultSrc},
				metric: &model.Metric{
					MetricName: "NumberOfCopyJobsRunning",
					Namespace:  "AWS/Backup",
					Dimensions: []model.Dimension{
						{Name: "ResourceType", Value: "S3"},
					},
				},
			},
			expectedSkip:     false,
			expectedResource: nil,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			associator := NewAssociator(promslog.NewNopLogger(), tc.args.dimensionRegexps, tc.args.resources)
			res, skip := associator.AssociateMetricToResource(tc.args.metric)
			require.Equal(t, tc.expectedSkip, skip)
			require.Equal(t, tc.expectedResource, res)
		})
	}
}

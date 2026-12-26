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
package account

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_GetAccountAlias_CachesAlias(t *testing.T) {
	var calls atomic.Int32
	c := &client{
		listAccountAliases: func(_ context.Context, _ *iam.ListAccountAliasesInput, _ ...func(*iam.Options)) (*iam.ListAccountAliasesOutput, error) {
			calls.Add(1)
			return &iam.ListAccountAliasesOutput{
				AccountAliases: []string{"my-account-alias"},
			}, nil
		},
	}

	for range 5 {
		alias, err := c.GetAccountAlias(context.Background())
		require.NoError(t, err)
		assert.Equal(t, "my-account-alias", alias)
	}
	assert.Equal(t, int32(1), calls.Load(), "expected ListAccountAliases to be called once")
}

func TestClient_GetAccountAlias_CachesEmptyAlias(t *testing.T) {
	var calls atomic.Int32
	c := &client{
		listAccountAliases: func(_ context.Context, _ *iam.ListAccountAliasesInput, _ ...func(*iam.Options)) (*iam.ListAccountAliasesOutput, error) {
			calls.Add(1)
			return &iam.ListAccountAliasesOutput{
				AccountAliases: []string{},
			}, nil
		},
	}

	for range 5 {
		alias, err := c.GetAccountAlias(context.Background())
		require.NoError(t, err)
		assert.Empty(t, alias)
	}
	assert.Equal(t, int32(1), calls.Load(), "expected ListAccountAliases to be called once even when alias is empty")
}

func TestClient_GetAccountAlias_ConcurrentCalls(t *testing.T) {
	var calls atomic.Int32
	c := &client{
		listAccountAliases: func(_ context.Context, _ *iam.ListAccountAliasesInput, _ ...func(*iam.Options)) (*iam.ListAccountAliasesOutput, error) {
			calls.Add(1)
			return &iam.ListAccountAliasesOutput{
				AccountAliases: []string{"concurrent-alias"},
			}, nil
		},
	}

	const goroutines = 50
	start := make(chan struct{})
	var wg sync.WaitGroup
	results := make([]string, goroutines)
	errs := make([]error, goroutines)

	for i := range goroutines {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			results[idx], errs[idx] = c.GetAccountAlias(context.Background())
		}(i)
	}

	close(start)
	wg.Wait()

	for i := range goroutines {
		require.NoError(t, errs[i])
		assert.Equal(t, "concurrent-alias", results[i])
	}
	assert.Equal(t, int32(1), calls.Load(), "expected ListAccountAliases to be called once across concurrent goroutines")
}

func TestClient_GetAccountAlias_DoesNotCacheError(t *testing.T) {
	var calls atomic.Int32
	c := &client{
		listAccountAliases: func(_ context.Context, _ *iam.ListAccountAliasesInput, _ ...func(*iam.Options)) (*iam.ListAccountAliasesOutput, error) {
			n := calls.Add(1)
			if n == 1 {
				return nil, errors.New("throttled")
			}
			return &iam.ListAccountAliasesOutput{
				AccountAliases: []string{"recovered-alias"},
			}, nil
		},
	}

	alias, err := c.GetAccountAlias(context.Background())
	require.Error(t, err)
	assert.Empty(t, alias)

	alias, err = c.GetAccountAlias(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "recovered-alias", alias)

	alias, err = c.GetAccountAlias(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "recovered-alias", alias)

	assert.Equal(t, int32(2), calls.Load(), "expected retry after error and caching after success")
}

func TestClient_GetAccountAlias_SeparateSessionsCacheIndependently(t *testing.T) {
	var callsA, callsB atomic.Int32
	clientA := &client{
		listAccountAliases: func(_ context.Context, _ *iam.ListAccountAliasesInput, _ ...func(*iam.Options)) (*iam.ListAccountAliasesOutput, error) {
			callsA.Add(1)
			return &iam.ListAccountAliasesOutput{AccountAliases: []string{"account-a"}}, nil
		},
	}
	clientB := &client{
		listAccountAliases: func(_ context.Context, _ *iam.ListAccountAliasesInput, _ ...func(*iam.Options)) (*iam.ListAccountAliasesOutput, error) {
			callsB.Add(1)
			return &iam.ListAccountAliasesOutput{AccountAliases: []string{"account-b"}}, nil
		},
	}

	for range 3 {
		aliasA, err := clientA.GetAccountAlias(context.Background())
		require.NoError(t, err)
		assert.Equal(t, "account-a", aliasA)

		aliasB, err := clientB.GetAccountAlias(context.Background())
		require.NoError(t, err)
		assert.Equal(t, "account-b", aliasB)
	}

	assert.Equal(t, int32(1), callsA.Load())
	assert.Equal(t, int32(1), callsB.Load())
}

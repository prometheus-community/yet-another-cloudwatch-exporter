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
	"log/slog"
	"sync"

	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

type Client interface {
	// GetAccount returns the AWS account ID for the configured authenticated client.
	GetAccount(ctx context.Context) (string, error)

	// GetAccountAlias returns the account alias if there's one set, otherwise an empty string.
	GetAccountAlias(ctx context.Context) (string, error)
}

type client struct {
	logger             *slog.Logger
	getCallerIdentity  func(ctx context.Context, params *sts.GetCallerIdentityInput, optFns ...func(*sts.Options)) (*sts.GetCallerIdentityOutput, error)
	listAccountAliases func(ctx context.Context, params *iam.ListAccountAliasesInput, optFns ...func(*iam.Options)) (*iam.ListAccountAliasesOutput, error)

	aliasMu     sync.RWMutex
	alias       string
	aliasCached bool
}

func NewClient(logger *slog.Logger, stsClient *sts.Client, iamClient *iam.Client) Client {
	return &client{
		logger:             logger,
		getCallerIdentity:  stsClient.GetCallerIdentity,
		listAccountAliases: iamClient.ListAccountAliases,
	}
}

func (c *client) GetAccount(ctx context.Context) (string, error) {
	result, err := c.getCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return "", err
	}
	if result.Account == nil {
		return "", errors.New("aws sts GetCallerIdentity returned no account")
	}
	return *result.Account, nil
}

func (c *client) GetAccountAlias(ctx context.Context) (string, error) {
	c.aliasMu.RLock()
	if c.aliasCached {
		alias := c.alias
		c.aliasMu.RUnlock()
		return alias, nil
	}
	c.aliasMu.RUnlock()

	c.aliasMu.Lock()
	defer c.aliasMu.Unlock()
	if c.aliasCached {
		return c.alias, nil
	}

	acctAliasOut, err := c.listAccountAliases(ctx, &iam.ListAccountAliasesInput{})
	if err != nil {
		return "", err
	}

	possibleAccountAlias := ""

	// Since a single account can only have one alias, and an authenticated SDK session corresponds to a single account,
	// the output can have at most one alias.
	// https://docs.aws.amazon.com/IAM/latest/APIReference/API_ListAccountAliases.html
	if acctAliasOut != nil && len(acctAliasOut.AccountAliases) > 0 {
		possibleAccountAlias = acctAliasOut.AccountAliases[0]
	}

	c.alias = possibleAccountAlias
	c.aliasCached = true

	return c.alias, nil
}

// ResolveAlias returns the account alias for the given client. The account
// alias is optional metadata, so a lookup failure is logged as a warning and
// results in an empty string rather than an error.
// When disableLookup is true, the IAM ListAccountAliases call is skipped entirely.
func ResolveAlias(ctx context.Context, c Client, disableLookup bool, logger *slog.Logger) string {
	if disableLookup {
		return ""
	}
	alias, err := c.GetAccountAlias(ctx)
	if err != nil {
		logger.Warn("Couldn't get account alias", "err", err)
		return ""
	}
	return alias
}

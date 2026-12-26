// Copyright 2026 The khi_for_AKS Authors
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

// Package loganalytics provides a client to run KQL queries against Azure Monitor Log Analytics workspaces.
package loganalytics

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/monitor/query/azlogs"
)

var _ Client = (*azlogsClient)(nil)

var (
	defaultCredentialOnce sync.Once
	defaultCredential     azcore.TokenCredential
	defaultCredentialErr  error
)

// Row is a single result row of a Log Analytics query keyed by column name.
type Row map[string]any

// Client runs KQL queries against a Log Analytics workspace.
type Client interface {
	// Query runs the KQL query on the workspace for the time range [start, end) and returns all rows of the primary result table.
	Query(ctx context.Context, workspaceID string, query string, start time.Time, end time.Time) ([]Row, error)
}

// workspaceQueryFunc runs a single Log Analytics query request.
type workspaceQueryFunc func(ctx context.Context, workspaceID string, body azlogs.QueryBody) (azlogs.QueryWorkspaceResponse, error)

// azlogsClient is the Client implementation backed by the Azure SDK azlogs client.
// When a response is incomplete because it exceeds the service result limits, the time range is split in half and queried again.
type azlogsClient struct {
	query            workspaceQueryFunc
	minSplitDuration time.Duration
}

// NewDefaultClient returns a Client authenticated with azidentity.DefaultAzureCredential
// (environment variables, workload identity, managed identity, Azure CLI or Azure Developer CLI).
func NewDefaultClient() (Client, error) {
	defaultCredentialOnce.Do(func() {
		defaultCredential, defaultCredentialErr = azidentity.NewDefaultAzureCredential(nil)
	})
	if defaultCredentialErr != nil {
		return nil, fmt.Errorf("failed to create the default Azure credential: %w", defaultCredentialErr)
	}
	return NewClient(defaultCredential)
}

// NewClient returns a Client authenticated with the given credential.
func NewClient(credential azcore.TokenCredential) (Client, error) {
	c, err := azlogs.NewClient(credential, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create the Log Analytics client: %w", err)
	}
	return newAzlogsClient(func(ctx context.Context, workspaceID string, body azlogs.QueryBody) (azlogs.QueryWorkspaceResponse, error) {
		return c.QueryWorkspace(ctx, workspaceID, body, nil)
	}), nil
}

// TableToRows converts a Log Analytics result table into rows keyed by column name.
func TableToRows(table *azlogs.Table) ([]Row, error) {
	if table == nil {
		return nil, errors.New("table is nil")
	}
	columnNames := make([]string, len(table.Columns))
	for i, column := range table.Columns {
		if column.Name == nil {
			return nil, fmt.Errorf("column %d has no name", i)
		}
		columnNames[i] = *column.Name
	}
	rows := make([]Row, 0, len(table.Rows))
	for i, values := range table.Rows {
		if len(values) != len(columnNames) {
			return nil, fmt.Errorf("row %d has %d values but the table has %d columns", i, len(values), len(columnNames))
		}
		row := make(Row, len(columnNames))
		for j, name := range columnNames {
			row[name] = values[j]
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func newAzlogsClient(query workspaceQueryFunc) *azlogsClient {
	return &azlogsClient{query: query, minSplitDuration: time.Second}
}

// Query implements Client.
func (c *azlogsClient) Query(ctx context.Context, workspaceID string, query string, start time.Time, end time.Time) ([]Row, error) {
	if !start.Before(end) {
		return nil, fmt.Errorf("invalid time range: start %s must be before end %s", start.Format(time.RFC3339), end.Format(time.RFC3339))
	}
	return c.queryRange(ctx, workspaceID, query, start, end)
}

func (c *azlogsClient) queryRange(ctx context.Context, workspaceID string, query string, start time.Time, end time.Time) ([]Row, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// azlogs.NewTimeInterval truncates the fractional seconds.
	timespan := azlogs.TimeInterval(start.UTC().Format(time.RFC3339Nano) + "/" + end.UTC().Format(time.RFC3339Nano))
	resp, err := c.query(ctx, workspaceID, azlogs.QueryBody{Query: &query, Timespan: &timespan})
	if err != nil {
		return nil, fmt.Errorf("failed to query Log Analytics workspace %s: %w", workspaceID, err)
	}
	if resp.Error != nil {
		if end.Sub(start) <= c.minSplitDuration {
			return nil, fmt.Errorf("Log Analytics returned a partial result for %s ~ %s: %w", start.Format(time.RFC3339), end.Format(time.RFC3339), resp.Error)
		}
		mid := start.Add(end.Sub(start) / 2)
		first, err := c.queryRange(ctx, workspaceID, query, start, mid)
		if err != nil {
			return nil, err
		}
		second, err := c.queryRange(ctx, workspaceID, query, mid, end)
		if err != nil {
			return nil, err
		}
		return append(first, second...), nil
	}
	if len(resp.Tables) == 0 {
		return []Row{}, nil
	}
	return TableToRows(&resp.Tables[0])
}

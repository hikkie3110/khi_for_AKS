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

package loganalytics

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/monitor/query/azlogs"
	"github.com/google/go-cmp/cmp"
)

func strPtr(s string) *string { return &s }

func TestTableToRows(t *testing.T) {
	testCases := []struct {
		name    string
		table   *azlogs.Table
		want    []Row
		wantErr bool
	}{
		{
			name: "converts rows to column keyed maps",
			table: &azlogs.Table{
				Name:    strPtr("PrimaryResult"),
				Columns: []azlogs.Column{{Name: strPtr("TimeGenerated")}, {Name: strPtr("Verb")}},
				Rows:    []azlogs.Row{{"2026-01-01T00:00:00Z", "create"}, {"2026-01-01T00:00:01Z", "delete"}},
			},
			want: []Row{
				{"TimeGenerated": "2026-01-01T00:00:00Z", "Verb": "create"},
				{"TimeGenerated": "2026-01-01T00:00:01Z", "Verb": "delete"},
			},
		},
		{
			name:  "empty table",
			table: &azlogs.Table{Columns: []azlogs.Column{{Name: strPtr("A")}}},
			want:  []Row{},
		},
		{
			name: "row length mismatch",
			table: &azlogs.Table{
				Columns: []azlogs.Column{{Name: strPtr("A")}, {Name: strPtr("B")}},
				Rows:    []azlogs.Row{{"only-one"}},
			},
			wantErr: true,
		},
		{
			name:    "column without name",
			table:   &azlogs.Table{Columns: []azlogs.Column{{}}},
			wantErr: true,
		},
		{
			name:    "nil table",
			wantErr: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := TableToRows(tc.table)
			if (err != nil) != tc.wantErr {
				t.Fatalf("TableToRows() error = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("TableToRows() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

type recordedRequest struct {
	start time.Time
	end   time.Time
}

func TestAzlogsClientQuery(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(4 * time.Hour)
	columns := []azlogs.Column{{Name: strPtr("Value")}}

	testCases := []struct {
		name         string
		respond      func(start, end time.Time) (azlogs.QueryWorkspaceResponse, error)
		want         []Row
		wantRequests []recordedRequest
		wantErr      bool
	}{
		{
			name: "single request",
			respond: func(s, e time.Time) (azlogs.QueryWorkspaceResponse, error) {
				return azlogs.QueryWorkspaceResponse{QueryResults: azlogs.QueryResults{Tables: []azlogs.Table{{Columns: columns, Rows: []azlogs.Row{{"a"}}}}}}, nil
			},
			want:         []Row{{"Value": "a"}},
			wantRequests: []recordedRequest{{start, end}},
		},
		{
			name: "splits the time range when the response is partial",
			respond: func(s, e time.Time) (azlogs.QueryWorkspaceResponse, error) {
				if e.Sub(s) > 2*time.Hour {
					return azlogs.QueryWorkspaceResponse{QueryResults: azlogs.QueryResults{Error: &azlogs.ErrorInfo{Code: "PartialError"}}}, nil
				}
				return azlogs.QueryWorkspaceResponse{QueryResults: azlogs.QueryResults{Tables: []azlogs.Table{{Columns: columns, Rows: []azlogs.Row{{s.Format(time.RFC3339)}}}}}}, nil
			},
			want: []Row{{"Value": "2026-01-01T00:00:00Z"}, {"Value": "2026-01-01T02:00:00Z"}},
			wantRequests: []recordedRequest{
				{start, end},
				{start, start.Add(2 * time.Hour)},
				{start.Add(2 * time.Hour), end},
			},
		},
		{
			name: "returns no rows when there is no table",
			respond: func(s, e time.Time) (azlogs.QueryWorkspaceResponse, error) {
				return azlogs.QueryWorkspaceResponse{}, nil
			},
			want:         []Row{},
			wantRequests: []recordedRequest{{start, end}},
		},
		{
			name: "returns the request error",
			respond: func(s, e time.Time) (azlogs.QueryWorkspaceResponse, error) {
				return azlogs.QueryWorkspaceResponse{}, errors.New("forbidden")
			},
			wantRequests: []recordedRequest{{start, end}},
			wantErr:      true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var requests []recordedRequest
			client := newAzlogsClient(func(ctx context.Context, workspaceID string, body azlogs.QueryBody) (azlogs.QueryWorkspaceResponse, error) {
				if workspaceID != "workspace" {
					t.Errorf("workspaceID = %q, want %q", workspaceID, "workspace")
				}
				if body.Query == nil || *body.Query != "AKSAudit" {
					t.Errorf("query = %v, want AKSAudit", body.Query)
				}
				s, e, err := body.Timespan.Values()
				if err != nil {
					t.Fatalf("failed to parse timespan: %v", err)
				}
				requests = append(requests, recordedRequest{s, e})
				return tc.respond(s, e)
			})
			got, err := client.Query(context.Background(), "workspace", "AKSAudit", start, end)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Query() error = %v, wantErr %v", err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.wantRequests, requests, cmp.AllowUnexported(recordedRequest{})); diff != "" {
				t.Errorf("requests mismatch (-want +got):\n%s", diff)
			}
			if tc.wantErr {
				return
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Query() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAzlogsClientQueryRejectsInvalidRange(t *testing.T) {
	client := newAzlogsClient(func(ctx context.Context, workspaceID string, body azlogs.QueryBody) (azlogs.QueryWorkspaceResponse, error) {
		t.Fatal("query must not be called")
		return azlogs.QueryWorkspaceResponse{}, nil
	})
	now := time.Now()
	if _, err := client.Query(context.Background(), "workspace", "AKSAudit", now, now); err == nil {
		t.Errorf("Query() with an empty range returned no error")
	}
}

func TestQueryKeepsFractionalSeconds(t *testing.T) {
	start := time.Date(2026, 1, 10, 3, 0, 0, 500000000, time.UTC)
	end := time.Date(2026, 1, 10, 4, 0, 0, 250000000, time.UTC)
	var got azlogs.TimeInterval
	client := newAzlogsClient(func(ctx context.Context, workspaceID string, body azlogs.QueryBody) (azlogs.QueryWorkspaceResponse, error) {
		got = *body.Timespan
		return azlogs.QueryWorkspaceResponse{QueryResults: azlogs.QueryResults{Tables: []azlogs.Table{{Columns: []azlogs.Column{}, Rows: []azlogs.Row{}}}}}, nil
	})
	if _, err := client.Query(context.Background(), "workspace", "AKSAudit", start, end); err != nil {
		t.Fatalf("Query() returned an unexpected error: %v", err)
	}
	if want := azlogs.TimeInterval("2026-01-10T03:00:00.5Z/2026-01-10T04:00:00.25Z"); got != want {
		t.Errorf("timespan = %q, want %q", got, want)
	}
}

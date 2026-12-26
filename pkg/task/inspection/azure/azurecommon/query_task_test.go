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

package azurecommon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
	"github.com/GoogleCloudPlatform/khi/pkg/common/structured"
	"github.com/GoogleCloudPlatform/khi/pkg/common/typedmap"
	inspectionmetadata "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/metadata"
	inspectiontest "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/test"
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	"github.com/GoogleCloudPlatform/khi/pkg/core/task/taskid"
	tasktest "github.com/GoogleCloudPlatform/khi/pkg/core/task/test"
	"github.com/GoogleCloudPlatform/khi/pkg/model/log"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

type fakeLogAnalyticsClient struct {
	rows    []loganalytics.Row
	err     error
	queries []string
}

func (f *fakeLogAnalyticsClient) Query(ctx context.Context, workspaceID string, query string, start time.Time, end time.Time) ([]loganalytics.Row, error) {
	f.queries = append(f.queries, fmt.Sprintf("%s|%s|%s|%s", workspaceID, query, start.Format(time.RFC3339), end.Format(time.RFC3339)))
	return f.rows, f.err
}

var testQueryTaskID = taskid.NewDefaultImplementationID[[]*log.Log]("khi.azure/test/query")

func testRowConverter(row loganalytics.Row) ([]byte, time.Time, bool, error) {
	if row["Skip"] == true {
		return nil, time.Time{}, false, nil
	}
	ts, err := time.Parse(time.RFC3339, fmt.Sprint(row["TimeGenerated"]))
	if err != nil {
		return nil, time.Time{}, false, err
	}
	data, err := json.Marshal(map[string]any{"message": row["Message"]})
	return data, ts, true, err
}

func TestDefineLogAnalyticsQueryTask(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	testCases := []struct {
		name         string
		mode         inspectioncore.InspectionTaskModeType
		rows         []loganalytics.Row
		clientErr    error
		wantMessages []string
		wantTimes    []time.Time
		wantQueries  []string
		wantErr      bool
	}{
		{
			name:         "dry run does not call the API",
			mode:         inspectioncore.TaskModeDryRun,
			rows:         []loganalytics.Row{{"TimeGenerated": "2026-01-01T00:00:00Z", "Message": "a"}},
			wantMessages: []string{},
			wantTimes:    []time.Time{},
		},
		{
			name: "run converts rows, skips rows and sorts by timestamp",
			mode: inspectioncore.TaskModeRun,
			rows: []loganalytics.Row{
				{"TimeGenerated": "2026-01-01T00:00:10Z", "Message": "second"},
				{"TimeGenerated": "invalid", "Message": "invalid"},
				{"TimeGenerated": "2026-01-01T00:00:20Z", "Message": "skipped", "Skip": true},
				{"TimeGenerated": "2026-01-01T00:00:05Z", "Message": "first"},
			},
			wantMessages: []string{"first", "second"},
			wantTimes:    []time.Time{start.Add(5 * time.Second), start.Add(10 * time.Second)},
			wantQueries:  []string{"workspace|AKSAudit|2026-01-01T00:00:00Z|2026-01-01T01:00:00Z"},
		},
		{
			name:        "run returns the client error",
			mode:        inspectioncore.TaskModeRun,
			clientErr:   errors.New("forbidden"),
			wantQueries: []string{"workspace|AKSAudit|2026-01-01T00:00:00Z|2026-01-01T01:00:00Z"},
			wantErr:     true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := &fakeLogAnalyticsClient{rows: tc.rows, err: tc.clientErr}
			task := DefineLogAnalyticsQueryTask(testQueryTaskID, "test query", func(b *coretask.Binder) LogAnalyticsQuerySource {
				return LogAnalyticsQuerySource{
					Query: func(ctx context.Context) (LogAnalyticsQuery, error) {
						return LogAnalyticsQuery{WorkspaceID: "workspace", Query: "AKSAudit", StartTime: start, EndTime: end}, nil
					},
					Converter: testRowConverter,
				}
			})
			ctx := inspectiontest.WithDefaultTestInspectionTaskContext(t.Context())
			logs, metadata, err := inspectiontest.Run(t, ctx, task, tc.mode, map[string]any{}, tasktest.Given(LogAnalyticsClientTaskID.Ref(), loganalytics.Client(client)))
			if (err != nil) != tc.wantErr {
				t.Fatalf("task returned error = %v, wantErr %v", err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.wantQueries, client.queries); diff != "" {
				t.Errorf("queries mismatch (-want +got):\n%s", diff)
			}
			queryInfo, found := typedmap.Get(metadata, inspectionmetadata.QueryMetadataKey)
			if !found {
				t.Fatalf("query metadata was not found")
			}
			if len(queryInfo.Queries) != 1 || queryInfo.Queries[0].Name != "test query" {
				t.Errorf("query metadata = %+v, want one query named %q", queryInfo.Queries, "test query")
			}
			if tc.wantErr {
				return
			}
			gotMessages := []string{}
			gotTimes := []time.Time{}
			for _, l := range logs {
				gotMessages = append(gotMessages, l.ReadStringOrDefault(structured.CompileFieldPath("message"), ""))
				gotTimes = append(gotTimes, l.Timestamp)
			}
			if diff := cmp.Diff(tc.wantMessages, gotMessages); diff != "" {
				t.Errorf("messages mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tc.wantTimes, gotTimes); diff != "" {
				t.Errorf("timestamps mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

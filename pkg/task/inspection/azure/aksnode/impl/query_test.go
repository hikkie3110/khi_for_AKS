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

package aksnode_impl

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
	"github.com/GoogleCloudPlatform/khi/pkg/common/structured"
	inspectiontest "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/test"
	tasktest "github.com/GoogleCloudPlatform/khi/pkg/core/task/test"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/aksnode"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

type fakeClient struct {
	rows    []loganalytics.Row
	queries []string
	ends    []time.Time
}

func (f *fakeClient) Query(ctx context.Context, workspaceID string, query string, start time.Time, end time.Time) ([]loganalytics.Row, error) {
	f.queries = append(f.queries, query)
	f.ends = append(f.ends, end)
	return f.rows, nil
}

func TestSyslogQueryTask(t *testing.T) {
	data, err := os.ReadFile("../testdata/syslog_rows.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []loganalytics.Row
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	client := &fakeClient{rows: rows}
	cluster := aks.ClusterIdentity{Name: "my-aks"}
	end := time.Date(2026, 1, 10, 4, 0, 0, 0, time.UTC)
	ctx := inspectiontest.WithDefaultTestInspectionTaskContext(t.Context())
	logs, _, err := inspectiontest.Run(t, ctx, syslogQueryTask, inspectioncore.TaskModeRun, map[string]any{},
		tasktest.Given(azurecommon.LogAnalyticsClientTaskID.Ref(), loganalytics.Client(client)),
		tasktest.Given(azurecommon.InputWorkspaceIDTaskID.Ref(), "0b4f8ffa-1a2b-4c3d-9e8f-0123456789ab"),
		tasktest.Given(azurecommon.InputStartTimeTaskID.Ref(), end.Add(-time.Hour)),
		tasktest.Given(azurecommon.InputEndTimeTaskID.Ref(), end),
		tasktest.Given(aks.InputClusterTaskID.Ref(), cluster),
	)
	if err != nil {
		t.Fatalf("syslogQueryTask returned an unexpected error: %v", err)
	}
	wantQuery, err := aksnode.BuildQuery(cluster, end.Add(-time.Hour), end)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]time.Time{end.Add(azurecommon.IngestionDelayMargin)}, client.ends); diff != "" {
		t.Errorf("query end time mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{wantQuery}, client.queries); diff != "" {
		t.Errorf("queries mismatch (-want +got):\n%s", diff)
	}
	var gotProcesses []string
	for _, l := range logs {
		gotProcesses = append(gotProcesses, l.ReadStringOrDefault(structured.CompileFieldPath("ProcessName"), ""))
	}
	// Logs must be sorted by EventTime, or TimeGenerated when EventTime is empty.
	wantProcesses := []string{"containerd", "kubelet"}
	if diff := cmp.Diff(wantProcesses, gotProcesses); diff != "" {
		t.Errorf("logs mismatch (-want +got):\n%s", diff)
	}
}

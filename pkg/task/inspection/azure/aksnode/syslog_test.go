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

package aksnode

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
	"github.com/GoogleCloudPlatform/khi/pkg/common/structured"
	pb "github.com/GoogleCloudPlatform/khi/pkg/generated/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

func TestBuildQuery(t *testing.T) {
	got, err := BuildQuery(aks.ClusterIdentity{Name: "my-aks"}, time.Date(2026, 1, 10, 3, 0, 0, 0, time.UTC), time.Date(2026, 1, 10, 4, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	want := `Syslog
| where _ResourceId endswith "/providers/microsoft.containerservice/managedclusters/my-aks"
| extend KHITimestamp = coalesce(EventTime, TimeGenerated)
| where KHITimestamp >= datetime(2026-01-10T03:00:00Z) and KHITimestamp < datetime(2026-01-10T04:00:00Z)
| project-away KHITimestamp`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("BuildQuery() mismatch (-want +got):\n%s", diff)
	}
	if _, err := BuildQuery(aks.ClusterIdentity{}, time.Time{}, time.Time{}); err == nil {
		t.Error("BuildQuery() returned no error for an empty cluster")
	}
}

func TestNormalizeRowAndExtractSyslog(t *testing.T) {
	data, err := os.ReadFile("testdata/syslog_rows.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []loganalytics.Row
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	testCases := []struct {
		desc           string
		row            loganalytics.Row
		wantTimestamp  time.Time
		wantNode       string
		wantProcess    string
		wantSeverity   *pb.Severity
		wantParsedSev  *pb.Severity
		wantMainPrefix string
	}{
		{
			desc:           "kubelet klog message uses EventTime",
			row:            rows[0],
			wantTimestamp:  time.Date(2026, 1, 10, 3, 20, 1, 500000000, time.UTC),
			wantNode:       "aks-nodepool1-12345678-vmss000000",
			wantProcess:    "kubelet",
			wantSeverity:   inspectioncore.SeverityInfo,
			wantParsedSev:  inspectioncore.SeverityError,
			wantMainPrefix: "Error syncing pod, skipping",
		},
		{
			desc:           "containerd logfmt message falls back to TimeGenerated and HostName",
			row:            rows[1],
			wantTimestamp:  time.Date(2026, 1, 10, 3, 19, 5, 0, time.UTC),
			wantNode:       "aks-nodepool1-12345678-vmss000001",
			wantProcess:    "containerd",
			wantSeverity:   inspectioncore.SeverityWarning,
			wantParsedSev:  inspectioncore.SeverityWarning,
			wantMainPrefix: "cleanup warnings",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			data, timestamp, ok, err := NormalizeRow(tc.row)
			if err != nil || !ok {
				t.Fatalf("NormalizeRow() = ok %v, err %v", ok, err)
			}
			if !timestamp.Equal(tc.wantTimestamp) {
				t.Errorf("timestamp = %v, want %v", timestamp, tc.wantTimestamp)
			}
			node := structured.NewLazyJSONNodeFromBytes(structured.NewDefaultLazyJSONBlockStore(), data)
			got, err := ExtractSyslog(structured.NewNodeReader(node))
			if err != nil {
				t.Fatal(err)
			}
			if got.NodeName != tc.wantNode || got.ProcessName != tc.wantProcess || got.Severity != tc.wantSeverity {
				t.Errorf("ExtractSyslog() = node %q, process %q, severity %v; want %q, %q, %v", got.NodeName, got.ProcessName, got.Severity, tc.wantNode, tc.wantProcess, tc.wantSeverity)
			}
			if got.ParsedMessage == nil {
				t.Fatal("ParsedMessage is nil")
			}
			if sev, err := got.ParsedMessage.Severity(); err != nil || sev != tc.wantParsedSev {
				t.Errorf("parsed severity = %v (err %v), want %v", sev, err, tc.wantParsedSev)
			}
			if main, err := got.ParsedMessage.MainMessage(); err != nil || main != tc.wantMainPrefix {
				t.Errorf("MainMessage() = %q (err %v), want %q", main, err, tc.wantMainPrefix)
			}
		})
	}
}

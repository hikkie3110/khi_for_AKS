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

package aksauditfile

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestParseExportedAuditLogs(t *testing.T) {
	pt1h, err := os.ReadFile("testdata/PT1H.json")
	if err != nil {
		t.Fatal(err)
	}
	testCases := []struct {
		desc           string
		input          string
		wantAuditIDs   []string
		wantTimestamps []time.Time
		wantSkipped    int
	}{
		{
			desc:         "JSON Lines blob skipping non-ResponseComplete, truncated and non-audit records",
			input:        string(pt1h),
			wantAuditIDs: []string{"11111111-2222-3333-4444-555555555555", "33333333-2222-3333-4444-555555555555"},
			wantTimestamps: []time.Time{
				time.Date(2026, 1, 10, 3, 0, 5, 120000000, time.UTC),
				time.Date(2026, 1, 10, 3, 0, 1, 10000000, time.UTC),
			},
			wantSkipped: 2,
		},
		{
			desc: "legacy records array",
			input: `{"records": [
  {"time": "2026-01-10T03:00:00Z", "category": "kube-audit", "properties": {"log": "{\"auditID\":\"a\",\"stage\":\"ResponseComplete\",\"stageTimestamp\":\"2026-01-10T02:59:59.5Z\"}"}},
  {"time": "2026-01-10T03:00:01Z", "category": "kube-audit", "properties": {"log": "{\"auditID\":\"b\",\"stage\":\"ResponseComplete\"}"}}
]}`,
			wantAuditIDs:   []string{"a", "b"},
			wantTimestamps: []time.Time{time.Date(2026, 1, 10, 2, 59, 59, 500000000, time.UTC), time.Date(2026, 1, 10, 3, 0, 1, 0, time.UTC)},
		},
		{
			desc: "raw audit events",
			input: `{"auditID":"c","stage":"ResponseComplete","stageTimestamp":"2026-01-10T03:00:00Z"}
{"auditID":"d","stage":"RequestReceived","stageTimestamp":"2026-01-10T03:00:00Z"}`,
			wantAuditIDs:   []string{"c"},
			wantTimestamps: []time.Time{time.Date(2026, 1, 10, 3, 0, 0, 0, time.UTC)},
		},
		{
			desc:        "invalid timestamp",
			input:       `{"time":"yesterday","category":"kube-audit","properties":{"log":"{\"auditID\":\"e\",\"stage\":\"ResponseComplete\"}"}}`,
			wantSkipped: 1,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			got, err := ParseExportedAuditLogs([]byte(tc.input))
			if err != nil {
				t.Fatalf("ParseExportedAuditLogs() returned an unexpected error: %v", err)
			}
			var gotAuditIDs []string
			var gotTimestamps []time.Time
			for _, l := range got.Logs {
				var event struct {
					AuditID string `json:"auditID"`
				}
				if err := json.Unmarshal(l.Data, &event); err != nil {
					t.Fatalf("Data is not a valid JSON: %v", err)
				}
				gotAuditIDs = append(gotAuditIDs, event.AuditID)
				gotTimestamps = append(gotTimestamps, l.Timestamp)
			}
			if diff := cmp.Diff(tc.wantAuditIDs, gotAuditIDs); diff != "" {
				t.Errorf("audit IDs mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tc.wantTimestamps, gotTimestamps); diff != "" {
				t.Errorf("timestamps mismatch (-want +got):\n%s", diff)
			}
			if got.SkippedRecords != tc.wantSkipped {
				t.Errorf("SkippedRecords = %d, want %d", got.SkippedRecords, tc.wantSkipped)
			}
		})
	}
	multiple, err := ParseExportedAuditLogs([]byte(`{"resourceId":"/SUBSCRIPTIONS/S/RESOURCEGROUPS/RG/PROVIDERS/MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS/A","time":"2026-01-10T03:00:00Z","category":"kube-audit","properties":{"log":"{\"stage\":\"ResponseComplete\"}"}}
{"resourceId":"/subscriptions/s/resourcegroups/rg/providers/microsoft.containerservice/managedclusters/a","time":"2026-01-10T03:00:00Z","category":"kube-audit","properties":{"log":"{\"stage\":\"ResponseComplete\"}"}}
{"resourceId":"/SUBSCRIPTIONS/S/RESOURCEGROUPS/RG/PROVIDERS/MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS/B","time":"2026-01-10T03:00:00Z","category":"kube-audit","properties":{"log":"{\"stage\":\"ResponseComplete\"}"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{
		"/subscriptions/s/resourcegroups/rg/providers/microsoft.containerservice/managedclusters/a",
		"/subscriptions/s/resourcegroups/rg/providers/microsoft.containerservice/managedclusters/b",
	}, multiple.ResourceIDs); diff != "" {
		t.Errorf("ResourceIDs mismatch (-want +got):\n%s", diff)
	}
	if multiple.VerifySingleCluster() == nil {
		t.Error("VerifySingleCluster() returned no error for multiple clusters")
	}
	single, err := ParseExportedAuditLogs(pt1h)
	if err != nil {
		t.Fatal(err)
	}
	if err := single.VerifySingleCluster(); err != nil {
		t.Errorf("VerifySingleCluster() returned an unexpected error: %v", err)
	}
	if _, err := ParseExportedAuditLogs([]byte(`{"records": [`)); err == nil {
		t.Error("ParseExportedAuditLogs() returned no error for a broken JSON")
	}
}

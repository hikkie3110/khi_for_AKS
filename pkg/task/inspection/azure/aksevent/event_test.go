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

package aksevent

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
	"github.com/GoogleCloudPlatform/khi/pkg/common/structured"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/common/k8saudit"
)

func loadSampleRows(t *testing.T) []loganalytics.Row {
	t.Helper()
	data, err := os.ReadFile("testdata/kubeevents_rows.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []loganalytics.Row
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestBuildQuery(t *testing.T) {
	testCases := []struct {
		desc    string
		cluster aks.ClusterIdentity
		want    string
		wantErr bool
	}{
		{
			desc:    "cluster name",
			cluster: aks.ClusterIdentity{Name: "my-aks"},
			want: `KubeEvents
| where _ResourceId endswith "/providers/microsoft.containerservice/managedclusters/my-aks"
| where isnotempty(ObjectKind)
| extend KHITimestamp = coalesce(LastSeen, TimeGenerated)
| where KHITimestamp >= datetime(2026-01-10T03:00:00Z) and KHITimestamp < datetime(2026-01-10T04:00:00Z)
| project-away KHITimestamp`,
		},
		{
			desc: "resource ID",
			cluster: aks.ClusterIdentity{
				Name:       "my-aks",
				ResourceID: "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-aks/providers/Microsoft.ContainerService/managedClusters/my-aks",
			},
			want: `KubeEvents
| where _ResourceId =~ "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-aks/providers/Microsoft.ContainerService/managedClusters/my-aks"
| where isnotempty(ObjectKind)
| extend KHITimestamp = coalesce(LastSeen, TimeGenerated)
| where KHITimestamp >= datetime(2026-01-10T03:00:00Z) and KHITimestamp < datetime(2026-01-10T04:00:00Z)
| project-away KHITimestamp`,
		},
		{
			desc:    "empty cluster",
			cluster: aks.ClusterIdentity{},
			wantErr: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			got, err := BuildQuery(tc.cluster, time.Date(2026, 1, 10, 3, 0, 0, 0, time.UTC), time.Date(2026, 1, 10, 4, 0, 0, 0, time.UTC))
			if (err != nil) != tc.wantErr {
				t.Fatalf("BuildQuery() error = %v, wantErr %v", err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("BuildQuery() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNormalizeRowAndExtractKubeEvent(t *testing.T) {
	rows := loadSampleRows(t)
	testCases := []struct {
		desc          string
		row           loganalytics.Row
		wantTimestamp time.Time
		want          KubeEventFieldSet
		wantIdentity  *k8saudit.ResourceIdentity
	}{
		{
			desc:          "pod warning event uses LastSeen",
			row:           rows[0],
			wantTimestamp: time.Date(2026, 1, 10, 3, 19, 58, 0, time.UTC),
			want: KubeEventFieldSet{
				Kind:      "Pod",
				Namespace: "default",
				Name:      "web-7d9f8b6c5d-abcde",
				Reason:    "BackOff",
				Message:   "Back-off restarting failed container web in pod web-7d9f8b6c5d-abcde_default(3f2a1b4c-5d6e-4f70-8a9b-0c1d2e3f4a5b)",
				Type:      "Warning",
			},
			wantIdentity: &k8saudit.ResourceIdentity{APIVersion: "core/v1", Kind: "pod", Namespace: "default", Name: "web-7d9f8b6c5d-abcde"},
		},
		{
			desc:          "node event is cluster scoped",
			row:           rows[1],
			wantTimestamp: time.Date(2026, 1, 10, 3, 14, 30, 0, time.UTC),
			want: KubeEventFieldSet{
				Kind:      "Node",
				Namespace: "default",
				Name:      "aks-nodepool1-12345678-vmss000001",
				Reason:    "NodeNotReady",
				Message:   "Node aks-nodepool1-12345678-vmss000001 status is now: NodeNotReady",
				Type:      "Normal",
			},
			wantIdentity: &k8saudit.ResourceIdentity{APIVersion: "core/v1", Kind: "node", Name: "aks-nodepool1-12345678-vmss000001"},
		},
		{
			desc:          "empty LastSeen falls back to TimeGenerated",
			row:           rows[2],
			wantTimestamp: time.Date(2026, 1, 10, 3, 12, 5, 0, time.UTC),
			want: KubeEventFieldSet{
				Kind:      "Deployment",
				Namespace: "default",
				Name:      "web",
				Reason:    "ScalingReplicaSet",
				Message:   "Scaled up replica set web-7d9f8b6c5d to 3",
				Type:      "Normal",
			},
			wantIdentity: &k8saudit.ResourceIdentity{APIVersion: "apps/v1", Kind: "deployment", Namespace: "default", Name: "web"},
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
			got, err := ExtractKubeEvent(structured.NewNodeReader(node))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("ExtractKubeEvent() mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tc.wantIdentity, got.ResourceIdentity()); diff != "" {
				t.Errorf("ResourceIdentity() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNormalizeRowErrors(t *testing.T) {
	testCases := []struct {
		desc string
		row  loganalytics.Row
	}{
		{desc: "no timestamp", row: loganalytics.Row{"ObjectKind": "Pod"}},
		{desc: "invalid timestamp", row: loganalytics.Row{"LastSeen": "yesterday"}},
		{desc: "unsupported timestamp type", row: loganalytics.Row{"TimeGenerated": 12345}},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			if _, _, _, err := NormalizeRow(tc.row); err == nil {
				t.Errorf("NormalizeRow() returned no error")
			}
		})
	}
}

func TestResourceIdentityUnknownKind(t *testing.T) {
	got := KubeEventFieldSet{Kind: "Certificate", Namespace: "cert-manager", Name: "tls"}.ResourceIdentity()
	want := &k8saudit.ResourceIdentity{APIVersion: "unknown", Kind: "certificate", Namespace: "cert-manager", Name: "tls"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ResourceIdentity() mismatch (-want +got):\n%s", diff)
	}
}

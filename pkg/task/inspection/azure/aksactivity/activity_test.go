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

package aksactivity

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
	"github.com/GoogleCloudPlatform/khi/pkg/common/structured"
	pb "github.com/GoogleCloudPlatform/khi/pkg/generated/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

func TestBuildQuery(t *testing.T) {
	testCases := []struct {
		desc    string
		cluster aks.ClusterIdentity
		want    string
	}{
		{
			desc:    "cluster name",
			cluster: aks.ClusterIdentity{Name: "My-AKS"},
			want: `AzureActivity
| where (_ResourceId endswith "/providers/microsoft.containerservice/managedclusters/my-aks" or _ResourceId contains "/providers/microsoft.containerservice/managedclusters/my-aks/")
| where OperationNameValue startswith "MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS"`,
		},
		{
			desc:    "resource ID",
			cluster: aks.ClusterIdentity{Name: "my-aks", ResourceID: "/subscriptions/sub/resourceGroups/my-rg/providers/Microsoft.ContainerService/managedClusters/my-aks"},
			want: `AzureActivity
| where (_ResourceId =~ "/subscriptions/sub/resourceGroups/my-rg/providers/Microsoft.ContainerService/managedClusters/my-aks" or _ResourceId startswith "/subscriptions/sub/resourceGroups/my-rg/providers/Microsoft.ContainerService/managedClusters/my-aks/")
| where OperationNameValue startswith "MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS"`,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			got, err := BuildQuery(tc.cluster)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("BuildQuery() mismatch (-want +got):\n%s", diff)
			}
		})
	}
	if _, err := BuildQuery(aks.ClusterIdentity{}); err == nil {
		t.Error("BuildQuery() returned no error for an empty cluster")
	}
}

func TestNormalizeRowAndExtractActivityLog(t *testing.T) {
	data, err := os.ReadFile("testdata/azureactivity_rows.json")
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
		want           ActivityLogFieldSet
		wantProperties string
	}{
		{
			desc:          "agent pool write succeeded with Properties decoded from the string column",
			row:           rows[0],
			wantTimestamp: time.Date(2026, 1, 10, 3, 12, 40, 500000000, time.UTC),
			want: ActivityLogFieldSet{
				ResourceGroup: "my-rg", ClusterName: "my-aks", AgentPoolName: "nodepool1",
				OperationName: "MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS/AGENTPOOLS/WRITE", Operation: "write",
				StatusText: "Success", Status: ActivityStatusSucceeded, Substatus: "OK",
				Caller: "admin@example.com", CorrelationID: "6c3f7d2e-1111-4a5b-8c9d-0e1f2a3b4c5d", Severity: inspectioncore.SeverityInfo,
			},
			wantProperties: "statusCode",
		},
		{
			desc:          "agent pool write started with the Properties_d column",
			row:           rows[1],
			wantTimestamp: time.Date(2026, 1, 10, 3, 5, 12, 250000000, time.UTC),
			want: ActivityLogFieldSet{
				ResourceGroup: "my-rg", ClusterName: "my-aks", AgentPoolName: "nodepool1",
				OperationName: "MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS/AGENTPOOLS/WRITE", Operation: "write",
				StatusText: "Start", Status: ActivityStatusStarted,
				Caller: "admin@example.com", CorrelationID: "6c3f7d2e-1111-4a5b-8c9d-0e1f2a3b4c5d", Severity: inspectioncore.SeverityInfo,
			},
			wantProperties: "requestbody",
		},
		{
			desc:          "cluster write failed",
			row:           rows[2],
			wantTimestamp: time.Date(2026, 1, 10, 3, 20, 0, 0, time.UTC),
			want: ActivityLogFieldSet{
				ResourceGroup: "my-rg", ClusterName: "my-aks",
				OperationName: "MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS/WRITE", Operation: "write",
				StatusText: "Failure", Status: ActivityStatusFailed, Substatus: "Conflict",
				Caller: "0f0e0d0c-aaaa-bbbb-cccc-111122223333", CorrelationID: "9a8b7c6d-2222-4e5f-9a0b-1c2d3e4f5a6b", Severity: inspectioncore.SeverityError,
			},
			wantProperties: "statusMessage",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			data, timestamp, ok, err := NormalizeRow(tc.row)
			if err != nil || !ok {
				t.Fatalf("NormalizeRow() = %v, %v; want ok", ok, err)
			}
			if !timestamp.Equal(tc.wantTimestamp) {
				t.Errorf("timestamp = %v, want %v", timestamp, tc.wantTimestamp)
			}
			node := structured.NewLazyJSONNodeFromBytes(structured.NewDefaultLazyJSONBlockStore(), data)
			reader := structured.NewNodeReader(node)
			got, err := ExtractActivityLog(reader)
			if err != nil {
				t.Fatalf("ExtractActivityLog() returned an unexpected error: %v", err)
			}
			if diff := cmp.Diff(tc.want, got, cmpopts.IgnoreFields(ActivityLogFieldSet{}, "Properties"), cmp.Comparer(func(a, b *pb.Severity) bool { return a == b })); diff != "" {
				t.Errorf("ExtractActivityLog() mismatch (-want +got):\n%s", diff)
			}
			if got.Properties == nil {
				t.Fatal("Properties is nil")
			}
			if _, err := structured.NewNodeReader(got.Properties).GetReader(structured.CompileFieldPath(tc.wantProperties)); err != nil {
				t.Errorf("Properties does not contain %q: %v", tc.wantProperties, err)
			}
		})
	}
}

func TestExtractActivityLogOperationNames(t *testing.T) {
	testCases := []struct {
		operationName string
		resourceID    string
		wantOperation string
		wantPool      string
	}{
		{"MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS/DELETE", "/subscriptions/s/resourceGroups/RG/providers/Microsoft.ContainerService/managedClusters/AKS", "delete", ""},
		{"Microsoft.ContainerService/managedClusters/listClusterUserCredential/action", "/subscriptions/s/resourcegroups/rg/providers/microsoft.containerservice/managedclusters/aks", "listclusterusercredential/action", ""},
		{"MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS/AGENTPOOLS/UPGRADENODEIMAGEVERSION/ACTION", "/subscriptions/s/resourcegroups/rg/providers/microsoft.containerservice/managedclusters/aks/agentPools/Pool1", "upgradenodeimageversion/action", "pool1"},
		{"MICROSOFT.RESOURCES/DEPLOYMENTS/WRITE", "/subscriptions/s/resourcegroups/rg/providers/microsoft.containerservice/managedclusters/aks", "microsoft.resources/deployments/write", ""},
	}
	for _, tc := range testCases {
		t.Run(tc.operationName, func(t *testing.T) {
			node := structured.NewLazyJSONNodeFromBytes(structured.NewDefaultLazyJSONBlockStore(), []byte(`{"_ResourceId":"`+tc.resourceID+`","OperationNameValue":"`+tc.operationName+`","ActivityStatusValue":"Accept"}`))
			got, err := ExtractActivityLog(structured.NewNodeReader(node))
			if err != nil {
				t.Fatal(err)
			}
			if got.Operation != tc.wantOperation || got.AgentPoolName != tc.wantPool || got.ClusterName != "aks" || got.ResourceGroup != "rg" || got.Status != ActivityStatusAccepted {
				t.Errorf("ExtractActivityLog() = %+v, want operation %q, pool %q", got, tc.wantOperation, tc.wantPool)
			}
		})
	}
	node := structured.NewLazyJSONNodeFromBytes(structured.NewDefaultLazyJSONBlockStore(), []byte(`{"_ResourceId":"/subscriptions/s/resourcegroups/rg/providers/microsoft.compute/virtualmachines/vm"}`))
	if _, err := ExtractActivityLog(structured.NewNodeReader(node)); err == nil {
		t.Error("ExtractActivityLog() returned no error for a non-AKS resource")
	}
}

func TestNormalizeRowProperties(t *testing.T) {
	testCases := []struct {
		desc           string
		row            loganalytics.Row
		wantProperties bool
	}{
		{desc: "Properties_d as a JSON string", row: loganalytics.Row{"Properties_d": `{"statusCode":"OK"}`}, wantProperties: true},
		{desc: "Properties_d as an object", row: loganalytics.Row{"Properties_d": map[string]any{"statusCode": "OK"}}, wantProperties: true},
		{desc: "Properties only", row: loganalytics.Row{"Properties": `{"statusCode":"OK"}`}, wantProperties: true},
		{desc: "Properties_d not an object", row: loganalytics.Row{"Properties_d": "not a JSON", "Properties": "[1]"}, wantProperties: false},
		{desc: "no properties", row: loganalytics.Row{}, wantProperties: false},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			tc.row["TimeGenerated"] = "2026-01-10T03:00:00Z"
			tc.row["_ResourceId"] = "/subscriptions/s/resourcegroups/rg/providers/microsoft.containerservice/managedclusters/aks"
			data, _, _, err := NormalizeRow(tc.row)
			if err != nil {
				t.Fatal(err)
			}
			got, err := ExtractActivityLog(structured.NewNodeReader(structured.NewLazyJSONNodeFromBytes(structured.NewDefaultLazyJSONBlockStore(), data)))
			if err != nil {
				t.Fatal(err)
			}
			if (got.Properties != nil) != tc.wantProperties {
				t.Errorf("Properties = %v, want present: %v", got.Properties, tc.wantProperties)
			}
			if got.Properties != nil {
				if status := structured.NewNodeReader(got.Properties).ReadStringOrDefault(structured.CompileFieldPath("statusCode"), ""); status != "OK" {
					t.Errorf("statusCode = %q, want OK", status)
				}
			}
		})
	}
}

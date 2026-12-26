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

package aksaudit

import (
	"testing"

	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
)

func TestParseAuditLogTable(t *testing.T) {
	testCases := []struct {
		value   string
		want    AuditLogTable
		wantErr bool
	}{
		{value: "AKSAuditAdmin", want: TableAKSAuditAdmin},
		{value: " aksaudit ", want: TableAKSAudit},
		{value: "AzureDiagnostics/kube-audit-admin", want: TableAzureDiagnosticsKubeAuditAdmin},
		{value: "azurediagnostics/KUBE-AUDIT", want: TableAzureDiagnosticsKubeAudit},
		{value: "AzureDiagnostics", wantErr: true},
		{value: "", wantErr: true},
	}
	for _, tc := range testCases {
		t.Run(tc.value, func(t *testing.T) {
			got, err := ParseAuditLogTable(tc.value)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ParseAuditLogTable(%q) error = %v, wantErr %v", tc.value, err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("ParseAuditLogTable(%q) = %q, want %q", tc.value, got, tc.want)
			}
		})
	}
}

func TestBuildQuery(t *testing.T) {
	cluster := aks.ClusterIdentity{Name: "my-aks"}
	testCases := []struct {
		name    string
		table   AuditLogTable
		want    string
		wantErr bool
	}{
		{
			name:  "resource-specific table",
			table: TableAKSAuditAdmin,
			want: `AKSAuditAdmin
| where _ResourceId endswith "/providers/microsoft.containerservice/managedclusters/my-aks"
| where Stage == "ResponseComplete"`,
		},
		{
			name:  "AzureDiagnostics table",
			table: TableAzureDiagnosticsKubeAudit,
			want: `AzureDiagnostics
| where Category == "kube-audit"
| where _ResourceId endswith "/providers/microsoft.containerservice/managedclusters/my-aks"
| where log_s has "ResponseComplete"
| project TimeGenerated, Category, log_s`,
		},
		{
			name:    "unsupported table",
			table:   AuditLogTable("Syslog"),
			wantErr: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BuildQuery(tc.table, cluster)
			if (err != nil) != tc.wantErr {
				t.Fatalf("BuildQuery() error = %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("BuildQuery() = \n%s\nwant\n%s", got, tc.want)
			}
		})
	}
}

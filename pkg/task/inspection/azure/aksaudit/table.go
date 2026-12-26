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
	"fmt"
	"strings"

	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
)

// AuditLogTable is the Log Analytics table (and the diagnostic log category) storing AKS audit logs.
type AuditLogTable string

const (
	// TableAKSAuditAdmin is the resource-specific table of the kube-audit-admin category. It excludes get and list requests.
	TableAKSAuditAdmin AuditLogTable = "AKSAuditAdmin"
	// TableAKSAudit is the resource-specific table of the kube-audit category including all requests.
	TableAKSAudit AuditLogTable = "AKSAudit"
	// TableAzureDiagnosticsKubeAuditAdmin is the kube-audit-admin category stored in the AzureDiagnostics table (Azure diagnostics mode).
	TableAzureDiagnosticsKubeAuditAdmin AuditLogTable = "AzureDiagnostics/kube-audit-admin"
	// TableAzureDiagnosticsKubeAudit is the kube-audit category stored in the AzureDiagnostics table (Azure diagnostics mode).
	TableAzureDiagnosticsKubeAudit AuditLogTable = "AzureDiagnostics/kube-audit"
)

// AllAuditLogTables lists the supported tables in the order of preference.
var AllAuditLogTables = []AuditLogTable{
	TableAKSAuditAdmin,
	TableAKSAudit,
	TableAzureDiagnosticsKubeAuditAdmin,
	TableAzureDiagnosticsKubeAudit,
}

// ParseAuditLogTable parses the table name case-insensitively.
func ParseAuditLogTable(value string) (AuditLogTable, error) {
	value = strings.TrimSpace(value)
	for _, table := range AllAuditLogTables {
		if strings.EqualFold(string(table), value) {
			return table, nil
		}
	}
	names := make([]string, len(AllAuditLogTables))
	for i, table := range AllAuditLogTables {
		names[i] = string(table)
	}
	return "", fmt.Errorf("unsupported table %q. Supported values are: %s", value, strings.Join(names, ", "))
}

// BuildQuery returns the KQL query reading ResponseComplete audit events of the cluster from the table.
func BuildQuery(table AuditLogTable, cluster aks.ClusterIdentity) (string, error) {
	switch table {
	case TableAKSAuditAdmin, TableAKSAudit:
		return fmt.Sprintf(`%s
| where %s
| where Stage == "ResponseComplete"`, table, cluster.ResourceIDFilter()), nil
	case TableAzureDiagnosticsKubeAuditAdmin, TableAzureDiagnosticsKubeAudit:
		category := strings.TrimPrefix(string(table), "AzureDiagnostics/")
		return fmt.Sprintf(`AzureDiagnostics
| where Category == %s
| where %s
| where log_s has "ResponseComplete"
| project TimeGenerated, Category, log_s`, azurecommon.QuoteKQLString(category), cluster.ResourceIDFilter()), nil
	default:
		return "", fmt.Errorf("unsupported table %q", table)
	}
}

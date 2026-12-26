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

package aksaudit_impl

import (
	"context"

	"github.com/GoogleCloudPlatform/khi/pkg/core/inspection/formtask"
	inspectionmetadata "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/metadata"
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/aksaudit"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
)

// inputAuditLogTableTask receives the Log Analytics table storing the AKS audit logs.
var inputAuditLogTableTask = formtask.DefineTextForm(
	aksaudit.InputAuditLogTableTaskID,
	azurecommon.PriorityForLogSourceGroup+5000,
	"Audit log table",
	"The Log Analytics table storing the AKS audit logs. Use AKSAuditAdmin or AKSAudit when the diagnostic setting uses resource-specific tables, or AzureDiagnostics/<category> when it uses the Azure diagnostics mode. AKSAuditAdmin and kube-audit-admin exclude get and list requests.",
	func(b *coretask.Binder) formtask.TextFormSpec[aksaudit.AuditLogTable] {
		suggestions := make([]string, len(aksaudit.AllAuditLogTables))
		for i, table := range aksaudit.AllAuditLogTables {
			suggestions[i] = string(table)
		}
		return formtask.TextFormSpec[aksaudit.AuditLogTable]{
			DefaultValue: func(ctx context.Context, previousValues []string) (string, error) {
				if len(previousValues) > 0 {
					return previousValues[0], nil
				}
				return string(aksaudit.TableAKSAuditAdmin), nil
			},
			Suggestions: formtask.ConstantSuggestions(suggestions...),
			Validator: func(ctx context.Context, value string) (string, error) {
				if _, err := aksaudit.ParseAuditLogTable(value); err != nil {
					return err.Error(), nil
				}
				return "", nil
			},
			Converter: func(ctx context.Context, value string) (aksaudit.AuditLogTable, error) {
				return aksaudit.ParseAuditLogTable(value)
			},
			Hint: func(ctx context.Context, value string, convertedValue any) (string, inspectionmetadata.ParameterHintType, error) {
				return "", inspectionmetadata.Info, nil
			},
		}
	},
)

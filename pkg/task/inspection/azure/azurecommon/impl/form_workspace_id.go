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

package azurecommon_impl

import (
	"context"
	"strings"

	"github.com/GoogleCloudPlatform/khi/pkg/core/inspection/formtask"
	inspectionmetadata "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/metadata"
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
)

// inputWorkspaceIDTask defines a form task to input the Log Analytics workspace ID to query.
var inputWorkspaceIDTask = formtask.DefineTextForm(
	azurecommon.InputWorkspaceIDTaskID,
	azurecommon.PriorityForResourceIdentifierGroup+5000,
	"Log Analytics workspace ID",
	"The workspace ID (GUID) of the Log Analytics workspace receiving the cluster resource logs. You can find it on the Overview page of the workspace in the Azure portal.",
	func(b *coretask.Binder) formtask.TextFormSpec[string] {
		return formtask.TextFormSpec[string]{
			DefaultValue: func(ctx context.Context, previousValues []string) (string, error) {
				if len(previousValues) > 0 {
					return previousValues[0], nil
				}
				return "", nil
			},
			Suggestions: func(ctx context.Context, value string, previousValues []string) ([]string, error) {
				return previousValues, nil
			},
			Validator: func(ctx context.Context, value string) (string, error) {
				if !azurecommon.IsGUID(strings.TrimSpace(value)) {
					return "Workspace ID must be a GUID like `00000000-0000-0000-0000-000000000000`.", nil
				}
				return "", nil
			},
			Converter: func(ctx context.Context, value string) (string, error) {
				return strings.ToLower(strings.TrimSpace(value)), nil
			},
			Hint: func(ctx context.Context, value string, convertedValue any) (string, inspectionmetadata.ParameterHintType, error) {
				return "", inspectionmetadata.Info, nil
			},
		}
	},
)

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

package akscontainer_impl

import (
	"context"

	"github.com/GoogleCloudPlatform/khi/pkg/core/inspection/formtask"
	inspectionmetadata "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/metadata"
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/akscontainer"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
)

// inputNamespacesTask receives the namespaces to read container logs from.
var inputNamespacesTask = formtask.DefineTextForm(
	akscontainer.InputNamespacesTaskID,
	azurecommon.PriorityForLogSourceGroup+4000,
	"Namespaces (Container logs)",
	"Comma or space separated namespaces to read container logs from. Leave it empty to read the container logs of all namespaces.",
	func(b *coretask.Binder) formtask.TextFormSpec[[]string] {
		return formtask.TextFormSpec[[]string]{
			DefaultValue: func(ctx context.Context, previousValues []string) (string, error) {
				if len(previousValues) > 0 {
					return previousValues[0], nil
				}
				return "", nil
			},
			Validator: func(ctx context.Context, value string) (string, error) {
				if _, err := akscontainer.ParseNamespaces(value); err != nil {
					return err.Error(), nil
				}
				return "", nil
			},
			Converter: func(ctx context.Context, value string) ([]string, error) {
				return akscontainer.ParseNamespaces(value)
			},
			Hint: func(ctx context.Context, value string, convertedValue any) (string, inspectionmetadata.ParameterHintType, error) {
				if namespaces, ok := convertedValue.([]string); ok && len(namespaces) == 0 {
					return "Container logs of all namespaces are read. They can be large.", inspectionmetadata.Info, nil
				}
				return "", inspectionmetadata.None, nil
			},
		}
	},
)

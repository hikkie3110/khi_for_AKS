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
	"testing"

	form_task_test "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/formtask/test"
	inspectionmetadata "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/metadata"
)

func TestInputWorkspaceID(t *testing.T) {
	expectedLabel := "Log Analytics workspace ID"
	expectedDescription := "The workspace ID (GUID) of the Log Analytics workspace receiving the cluster resource logs. You can find it on the Overview page of the workspace in the Azure portal."

	form_task_test.TestTextForms(t, "workspace-id", inputWorkspaceIDTask, []*form_task_test.TextFormTestCase{
		{
			Name:          "with a valid workspace ID",
			Input:         " 0B4F8FFA-1A2B-4C3D-9E8F-0123456789AB ",
			ExpectedValue: "0b4f8ffa-1a2b-4c3d-9e8f-0123456789ab",
			ExpectedFormField: inspectionmetadata.TextParameterFormField{
				ParameterFormFieldBase: inspectionmetadata.ParameterFormFieldBase{
					Label:       expectedLabel,
					Description: expectedDescription,
					HintType:    inspectionmetadata.None,
				},
				Suggestions:      []string{},
				ValidationTiming: inspectionmetadata.Change,
			},
		},
		{
			Name:          "with an invalid workspace ID",
			Input:         "my-workspace",
			ExpectedValue: "",
			ExpectedFormField: inspectionmetadata.TextParameterFormField{
				ParameterFormFieldBase: inspectionmetadata.ParameterFormFieldBase{
					Label:       expectedLabel,
					Description: expectedDescription,
					Hint:        "Workspace ID must be a GUID like `00000000-0000-0000-0000-000000000000`.",
					HintType:    inspectionmetadata.Error,
				},
				Suggestions:      []string{},
				ValidationTiming: inspectionmetadata.Change,
			},
		},
	})
}

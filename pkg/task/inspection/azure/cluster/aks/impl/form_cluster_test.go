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

package aks_impl

import (
	"testing"
	"time"

	form_task_test "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/formtask/test"
	inspectionmetadata "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/metadata"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
)

func TestInputCluster(t *testing.T) {
	expectedLabel := "Cluster name or resource ID"
	expectedDescription := "The AKS cluster name, or the cluster resource ID (/subscriptions/<subscription ID>/resourceGroups/<resource group>/providers/Microsoft.ContainerService/managedClusters/<cluster name>) to distinguish clusters with the same name sending logs to the workspace."

	form_task_test.TestTextForms(t, "cluster", inputClusterTask, []*form_task_test.TextFormTestCase{
		{
			Name:          "with an empty value",
			Input:         "",
			ExpectedValue: aks.ClusterIdentity{},
			ExpectedFormField: inspectionmetadata.TextParameterFormField{
				ParameterFormFieldBase: inspectionmetadata.ParameterFormFieldBase{
					Label:       expectedLabel,
					Description: expectedDescription,
					Hint:        `"" is not a valid AKS cluster name. It must start with an alphanumeric character and contain only alphanumeric characters, underscores and hyphens (up to 63 characters)`,
					HintType:    inspectionmetadata.Error,
				},
				Suggestions:      []string{},
				ValidationTiming: inspectionmetadata.Change,
			},
		},
		{
			Name:          "with a cluster name",
			Input:         "my-cluster",
			ExpectedValue: aks.ClusterIdentity{Name: "my-cluster"},
			ExpectedFormField: inspectionmetadata.TextParameterFormField{
				ParameterFormFieldBase: inspectionmetadata.ParameterFormFieldBase{
					Label:       expectedLabel,
					Description: expectedDescription,
					Hint:        "Logs from every cluster with this name in the workspace are included. Specify the resource ID to narrow down to a single cluster.",
					HintType:    inspectionmetadata.Info,
				},
				Suggestions:      []string{},
				ValidationTiming: inspectionmetadata.Change,
			},
		},
		{
			Name:  "with a cluster resource ID",
			Input: "/subscriptions/0b4f8ffa-1a2b-4c3d-9e8f-0123456789ab/resourceGroups/rg/providers/Microsoft.ContainerService/managedClusters/my-cluster",
			ExpectedValue: aks.ClusterIdentity{
				Name:       "my-cluster",
				ResourceID: "/subscriptions/0b4f8ffa-1a2b-4c3d-9e8f-0123456789ab/resourcegroups/rg/providers/microsoft.containerservice/managedclusters/my-cluster",
			},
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
	})
}

func TestGetSuggestedFileName(t *testing.T) {
	start := time.Date(2026, 1, 2, 3, 4, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	want := "my-cluster-2026_01_02_0304-2026_01_02_0404.khi"
	if got := getSuggestedFileName("my-cluster", start, end); got != want {
		t.Errorf("getSuggestedFileName() = %q, want %q", got, want)
	}
}

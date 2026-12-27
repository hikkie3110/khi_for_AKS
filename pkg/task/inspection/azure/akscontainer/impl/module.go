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

// Package akscontainer_impl implements the tasks reading container logs of AKS clusters from the ContainerLogV2 table of Log Analytics.
package akscontainer_impl

import (
	coreinspection "github.com/GoogleCloudPlatform/khi/pkg/core/inspection"
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

// Module declares the tasks building container timelines from the ContainerLogV2 table.
var Module = coreinspection.Module{
	Name: "azure/akscontainer",
	Scope: coreinspection.Scope{
		inspectioncore.InspectionTypeLabelKeyLogSource:    azurecommon.LogSourceLogAnalytics,
		inspectioncore.InspectionTypeLabelKeyEnvironment:  azurecommon.EnvironmentAzure,
		inspectioncore.InspectionTypeLabelKeyBasePlatform: "kubernetes",
		azurecommon.InspectionTypeLabelKeyClusterType:     aks.ClusterTypeAKS,
	},
	Tasks: []coretask.UntypedTask{
		inputNamespacesTask,
		containerLogQueryTask,
		logIngesterTask,
		logGrouperTask,
		logToTimelineMapperTask,
		tailTask,
	},
}

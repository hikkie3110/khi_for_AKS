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

// Package aksevent_impl implements the tasks reading Kubernetes events of AKS clusters from the KubeEvents table of Log Analytics.
package aksevent_impl

import (
	coreinspection "github.com/GoogleCloudPlatform/khi/pkg/core/inspection"
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

// Module declares the tasks building Kubernetes resource timelines from the KubeEvents table.
var Module = coreinspection.Module{
	Name: "azure/aksevent",
	Scope: coreinspection.Scope{
		inspectioncore.InspectionTypeLabelKeyLogSource:    azurecommon.LogSourceLogAnalytics,
		inspectioncore.InspectionTypeLabelKeyEnvironment:  azurecommon.EnvironmentAzure,
		inspectioncore.InspectionTypeLabelKeyBasePlatform: "kubernetes",
		azurecommon.InspectionTypeLabelKeyClusterType:     aks.ClusterTypeAKS,
	},
	Tasks: []coretask.UntypedTask{
		eventQueryTask,
		logIngesterTask,
		logGrouperTask,
		logToTimelineMapperTask,
	},
}

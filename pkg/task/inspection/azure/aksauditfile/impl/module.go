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

package aksauditfile_impl

import (
	coreinspection "github.com/GoogleCloudPlatform/khi/pkg/core/inspection"
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/aksauditfile"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

// Module declares the inspection type and the tasks that build timelines from AKS audit logs exported to a storage account.
var Module = coreinspection.Module{
	Name: "azure/aksauditfile",
	Scope: coreinspection.Scope{
		inspectioncore.InspectionTypeLabelKeyLogSource:    "file",
		inspectioncore.InspectionTypeLabelKeyEnvironment:  aksauditfile.EnvironmentAzureStorageExport,
		inspectioncore.InspectionTypeLabelKeyBasePlatform: "kubernetes",
	},
	InspectionTypes: []coreinspection.InspectionType{aksauditfile.AKSAuditLogFilesInspectionType},
	FeatureAxisValues: []inspectioncore.FeatureAxisValueGroup{
		{
			AxisKey: inspectioncore.FeatureAxisKeySource,
			Values: []inspectioncore.FeatureAxisValue{
				{
					Value:       "Azure Storage export",
					Description: "Resource logs exported to an Azure Storage account by a diagnostic setting",
					Icon:        "upload",
					Order:       310,
				},
			},
		},
	},
	Tasks: []coretask.UntypedTask{
		inputAuditLogFilesTask,
		auditLogFileReaderTask,
		nonEventAuditLogFilterTask,
		auditLogExtractorTask,
		auditLogErrorExtractorTask,
		auditLogParserTailTask,
	},
}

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
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/aksauditfile"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/common/k8saudit"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
	ossk8s "github.com/GoogleCloudPlatform/khi/pkg/task/inspection/oss/k8s"
)

var (
	sourceAzureStorageExport = inspectioncore.FeatureAxisSource.NewLabel("Azure Storage export")
	costAuditLogFile         = inspectioncore.CostMedium.WithTooltip("Processing time and memory grow with the uploaded file size.")
)

// auditLogExtractorTask provides K8sAuditLogExtractor for the audit events in the uploaded file.
var auditLogExtractorTask = coretask.DefineConstant(
	aksauditfile.AuditLogExtractorTaskID,
	ossk8s.ExtractOSSK8sAuditLog,
)

// auditLogErrorExtractorTask provides K8sAuditLogErrorExtractor for the audit events in the uploaded file.
var auditLogErrorExtractorTask = coretask.DefineConstant(
	aksauditfile.AuditLogErrorExtractorTaskID,
	ossk8s.ExtractOSSK8sAuditLogError,
)

// auditLogParserTailTask waits for all Kubernetes audit log mappers so that selecting the Kubernetes Audit Logs feature runs them.
var auditLogParserTailTask = coretask.DefineTailTask(
	aksauditfile.AuditLogParserTailTaskID,
	[]coretask.Dependency{
		k8saudit.NonSuccessLogLogToTimelineMapperTaskID.Ref(),
		k8saudit.NamespaceRequestLogToTimelineMapperTaskID.Ref(),
		k8saudit.ResourceRevisionLogToTimelineMapperTaskID.Ref(),
		k8saudit.ConditionLogToTimelineMapperTaskID.Ref(),
		k8saudit.ResourceOwnerReferenceTimelineMapperTaskID.Ref(),
		k8saudit.PodPhaseLogToTimelineMapperTaskID.Ref(),
		k8saudit.EndpointResourceLogToTimelineMapperTaskID.Ref(),
		k8saudit.ContainerLogToTimelineMapperTaskID.Ref(),
	},
	inspectioncore.FeatureTaskLabel(inspectioncore.FeatureTaskSpec{
		Title:          "Kubernetes Audit Logs",
		Description:    "API requests, errors, and resource changes parsed from AKS audit logs exported to a storage account.",
		Order:          1000,
		DefaultEnabled: true,
		Labels: []inspectioncore.FeatureLabel{
			inspectioncore.DomainCoreKubernetes,
			sourceAzureStorageExport,
			costAuditLogFile,
		},
	}),
)

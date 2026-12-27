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

	inspectiontaskbase "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/taskbase"
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/aksaudit"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/common/k8saudit"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
	ossk8s "github.com/GoogleCloudPlatform/khi/pkg/task/inspection/oss/k8s"
)

var costAKSAuditLog = inspectioncore.CostMedium.WithTooltip("Query time and memory grow with the request volume of the cluster. AKSAudit and kube-audit include get and list requests and can be much larger than AKSAuditAdmin.")

// aksK8sAuditLogExtractorTask provides K8sAuditLogExtractor for AKS audit logs with the cluster name given by the user.
var aksK8sAuditLogExtractorTask = inspectiontaskbase.DefineInspectionTask(aksaudit.AKSK8sAuditLogExtractorTaskID, func(b *coretask.Binder) inspectiontaskbase.InspectionTaskFunc[k8saudit.K8sAuditLogExtractor] {
	cluster := coretask.Use(b, aks.InputClusterTaskID.Ref())
	return func(ctx context.Context, taskMode inspectioncore.InspectionTaskModeType) (k8saudit.K8sAuditLogExtractor, error) {
		return ossk8s.NewK8sAuditLogExtractor(cluster.Get(ctx).Name), nil
	}
})

// aksK8sAuditLogErrorExtractorTask provides K8sAuditLogErrorExtractor for AKS audit logs.
var aksK8sAuditLogErrorExtractorTask = coretask.DefineConstant(
	aksaudit.AKSK8sAuditLogErrorExtractorTaskID,
	ossk8s.ExtractOSSK8sAuditLogError,
)

// aksK8sAuditLogParserTailTask waits for all Kubernetes audit log mappers so that selecting the Kubernetes Audit Logs feature runs them.
var aksK8sAuditLogParserTailTask = coretask.DefineTailTask(
	aksaudit.AKSK8sAuditLogParserTailTaskID,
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
		Description:    "API requests, errors, and resource changes parsed from AKS audit logs (kube-audit or kube-audit-admin) in the Log Analytics workspace.",
		Order:          1000,
		DefaultEnabled: true,
		Labels: []inspectioncore.FeatureLabel{
			inspectioncore.DomainCoreKubernetes,
			azurecommon.SourceAzureMonitorLogs,
			costAKSAuditLog,
		},
	}),
)

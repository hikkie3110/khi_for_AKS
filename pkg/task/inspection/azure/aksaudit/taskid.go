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

package aksaudit

import (
	"github.com/GoogleCloudPlatform/khi/pkg/core/task/taskid"
	"github.com/GoogleCloudPlatform/khi/pkg/model/log"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/common/k8saudit"
)

// AKSAuditTaskIDPrefix is the prefix of task IDs used in AKS audit log tasks.
const AKSAuditTaskIDPrefix = "khi.azure/aks-audit/"

// InputAuditLogTableTaskID is the task ID for the Log Analytics table to read AKS audit logs from.
var InputAuditLogTableTaskID = taskid.NewDefaultImplementationID[AuditLogTable](AKSAuditTaskIDPrefix + "input-audit-log-table")

// AuditLogQueryTaskID is the task ID for querying AKS audit logs from Log Analytics.
var AuditLogQueryTaskID = taskid.NewDefaultImplementationID[[]*log.Log](AKSAuditTaskIDPrefix + "query")

// NonEventAuditLogFilterTaskID is the task ID providing non-Event AKS audit logs to the common Kubernetes audit log parser.
var NonEventAuditLogFilterTaskID = taskid.NewImplementationID(k8saudit.K8sAuditLogProviderRef, "aks")

// AKSK8sAuditLogExtractorTaskID is the task ID for extracting AKS audit log fields.
var AKSK8sAuditLogExtractorTaskID = taskid.NewImplementationID(k8saudit.K8sAuditLogExtractorRef, "aks")

// AKSK8sAuditLogErrorExtractorTaskID is the task ID for extracting errors from AKS audit logs.
var AKSK8sAuditLogErrorExtractorTaskID = taskid.NewImplementationID(k8saudit.K8sAuditLogErrorExtractorRef, "aks")

// AKSK8sAuditLogParserTailTaskID is the task ID for the AKS audit log parser tail.
var AKSK8sAuditLogParserTailTaskID = taskid.NewImplementationID(k8saudit.K8sAuditLogParserTailRef, "aks")

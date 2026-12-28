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

package aksauditfile

import (
	"github.com/GoogleCloudPlatform/khi/pkg/core/task/taskid"
	"github.com/GoogleCloudPlatform/khi/pkg/model/log"
	"github.com/GoogleCloudPlatform/khi/pkg/server/upload"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/common/k8saudit"
)

// AKSAuditFileTaskIDPrefix is the prefix of task IDs used in the AKS exported audit log file tasks.
const AKSAuditFileTaskIDPrefix = "khi.azure/aks-audit-file/"

// InputAuditLogFilesFormTaskID is the task ID for the exported audit log file upload form.
var InputAuditLogFilesFormTaskID = taskid.NewDefaultImplementationID[upload.UploadResult](AKSAuditFileTaskIDPrefix + "form/audit-log-files")

// AuditLogFileReaderTaskID is the task ID for reading the uploaded exported audit log files.
var AuditLogFileReaderTaskID = taskid.NewDefaultImplementationID[[]*log.Log](AKSAuditFileTaskIDPrefix + "audit-log-reader")

// NonEventAuditLogFilterTaskID is the task ID providing non-Event audit logs of the uploaded files to the common Kubernetes audit log parser.
var NonEventAuditLogFilterTaskID = taskid.NewImplementationID(k8saudit.K8sAuditLogProviderRef, "aks-file")

// AuditLogExtractorTaskID is the task ID for extracting the audit log fields of the uploaded files.
var AuditLogExtractorTaskID = taskid.NewImplementationID(k8saudit.K8sAuditLogExtractorRef, "aks-file")

// AuditLogErrorExtractorTaskID is the task ID for extracting errors from the audit logs of the uploaded files.
var AuditLogErrorExtractorTaskID = taskid.NewImplementationID(k8saudit.K8sAuditLogErrorExtractorRef, "aks-file")

// AuditLogParserTailTaskID is the task ID for the audit log parser tail of the uploaded files.
var AuditLogParserTailTaskID = taskid.NewImplementationID(k8saudit.K8sAuditLogParserTailRef, "aks-file")

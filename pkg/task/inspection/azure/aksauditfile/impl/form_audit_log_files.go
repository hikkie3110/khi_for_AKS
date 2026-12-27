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
	"github.com/GoogleCloudPlatform/khi/pkg/core/inspection/formtask"
	"github.com/GoogleCloudPlatform/khi/pkg/server/upload"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/aksauditfile"
)

// inputAuditLogFilesTask receives the AKS audit log file exported to a storage account that the user uploads.
var inputAuditLogFilesTask = formtask.DefineFileForm(
	aksauditfile.InputAuditLogFilesFormTaskID,
	1000,
	"Exported Audit Log File",
	`Upload a PT1H.json blob of the insights-logs-kube-audit or insights-logs-kube-audit-admin container, or blobs concatenated into a file`,
	&upload.JSONLineUploadFileVerifier{MaxLineSizeInBytes: 1024 * 1024 * 1024},
)

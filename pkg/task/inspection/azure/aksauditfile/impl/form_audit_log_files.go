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
	"fmt"
	"io"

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
	&exportedAuditLogFileVerifier{},
)

// exportedAuditLogFileVerifier accepts the files ParseExportedAuditLogs can read, including JSON values spanning multiple lines, and that contain the logs of a single cluster.
type exportedAuditLogFileVerifier struct{}

var _ upload.UploadFileVerifier = (*exportedAuditLogFileVerifier)(nil)

// Verify implements upload.UploadFileVerifier.
func (v *exportedAuditLogFileVerifier) Verify(storeProvider upload.UploadFileStoreProvider, token upload.UploadToken) error {
	reader, err := storeProvider.Read(token)
	if err != nil {
		return fmt.Errorf("failed to read the uploaded file: %w", err)
	}
	defer reader.Close()
	data, err := io.ReadAll(reader)
	if err != nil {
		return fmt.Errorf("failed to read the uploaded file: %w", err)
	}
	parsed, err := aksauditfile.ParseExportedAuditLogs(data)
	if err != nil {
		return err
	}
	if len(parsed.Logs) == 0 {
		return fmt.Errorf("the file has no kube-apiserver audit event in the ResponseComplete stage")
	}
	return parsed.VerifySingleCluster()
}

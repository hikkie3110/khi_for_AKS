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
	"context"
	"fmt"
	"io"
	"log/slog"
	"slices"

	"github.com/GoogleCloudPlatform/khi/pkg/common/khictx"
	"github.com/GoogleCloudPlatform/khi/pkg/common/structured"
	"github.com/GoogleCloudPlatform/khi/pkg/common/typedmap"
	inspectionmetadata "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/metadata"
	inspectiontaskbase "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/taskbase"
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	"github.com/GoogleCloudPlatform/khi/pkg/model/log"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/aksauditfile"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

// auditLogFileReaderTask reads the audit events from the uploaded exported file and returns them sorted by timestamp.
var auditLogFileReaderTask = inspectiontaskbase.DefineInspectionTask(
	aksauditfile.AuditLogFileReaderTaskID,
	func(b *coretask.Binder) inspectiontaskbase.InspectionTaskFunc[[]*log.Log] {
		auditLogFiles := coretask.Use(b, aksauditfile.InputAuditLogFilesFormTaskID.Ref())
		return func(ctx context.Context, taskMode inspectioncore.InspectionTaskModeType) ([]*log.Log, error) {
			if taskMode == inspectioncore.TaskModeDryRun {
				return []*log.Log{}, nil
			}
			result := auditLogFiles.Get(ctx)
			reader, err := result.GetReader()
			if err != nil {
				return nil, fmt.Errorf("failed to open the uploaded file: %w", err)
			}
			defer reader.Close()
			data, err := io.ReadAll(reader)
			if err != nil {
				return nil, fmt.Errorf("failed to read the uploaded file: %w", err)
			}
			parsed, err := aksauditfile.ParseExportedAuditLogs(data)
			if err != nil {
				return nil, fmt.Errorf("failed to parse the uploaded file: %w", err)
			}
			if err := parsed.VerifySingleCluster(); err != nil {
				return nil, err
			}
			if parsed.SkippedRecords > 0 {
				slog.WarnContext(ctx, "skipped records that are not audit events or are malformed", "count", parsed.SkippedRecords)
			}

			idGen := khictx.MustGetValue(ctx, inspectioncore.IDGenerator)
			builder := structured.NewDefaultLazyJSONBlockStore().NewBuilder(100, 256*1024)
			logs := make([]*log.Log, 0, len(parsed.Logs))
			for _, exported := range parsed.Logs {
				node := builder.Add(exported.Data)
				logs = append(logs, log.NewLogWithTimestamp(idGen, structured.NewNodeReader(node), exported.Timestamp))
			}
			builder.Flush()
			slices.SortStableFunc(logs, func(a, b *log.Log) int {
				return a.Timestamp.Compare(b.Timestamp)
			})

			metadataSet := khictx.MustGetValue(ctx, inspectionmetadata.MapContextKey)
			header := typedmap.GetOrDefault(metadataSet, inspectionmetadata.HeaderMetadataKey, &inspectionmetadata.HeaderMetadata{})
			if len(logs) > 0 {
				header.StartTimeUnixSeconds = logs[0].Timestamp.Unix()
				header.EndTimeUnixSeconds = logs[len(logs)-1].Timestamp.Unix()
			}
			return logs, nil
		}
	},
)

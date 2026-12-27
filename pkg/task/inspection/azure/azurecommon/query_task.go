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

package azurecommon

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
	"github.com/GoogleCloudPlatform/khi/pkg/common/khictx"
	"github.com/GoogleCloudPlatform/khi/pkg/common/structured"
	"github.com/GoogleCloudPlatform/khi/pkg/common/typedmap"
	inspectionmetadata "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/metadata"
	"github.com/GoogleCloudPlatform/khi/pkg/core/inspection/progress"
	inspectiontaskbase "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/taskbase"
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	"github.com/GoogleCloudPlatform/khi/pkg/core/task/taskid"
	"github.com/GoogleCloudPlatform/khi/pkg/model/log"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

// IngestionDelayMargin is added to the end of the TimeGenerated range of queries filtering rows by another timestamp column.
// TimeGenerated is the time a row was collected, which can be later than the time the log was written on the cluster.
const IngestionDelayMargin = 15 * time.Minute

// LogAnalyticsQuery is a KQL query to run against a Log Analytics workspace.
type LogAnalyticsQuery struct {
	// WorkspaceID is the Log Analytics workspace ID (customer ID).
	WorkspaceID string
	// Query is the KQL query. The time range is given separately with StartTime and EndTime.
	Query string
	// StartTime is the inclusive start of the query time range.
	StartTime time.Time
	// EndTime is the exclusive end of the query time range.
	EndTime time.Time
}

// LogAnalyticsRowConverter converts a Log Analytics result row into a JSON document and its timestamp.
// It returns ok=false when the row must be skipped.
type LogAnalyticsRowConverter func(row loganalytics.Row) (data []byte, timestamp time.Time, ok bool, err error)

// LogAnalyticsQuerySource provides the query and the row converter for DefineLogAnalyticsQueryTask.
type LogAnalyticsQuerySource struct {
	// Query builds the query to run.
	Query func(ctx context.Context) (LogAnalyticsQuery, error)
	// Converter converts each result row into a log.
	Converter LogAnalyticsRowConverter
}

// DefineLogAnalyticsQueryTask defines a task that runs a KQL query on a Log Analytics workspace and returns the result rows as logs sorted by timestamp.
// In dry run mode, the task only records the query in the inspection metadata.
func DefineLogAnalyticsQueryTask(taskID taskid.TaskImplementationID[[]*log.Log], queryName string, bind func(b *coretask.Binder) LogAnalyticsQuerySource, labelOpts ...coretask.LabelOpt) coretask.Task[[]*log.Log] {
	return inspectiontaskbase.DefineInspectionTask(taskID, func(b *coretask.Binder) inspectiontaskbase.InspectionTaskFunc[[]*log.Log] {
		clientInput := coretask.Use(b, LogAnalyticsClientTaskID.Ref())
		source := bind(b)
		return func(ctx context.Context, taskMode inspectioncore.InspectionTaskModeType) ([]*log.Log, error) {
			query, err := source.Query(ctx)
			if err != nil {
				return nil, fmt.Errorf("failed to build the Log Analytics query: %w", err)
			}
			recordQuery(ctx, taskID.String(), queryName, query)
			if taskMode == inspectioncore.TaskModeDryRun {
				return []*log.Log{}, nil
			}

			rows, err := clientInput.Get(ctx).Query(ctx, query.WorkspaceID, query.Query, query.StartTime, query.EndTime)
			if err != nil {
				return nil, fmt.Errorf("failed to run the Log Analytics query %s: %w", queryName, err)
			}
			return RowsToLogs(ctx, rows, source.Converter)
		}
	}, labelOpts...)
}

// RowsToLogs converts Log Analytics result rows into logs sorted by timestamp. Rows failed to convert are skipped with a warning.
func RowsToLogs(ctx context.Context, rows []loganalytics.Row, converter LogAnalyticsRowConverter) ([]*log.Log, error) {
	idGen := khictx.MustGetValue(ctx, inspectioncore.IDGenerator)
	blockStore := structured.NewDefaultLazyJSONBlockStore()
	builder := blockStore.NewBuilder(100, 256*1024)
	logs := make([]*log.Log, 0, len(rows))
	skipped := 0
	err := progress.ForEach(ctx, rows, func(i int, row loganalytics.Row) error {
		data, timestamp, ok, err := converter(row)
		if err != nil {
			skipped++
			slog.WarnContext(ctx, "failed to convert a Log Analytics row", "index", i, "error", err)
			return nil
		}
		if !ok {
			return nil
		}
		node := builder.Add(data)
		logs = append(logs, log.NewLogWithTimestamp(idGen, structured.NewNodeReader(node), timestamp))
		return nil
	}, progress.WithUnit("rows"))
	if err != nil {
		return nil, err
	}
	builder.Flush()
	if skipped > 0 {
		slog.WarnContext(ctx, fmt.Sprintf("%d of %d Log Analytics rows were skipped because they could not be converted", skipped, len(rows)))
	}
	slices.SortStableFunc(logs, func(a, b *log.Log) int {
		return a.Timestamp.Compare(b.Timestamp)
	})
	return logs, nil
}

func recordQuery(ctx context.Context, id string, queryName string, query LogAnalyticsQuery) {
	metadata, err := khictx.GetValue(ctx, inspectionmetadata.MapContextKey)
	if err != nil {
		return
	}
	queryInfo, found := typedmap.Get(metadata, inspectionmetadata.QueryMetadataKey)
	if !found {
		return
	}
	queryText := fmt.Sprintf("// Workspace: %s\n// Time range: %s ~ %s\n%s", query.WorkspaceID, query.StartTime.UTC().Format(time.RFC3339), query.EndTime.UTC().Format(time.RFC3339), query.Query)
	queryInfo.SetQuery(id, queryName, queryText)
}

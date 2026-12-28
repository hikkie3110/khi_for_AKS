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

// Package aksactivity defines the contract of the tasks reading AKS management operations from the AzureActivity table of Log Analytics.
package aksactivity

import (
	inspectiontaskbase "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/taskbase"
	"github.com/GoogleCloudPlatform/khi/pkg/core/task/taskid"
	"github.com/GoogleCloudPlatform/khi/pkg/model/log"
)

// AKSActivityTaskIDPrefix is the prefix of task IDs used in AKS activity log tasks.
const AKSActivityTaskIDPrefix = "khi.azure/aks-activity/"

// ActivityQueryTaskID is the task ID for querying AKS operations from the AzureActivity table.
var ActivityQueryTaskID = taskid.NewDefaultImplementationID[[]*log.Log](AKSActivityTaskIDPrefix + "query")

// LogIngesterTaskID is the task ID to finalize the activity logs to be included in the final output.
var LogIngesterTaskID = taskid.NewDefaultImplementationID[struct{}](AKSActivityTaskIDPrefix + "log-ingester")

// LogGrouperTaskID is the task ID for grouping activity logs by the cluster or the agent pool.
var LogGrouperTaskID = taskid.NewDefaultImplementationID[inspectiontaskbase.LogGroupMap](AKSActivityTaskIDPrefix + "grouper")

// LogToTimelineMapperTaskID is the task ID for adding activity logs to the timelines of clusters, agent pools and operations.
var LogToTimelineMapperTaskID = taskid.NewDefaultImplementationID[struct{}](AKSActivityTaskIDPrefix + "timeline-mapper")

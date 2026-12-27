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

// Package aksnode defines the contract of the tasks reading node logs of AKS clusters from the Syslog table of Log Analytics.
package aksnode

import (
	inspectiontaskbase "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/taskbase"
	"github.com/GoogleCloudPlatform/khi/pkg/core/task/taskid"
	"github.com/GoogleCloudPlatform/khi/pkg/model/log"
)

// AKSNodeTaskIDPrefix is the prefix of task IDs used in AKS node log tasks.
const AKSNodeTaskIDPrefix = "khi.azure/aks-node/"

// SyslogQueryTaskID is the task ID for querying node logs from the Syslog table.
var SyslogQueryTaskID = taskid.NewDefaultImplementationID[[]*log.Log](AKSNodeTaskIDPrefix + "query")

// LogIngesterTaskID is the task ID to finalize the node logs to be included in the final output.
var LogIngesterTaskID = taskid.NewDefaultImplementationID[struct{}](AKSNodeTaskIDPrefix + "log-ingester")

// LogGrouperTaskID is the task ID for grouping node logs by node and process.
var LogGrouperTaskID = taskid.NewDefaultImplementationID[inspectiontaskbase.LogGroupMap](AKSNodeTaskIDPrefix + "grouper")

// LogToTimelineMapperTaskID is the task ID for adding node logs to the timelines of their nodes and processes.
var LogToTimelineMapperTaskID = taskid.NewDefaultImplementationID[struct{}](AKSNodeTaskIDPrefix + "timeline-mapper")

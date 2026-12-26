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
	"time"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
	"github.com/GoogleCloudPlatform/khi/pkg/core/task/taskid"
)

// AzureCommonTaskIDPrefix is the prefix of task IDs shared by Azure inspection tasks.
const AzureCommonTaskIDPrefix = "khi.azure/common/"

// InputWorkspaceIDTaskID is the task ID for the Log Analytics workspace ID (customer ID) to query.
var InputWorkspaceIDTaskID = taskid.NewDefaultImplementationID[string](AzureCommonTaskIDPrefix + "input-workspace-id")

// InputDurationTaskID is the task ID for the duration of the log query.
var InputDurationTaskID = taskid.NewDefaultImplementationID[time.Duration](AzureCommonTaskIDPrefix + "input-duration")

// InputEndTimeTaskID is the task ID for the end time of the log query.
var InputEndTimeTaskID = taskid.NewDefaultImplementationID[time.Time](AzureCommonTaskIDPrefix + "input-end-time")

// InputStartTimeTaskID is the task ID for the start time of the log query. This is computed from InputDurationTask and InputEndTimeTask.
var InputStartTimeTaskID = taskid.NewDefaultImplementationID[time.Time](AzureCommonTaskIDPrefix + "input-start-time")

// LogAnalyticsClientTaskID is the task ID providing the Log Analytics client used by Azure log query tasks.
var LogAnalyticsClientTaskID = taskid.NewDefaultImplementationID[loganalytics.Client](AzureCommonTaskIDPrefix + "log-analytics-client")

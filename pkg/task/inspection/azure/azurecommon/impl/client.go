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

package azurecommon_impl

import (
	"context"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
	inspectiontaskbase "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/taskbase"
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

// logAnalyticsClientTask provides the Log Analytics client authenticated with the default Azure credential chain.
var logAnalyticsClientTask = inspectiontaskbase.DefineInspectionTask(azurecommon.LogAnalyticsClientTaskID, func(b *coretask.Binder) inspectiontaskbase.InspectionTaskFunc[loganalytics.Client] {
	return func(ctx context.Context, taskMode inspectioncore.InspectionTaskModeType) (loganalytics.Client, error) {
		return loganalytics.NewDefaultClient()
	}
})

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

package aksactivity_impl

import (
	"context"

	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/aksactivity"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
)

// activityQueryTask queries the management operations of the AKS cluster and its agent pools from the AzureActivity table.
var activityQueryTask = azurecommon.DefineLogAnalyticsQueryTask(
	aksactivity.ActivityQueryTaskID,
	"AKS activity logs",
	func(b *coretask.Binder) azurecommon.LogAnalyticsQuerySource {
		workspaceID := coretask.Use(b, azurecommon.InputWorkspaceIDTaskID.Ref())
		startTime := coretask.Use(b, azurecommon.InputStartTimeTaskID.Ref())
		endTime := coretask.Use(b, azurecommon.InputEndTimeTaskID.Ref())
		cluster := coretask.Use(b, aks.InputClusterTaskID.Ref())
		return azurecommon.LogAnalyticsQuerySource{
			Query: func(ctx context.Context) (azurecommon.LogAnalyticsQuery, error) {
				query, err := aksactivity.BuildQuery(cluster.Get(ctx))
				if err != nil {
					return azurecommon.LogAnalyticsQuery{}, err
				}
				return azurecommon.LogAnalyticsQuery{
					WorkspaceID: workspaceID.Get(ctx),
					Query:       query,
					StartTime:   startTime.Get(ctx),
					EndTime:     endTime.Get(ctx),
				}, nil
			},
			Converter: aksactivity.NormalizeRow,
		}
	},
)

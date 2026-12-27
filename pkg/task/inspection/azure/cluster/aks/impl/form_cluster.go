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

package aks_impl

import (
	"context"
	"strings"

	"github.com/GoogleCloudPlatform/khi/pkg/core/inspection/formtask"
	inspectionmetadata "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/metadata"
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
)

// inputClusterTask receives the AKS cluster name or resource ID from the user.
var inputClusterTask = formtask.DefineTextForm(
	aks.InputClusterTaskID,
	azurecommon.PriorityForResourceIdentifierGroup+4000,
	"Cluster name or resource ID",
	"The AKS cluster name, or the cluster resource ID (/subscriptions/<subscription ID>/resourceGroups/<resource group>/providers/Microsoft.ContainerService/managedClusters/<cluster name>) to distinguish clusters with the same name sending logs to the workspace.",
	func(b *coretask.Binder) formtask.TextFormSpec[aks.ClusterIdentity] {
		return formtask.TextFormSpec[aks.ClusterIdentity]{
			DefaultValue: func(ctx context.Context, previousValues []string) (string, error) {
				if len(previousValues) > 0 {
					return previousValues[0], nil
				}
				return "", nil
			},
			Suggestions: func(ctx context.Context, value string, previousValues []string) ([]string, error) {
				return previousValues, nil
			},
			Validator: func(ctx context.Context, value string) (string, error) {
				if _, err := aks.ParseClusterIdentity(value); err != nil {
					return err.Error(), nil
				}
				return "", nil
			},
			Converter: func(ctx context.Context, value string) (aks.ClusterIdentity, error) {
				// The empty default value must be converted without an error to show the form before the user fills it.
				if strings.TrimSpace(value) == "" {
					return aks.ClusterIdentity{}, nil
				}
				return aks.ParseClusterIdentity(value)
			},
			Hint: func(ctx context.Context, value string, convertedValue any) (string, inspectionmetadata.ParameterHintType, error) {
				cluster := convertedValue.(aks.ClusterIdentity)
				if cluster.ResourceID == "" {
					return "Logs from every cluster with this name in the workspace are included. Specify the resource ID to narrow down to a single cluster.", inspectionmetadata.Info, nil
				}
				return "", inspectionmetadata.Info, nil
			},
		}
	},
)

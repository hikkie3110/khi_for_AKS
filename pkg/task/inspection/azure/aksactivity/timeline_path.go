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

package aksactivity

import (
	"context"
	"log/slog"

	"github.com/GoogleCloudPlatform/khi/pkg/common/khictx"
	khifilev6 "github.com/GoogleCloudPlatform/khi/pkg/model/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

// MustResourceGroupTimeline returns the root timeline path for an Azure resource group.
func MustResourceGroupTimeline(ctx context.Context, resourceGroup string) *khifilev6.TimelinePath {
	if resourceGroup == "" {
		resourceGroup = "unknown"
		slog.WarnContext(ctx, "resourceGroup is empty, using unknown instead")
	}
	builder := khictx.MustGetValue(ctx, inspectioncore.Builder)
	return builder.TimelineAccumulator.GetPath(nil, khifilev6.PathSegment{Name: resourceGroup, Type: TimelineTypeAzureResourceGroup})
}

// MustAKSClusterTimeline returns the timeline path for an AKS cluster under a resource group.
func MustAKSClusterTimeline(ctx context.Context, resourceGroupPath *khifilev6.TimelinePath, clusterName string) *khifilev6.TimelinePath {
	if resourceGroupPath == nil || resourceGroupPath.Type.GetId() != TimelineTypeAzureResourceGroup.GetId() {
		panic("parent timeline path must be Azure resource group type")
	}
	if clusterName == "" {
		clusterName = "unknown"
		slog.WarnContext(ctx, "clusterName is empty, using unknown instead")
	}
	builder := khictx.MustGetValue(ctx, inspectioncore.Builder)
	return builder.TimelineAccumulator.GetPath(resourceGroupPath, khifilev6.PathSegment{Name: clusterName, Type: TimelineTypeAKS})
}

// MustAKSAgentPoolTimeline returns the timeline path for an agent pool under an AKS cluster.
func MustAKSAgentPoolTimeline(ctx context.Context, clusterPath *khifilev6.TimelinePath, agentPoolName string) *khifilev6.TimelinePath {
	if clusterPath == nil || clusterPath.Type.GetId() != TimelineTypeAKS.GetId() {
		panic("parent timeline path must be AKS type")
	}
	if agentPoolName == "" {
		agentPoolName = "unknown"
		slog.WarnContext(ctx, "agentPoolName is empty, using unknown instead")
	}
	builder := khictx.MustGetValue(ctx, inspectioncore.Builder)
	agentPoolsPath := builder.TimelineAccumulator.GetPath(clusterPath, khifilev6.PathSegment{Name: "agentpools", Type: TimelineTypeAKSAgentPools})
	return builder.TimelineAccumulator.GetPath(agentPoolsPath, khifilev6.PathSegment{Name: agentPoolName, Type: TimelineTypeAKSAgentPool})
}

// MustAzureOperationTimeline returns the timeline path for an Azure operation under its target resource timeline.
func MustAzureOperationTimeline(ctx context.Context, parentPath *khifilev6.TimelinePath, operation string, correlationID string) *khifilev6.TimelinePath {
	if parentPath == nil {
		panic("parent timeline path must not be nil")
	}
	if operation == "" {
		operation = "unknown"
	}
	if correlationID == "" {
		correlationID = "unknown"
	}
	builder := khictx.MustGetValue(ctx, inspectioncore.Builder)
	return builder.TimelineAccumulator.GetPath(parentPath, khifilev6.PathSegment{Name: operation + "-" + correlationID, Type: TimelineTypeAzureOperation})
}

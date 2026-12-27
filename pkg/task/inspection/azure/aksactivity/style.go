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
	pb "github.com/GoogleCloudPlatform/khi/pkg/generated/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/model/khifile/v6/style"
)

// The following block defines the registered timeline styles for Azure activity logs.
// These are registered as package-level variables so they are initialized immediately
// when this package is imported.
var (
	// LogTypeAzureActivity is the log type for Azure activity logs.
	LogTypeAzureActivity = style.MustRegisterLogType("azure activity log", "Azure Activity Logs", style.MustForceConvertSRGBHex("#0078D4"), style.ColorWhite)

	// TimelineTypeAzureResourceGroup is the timeline style for an Azure resource group root timeline.
	TimelineTypeAzureResourceGroup = style.MustRegisterTimelineType(
		"resourcegroup",
		"Timeline representing an Azure resource group",
		"cloud",
		0.6,
		style.MustForceConvertSRGBHex("#0078D4"),
		style.ColorWhite,
		style.MustForceConvertSRGBHex("#0078D4"),
		style.ColorWhite,
		true,
		31,
		style.AlphabeticalSortPolicy(),
	)
	// TimelineTypeAKS is the timeline style for an AKS cluster under a resource group.
	TimelineTypeAKS = style.MustRegisterTimelineType(
		"aks",
		"Management operations and lifecycle of the AKS cluster",
		"cloud",
		1.0,
		style.Color{R: 0.800, G: 0.906, B: 0.976, A: 1.0},
		style.ColorBlack,
		style.Color{R: 0.800, G: 0.906, B: 0.976, A: 1.0},
		style.ColorBlack,
		true,
		41,
		style.AlphabeticalSortPolicy(),
	)
	// TimelineTypeAKSAgentPools is the timeline style for the agent pools folder of an AKS cluster.
	TimelineTypeAKSAgentPools = style.MustRegisterTimelineType(
		"agentpools",
		"Agent Pools",
		"dns",
		0.6,
		style.MustForceConvertSRGBHex("#2B88D8"),
		style.ColorWhite,
		style.MustForceConvertSRGBHex("#2B88D8"),
		style.ColorWhite,
		false,
		3001,
		style.AlphabeticalSortPolicy(),
	)
	// TimelineTypeAKSAgentPool is the timeline style for an AKS agent pool (node pool).
	TimelineTypeAKSAgentPool = style.MustRegisterTimelineType(
		"agentpool",
		"Management operations and lifecycle of the AKS agent pool",
		"dns",
		0.8,
		style.Color{R: 0.941, G: 0.969, B: 0.992, A: 1.0},
		style.ColorBlack,
		style.Color{R: 0.941, G: 0.969, B: 0.992, A: 1.0},
		style.ColorBlack,
		true,
		46,
		style.AlphabeticalSortPolicy(),
	)
	// TimelineTypeAzureOperation is the timeline style for an Azure Resource Manager operation on a resource.
	TimelineTypeAzureOperation = style.MustRegisterTimelineType(
		"azure_operation",
		"Azure Resource Manager operations associated with the resource, identified by the correlation ID",
		"engineering",
		0.6,
		style.ColorWhite,
		style.ColorBlack,
		style.ColorBlack,
		style.ColorWhite,
		true,
		3000,
		style.ChronologicalSortPolicy(0),
	)

	// RevisionStateAzureOperationStarted represents an Azure Resource Manager operation in progress.
	RevisionStateAzureOperationStarted = style.MustRegisterRevisionState(
		"Processing Azure operation",
		"change_circle",
		"The Azure Resource Manager operation is in progress.",
		style.Color{R: 0.012, G: 0.671, B: 0.012, A: 1.0},
		pb.RevisionStateStyle_REVISION_STATE_STYLE_NORMAL,
	)
	// RevisionStateAzureOperationSucceeded represents an Azure Resource Manager operation that completed successfully.
	RevisionStateAzureOperationSucceeded = style.MustRegisterRevisionState(
		"Azure operation succeeded",
		"check_circle",
		"The Azure Resource Manager operation has completed successfully.",
		style.Color{R: 0.812, G: 0.812, B: 0.812, A: 1.0},
		pb.RevisionStateStyle_REVISION_STATE_STYLE_DELETED,
	)
	// RevisionStateAzureOperationFailed represents an Azure Resource Manager operation that failed.
	RevisionStateAzureOperationFailed = style.MustRegisterRevisionState(
		"Azure operation failed",
		"error",
		"The Azure Resource Manager operation has failed.",
		style.Color{R: 1.000, G: 0.000, B: 0.000, A: 1.0},
		pb.RevisionStateStyle_REVISION_STATE_STYLE_DELETED,
	)
	// RevisionStateAzureOperationStartedLogNotFound represents an Azure operation whose start log was not in the query range.
	RevisionStateAzureOperationStartedLogNotFound = style.MustRegisterRevisionState(
		"Azure operation started, but starting log not found",
		"unknown_document",
		"The Azure operation was started, but the starting log was not found in the selected time range. Try adjusting the time range.",
		style.Color{R: 0.012, G: 0.671, B: 0.012, A: 1.0},
		pb.RevisionStateStyle_REVISION_STATE_STYLE_PARTIAL_INFO,
	)

	// VerbAzureOperationStart is the verb of the log starting an Azure operation.
	VerbAzureOperationStart = style.MustRegisterVerb("Azure operation start", style.MustForceConvertSRGBHex("#22CC22"), style.ColorWhite, true)
	// VerbAzureOperationFinish is the verb of the log finishing an Azure operation.
	VerbAzureOperationFinish = style.MustRegisterVerb("Azure operation finish", style.MustForceConvertSRGBHex("#9999CC"), style.ColorWhite, true)
)

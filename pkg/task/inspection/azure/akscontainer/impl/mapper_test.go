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

package akscontainer_impl

import (
	"testing"
	"time"

	"github.com/GoogleCloudPlatform/khi/pkg/common/khictx"
	pb "github.com/GoogleCloudPlatform/khi/pkg/generated/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/model/id"
	khifilev6 "github.com/GoogleCloudPlatform/khi/pkg/model/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/akscontainer"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/common/k8saudit"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/googlecloud/k8scontainer"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
	"github.com/GoogleCloudPlatform/khi/pkg/testutil/testchangeset"
	"github.com/GoogleCloudPlatform/khi/pkg/testutil/testlog"
)

func TestProcessContainerLog(t *testing.T) {
	timestamp := time.Date(2026, 1, 10, 3, 20, 0, 0, time.UTC)
	parse := func(fields akscontainer.ContainerLogFieldSet) akscontainer.ContainerLogFieldSet {
		fields.ParsedMessage = k8scontainer.DefaultContainerLogParser.TryParse(k8scontainer.ContainerLogContext{}, fields.Message)
		return fields
	}
	testCases := []struct {
		desc         string
		input        akscontainer.ContainerLogFieldSet
		wantSeverity *pb.Severity
		wantSummary  string
	}{
		{
			desc:         "LogLevel column is used for plain text",
			input:        parse(akscontainer.ContainerLogFieldSet{Message: "Listening on :8080", Severity: inspectioncore.SeverityWarning}),
			wantSeverity: inspectioncore.SeverityWarning,
			wantSummary:  "Listening on :8080",
		},
		{
			desc:         "parsed JSON message takes precedence",
			input:        parse(akscontainer.ContainerLogFieldSet{Message: `{"level":"error","msg":"failed"}`, Severity: inspectioncore.SeverityInfo}),
			wantSeverity: inspectioncore.SeverityError,
			wantSummary:  "failed",
		},
		{
			desc:         "unknown severity",
			input:        parse(akscontainer.ContainerLogFieldSet{Message: "hello"}),
			wantSeverity: inspectioncore.SeverityUnknown,
			wantSummary:  "hello",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			cs, err := processContainerLog(testlog.NewMockLog(timestamp, tc.input))
			if err != nil {
				t.Fatalf("processContainerLog() returned an unexpected error: %v", err)
			}
			testchangeset.AssertLog(t, cs).
				HasTimestamp(timestamp).
				HasLogType(k8scontainer.LogTypeContainer).
				HasSeverity(tc.wantSeverity).
				HasSummary(tc.wantSummary)
		})
	}
}

func TestMapContainerLog(t *testing.T) {
	builder := khifilev6.NewTestBuilder(id.NewGenerator())
	ctx := khictx.WithValue(t.Context(), inspectioncore.Builder, builder)
	cs, err := mapContainerLog(ctx, testlog.NewMockLog(akscontainer.ContainerLogFieldSet{
		Namespace: "default", PodName: "web-7d9f8b6c5d-abcde", ContainerName: "web",
	}), "my-aks")
	if err != nil {
		t.Fatalf("mapContainerLog() returned an unexpected error: %v", err)
	}
	podPath := k8saudit.MustResourceTimeline(ctx, "my-aks", &k8saudit.ResourceIdentity{APIVersion: "core/v1", Kind: "pod", Namespace: "default", Name: "web-7d9f8b6c5d-abcde"})
	testchangeset.AssertTimeline(t, cs).
		HasEvent(k8saudit.MustK8sContainerTimeline(ctx, podPath, "web")).
		HasEventCount(1)
}

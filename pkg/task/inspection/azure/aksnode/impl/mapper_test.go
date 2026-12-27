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

package aksnode_impl

import (
	"testing"
	"time"

	"github.com/GoogleCloudPlatform/khi/pkg/common/khictx"
	"github.com/GoogleCloudPlatform/khi/pkg/model/id"
	khifilev6 "github.com/GoogleCloudPlatform/khi/pkg/model/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/aksnode"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/common/k8saudit"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/googlecloud/k8snode"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
	"github.com/GoogleCloudPlatform/khi/pkg/testutil/testchangeset"
	"github.com/GoogleCloudPlatform/khi/pkg/testutil/testlog"
)

func TestProcessSyslog(t *testing.T) {
	timestamp := time.Date(2026, 1, 10, 3, 20, 0, 0, time.UTC)
	cs, err := processSyslog(testlog.NewMockLog(timestamp, aksnode.SyslogFieldSet{
		NodeName: "node-1", ProcessName: "systemd", Message: "Started Session 1.", Severity: inspectioncore.SeverityWarning,
	}))
	if err != nil {
		t.Fatalf("processSyslog() returned an unexpected error: %v", err)
	}
	testchangeset.AssertLog(t, cs).
		HasTimestamp(timestamp).
		HasLogType(k8snode.LogTypeNode).
		HasSeverity(inspectioncore.SeverityWarning).
		HasSummary("Started Session 1.")
}

func TestMapSyslog(t *testing.T) {
	builder := khifilev6.NewTestBuilder(id.NewGenerator())
	ctx := khictx.WithValue(t.Context(), inspectioncore.Builder, builder)
	nodePath := k8saudit.MustResourceTimeline(ctx, "my-aks", &k8saudit.ResourceIdentity{APIVersion: "core/v1", Kind: "node", Name: "node-1"})
	testCases := []struct {
		desc  string
		input aksnode.SyslogFieldSet
		want  *khifilev6.TimelinePath
	}{
		{desc: "process timeline", input: aksnode.SyslogFieldSet{NodeName: "node-1", ProcessName: "kubelet"}, want: k8snode.MustNodeComponentTimeline(ctx, nodePath, "kubelet")},
		{desc: "node timeline without process name", input: aksnode.SyslogFieldSet{NodeName: "node-1"}, want: nodePath},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			cs, err := mapSyslog(ctx, testlog.NewMockLog(tc.input), "my-aks")
			if err != nil {
				t.Fatalf("mapSyslog() returned an unexpected error: %v", err)
			}
			testchangeset.AssertTimeline(t, cs).HasEvent(tc.want).HasEventCount(1)
		})
	}
}

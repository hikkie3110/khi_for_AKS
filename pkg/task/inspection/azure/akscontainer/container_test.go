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

package akscontainer

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
	"github.com/GoogleCloudPlatform/khi/pkg/common/structured"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

func TestBuildQuery(t *testing.T) {
	cluster := aks.ClusterIdentity{Name: "my-aks"}
	testCases := []struct {
		desc       string
		cluster    aks.ClusterIdentity
		namespaces []string
		want       string
		wantErr    bool
	}{
		{
			desc:    "all namespaces",
			cluster: cluster,
			want: `ContainerLogV2
| where _ResourceId endswith "/providers/microsoft.containerservice/managedclusters/my-aks"`,
		},
		{
			desc:       "namespace filter",
			cluster:    cluster,
			namespaces: []string{"default", "kube-system"},
			want: `ContainerLogV2
| where _ResourceId endswith "/providers/microsoft.containerservice/managedclusters/my-aks"
| where PodNamespace in ("default", "kube-system")`,
		},
		{desc: "empty cluster", wantErr: true},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			got, err := BuildQuery(tc.cluster, tc.namespaces)
			if (err != nil) != tc.wantErr {
				t.Fatalf("BuildQuery() error = %v, wantErr %v", err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("BuildQuery() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseNamespaces(t *testing.T) {
	testCases := []struct {
		desc    string
		value   string
		want    []string
		wantErr bool
	}{
		{desc: "empty", value: "", want: []string{}},
		{desc: "comma and space separated with duplicates", value: "default, kube-system  default", want: []string{"default", "kube-system"}},
		{desc: "invalid name", value: "Default", wantErr: true},
		{desc: "KQL injection", value: `default")|take 1//`, wantErr: true},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			got, err := ParseNamespaces(tc.value)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ParseNamespaces() error = %v, wantErr %v", err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("ParseNamespaces() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNormalizeRowAndExtractContainerLog(t *testing.T) {
	data, err := os.ReadFile("testdata/containerlogv2_rows.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []loganalytics.Row
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	testCases := []struct {
		desc          string
		row           loganalytics.Row
		wantTimestamp time.Time
		want          ContainerLogFieldSet
		wantMain      string
	}{
		{
			desc:          "JSON message string",
			row:           rows[0],
			wantTimestamp: time.Date(2026, 1, 10, 3, 20, 1, 250000000, time.UTC),
			want: ContainerLogFieldSet{
				Namespace: "default", PodName: "web-7d9f8b6c5d-abcde", ContainerName: "web", NodeName: "aks-nodepool1-12345678-vmss000000",
				Message:  `{"level":"error","msg":"failed to connect to database","retry":3}`,
				Severity: inspectioncore.SeverityError, Stream: "stderr",
			},
			wantMain: "failed to connect to database",
		},
		{
			desc:          "plain text message",
			row:           rows[1],
			wantTimestamp: time.Date(2026, 1, 10, 3, 20, 0, 0, time.UTC),
			want: ContainerLogFieldSet{
				Namespace: "default", PodName: "web-7d9f8b6c5d-abcde", ContainerName: "web", NodeName: "aks-nodepool1-12345678-vmss000000",
				Message: "Listening on :8080", Severity: inspectioncore.SeverityInfo, Stream: "stdout",
			},
			wantMain: "Listening on :8080",
		},
		{
			desc:          "dynamic object message without LogLevel",
			row:           rows[2],
			wantTimestamp: time.Date(2026, 1, 10, 3, 19, 0, 0, time.UTC),
			want: ContainerLogFieldSet{
				Namespace: "kube-system", PodName: "coredns-5d78c9869d-xyz12", ContainerName: "coredns", NodeName: "aks-nodepool1-12345678-vmss000001",
				Message: `{"level":"info","msg":"plugin/reload: Running configuration SHA512"}`, Stream: "stdout",
			},
			wantMain: "plugin/reload: Running configuration SHA512",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			data, timestamp, ok, err := NormalizeRow(tc.row)
			if err != nil || !ok {
				t.Fatalf("NormalizeRow() = ok %v, err %v", ok, err)
			}
			if !timestamp.Equal(tc.wantTimestamp) {
				t.Errorf("timestamp = %v, want %v", timestamp, tc.wantTimestamp)
			}
			node := structured.NewLazyJSONNodeFromBytes(structured.NewDefaultLazyJSONBlockStore(), data)
			got, err := ExtractContainerLog(structured.NewNodeReader(node))
			if err != nil {
				t.Fatal(err)
			}
			if got.ParsedMessage == nil {
				t.Fatal("ParsedMessage is nil")
			}
			gotMain, err := got.ParsedMessage.MainMessage()
			if err != nil {
				t.Fatal(err)
			}
			if gotMain != tc.wantMain {
				t.Errorf("MainMessage() = %q, want %q", gotMain, tc.wantMain)
			}
			if got.Severity != tc.want.Severity {
				t.Errorf("Severity = %v, want %v", got.Severity, tc.want.Severity)
			}
			got.ParsedMessage = nil
			got.Severity = nil
			tc.want.Severity = nil
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("ExtractContainerLog() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNormalizeRowWithoutTimestamp(t *testing.T) {
	if _, _, _, err := NormalizeRow(loganalytics.Row{"LogMessage": "a"}); err == nil {
		t.Error("NormalizeRow() returned no error")
	}
}

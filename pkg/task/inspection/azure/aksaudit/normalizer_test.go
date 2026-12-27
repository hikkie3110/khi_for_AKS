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

package aksaudit

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
	"github.com/GoogleCloudPlatform/khi/pkg/common/structured"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/common/k8saudit"
	ossk8s "github.com/GoogleCloudPlatform/khi/pkg/task/inspection/oss/k8s"
)

func loadRows(t *testing.T, path string) []loganalytics.Row {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read %s: %v", path, err)
	}
	var rows []loganalytics.Row
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatalf("failed to parse %s: %v", path, err)
	}
	return rows
}

type normalizedRow struct {
	ok        bool
	hasErr    bool
	timestamp time.Time
	fieldSet  *k8saudit.K8sAuditLogFieldSet
}

func normalizeAndExtract(t *testing.T, rows []loganalytics.Row) []normalizedRow {
	t.Helper()
	builder := structured.NewDefaultLazyJSONBlockStore().NewBuilder(100, 256*1024)
	extractor := ossk8s.NewK8sAuditLogExtractor("my-aks")
	var result []normalizedRow
	for _, row := range rows {
		data, timestamp, ok, err := NormalizeRow(row)
		got := normalizedRow{ok: ok, hasErr: err != nil, timestamp: timestamp}
		if ok && err == nil {
			fieldSet, err := extractor(structured.NewNodeReader(builder.Add(data)))
			if err != nil {
				t.Fatalf("extractor returned an unexpected error: %v", err)
			}
			got.fieldSet = fieldSet
		}
		result = append(result, got)
	}
	builder.Flush()
	return result
}

var fieldSetCmpOpts = []cmp.Option{
	cmp.AllowUnexported(normalizedRow{}),
	cmpopts.IgnoreFields(k8saudit.K8sAuditLogFieldSet{}, "Request", "Response"),
	protocmp.Transform(),
}

func TestNormalizeRowResourceSpecificTable(t *testing.T) {
	got := normalizeAndExtract(t, loadRows(t, "testdata/aksaudit_rows.json"))
	want := []normalizedRow{
		{
			ok:        true,
			timestamp: time.Date(2026, 1, 10, 3, 0, 1, 200000000, time.UTC),
			fieldSet: &k8saudit.K8sAuditLogFieldSet{
				OperationID:  "6a0f6d5e-1b2c-4d3e-8f90-0a1b2c3d4e5f",
				IsFirst:      true,
				IsLast:       true,
				Principal:    "aksService",
				StatusCode:   201,
				RequestURI:   "/api/v1/namespaces/default/pods",
				APIVersion:   "core/v1",
				PluralKind:   "pods",
				Namespace:    "default",
				ResourceName: "nginx",
				ClusterName:  "my-aks",
				Verb:         k8saudit.VerbCreate,
			},
		},
		{
			ok:        true,
			timestamp: time.Date(2026, 1, 10, 3, 0, 0, 850000000, time.UTC),
			fieldSet: &k8saudit.K8sAuditLogFieldSet{
				OperationID:   "1f2e3d4c-5b6a-4978-8695-a4b3c2d1e0f9",
				IsFirst:       true,
				IsLast:        true,
				Principal:     "masterclient",
				StatusCode:    404,
				StatusMessage: `pods "missing" not found`,
				IsError:       true,
				RequestURI:    "/api/v1/namespaces/default/pods/missing",
				APIVersion:    "core/v1",
				PluralKind:    "pods",
				Namespace:     "default",
				ResourceName:  "missing",
				ClusterName:   "my-aks",
				Verb:          k8saudit.VerbDelete,
			},
		},
		{ok: false},
	}
	if diff := cmp.Diff(want, got, fieldSetCmpOpts...); diff != "" {
		t.Errorf("NormalizeRow() mismatch (-want +got):\n%s", diff)
	}
}

func TestNormalizeRowResourceSpecificTableKeepsObjects(t *testing.T) {
	rows := loadRows(t, "testdata/aksaudit_rows.json")
	data, _, ok, err := NormalizeRow(rows[0])
	if err != nil || !ok {
		t.Fatalf("NormalizeRow() = ok %v, err %v", ok, err)
	}
	reader := structured.NewNodeReader(structured.NewDefaultLazyJSONBlockStore().NewBuilder(1, 1024*1024).Add(data))
	checks := map[string]string{
		"responseObject.metadata.uid": "0d5b6a8e-3f2e-4d1c-9b8a-7f6e5d4c3b2a",
		"responseObject.status.phase": "Pending",
		"requestObject.metadata.name": "nginx",
		"userAgent":                   "kubectl/v1.30.0 (linux/amd64) kubernetes/7c48c2b",
		"kind":                        "Event",
		"apiVersion":                  "audit.k8s.io/v1",
		"stageTimestamp":              "2026-01-10T03:00:01.2000000Z",
		"annotations.authorization\\.k8s\\.io/decision": "allow",
	}
	for path, want := range checks {
		if got := reader.ReadStringOrDefault(structured.CompileFieldPath(path), ""); got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
	if reader.Has(structured.CompileFieldPath("impersonatedUser")) {
		t.Errorf("empty dynamic column impersonatedUser must be omitted")
	}
}

func TestNormalizeRowAzureDiagnosticsTable(t *testing.T) {
	got := normalizeAndExtract(t, loadRows(t, "testdata/azurediagnostics_rows.json"))
	want := []normalizedRow{
		{
			ok:        true,
			timestamp: time.Date(2026, 1, 10, 3, 0, 4, 950000000, time.UTC),
			fieldSet: &k8saudit.K8sAuditLogFieldSet{
				OperationID:  "0c1d2e3f-4a5b-4c6d-8e7f-8a9b0c1d2e3f",
				IsFirst:      true,
				IsLast:       true,
				Principal:    "system:serviceaccount:kube-system:deployment-controller",
				StatusCode:   200,
				RequestURI:   "/apis/apps/v1/namespaces/default/deployments/web",
				APIVersion:   "apps/v1",
				PluralKind:   "deployments",
				Namespace:    "default",
				ResourceName: "web",
				ClusterName:  "my-aks",
				Verb:         k8saudit.VerbPatch,
			},
		},
		{ok: false},
		{ok: false, hasErr: true},
	}
	if diff := cmp.Diff(want, got, fieldSetCmpOpts...); diff != "" {
		t.Errorf("NormalizeRow() mismatch (-want +got):\n%s", diff)
	}
}

func TestNormalizeRowErrors(t *testing.T) {
	testCases := []struct {
		name string
		row  loganalytics.Row
	}{
		{name: "log_s is not a string", row: loganalytics.Row{"log_s": 1}},
		{name: "invalid dynamic column", row: loganalytics.Row{"Stage": "ResponseComplete", "ObjectRef": "{invalid"}},
		{name: "invalid timestamp", row: loganalytics.Row{"Stage": "ResponseComplete", "StageReceivedTime": "yesterday"}},
		{name: "no timestamp", row: loganalytics.Row{"Stage": "ResponseComplete"}},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, _, err := NormalizeRow(tc.row); err == nil {
				t.Errorf("NormalizeRow() returned no error")
			}
		})
	}
}

func TestNormalizeRowFallsBackToTimeGenerated(t *testing.T) {
	_, timestamp, ok, err := NormalizeRow(loganalytics.Row{"Stage": "ResponseComplete", "TimeGenerated": "2026-01-10T03:00:00Z"})
	if err != nil || !ok {
		t.Fatalf("NormalizeRow() = ok %v, err %v", ok, err)
	}
	if want := time.Date(2026, 1, 10, 3, 0, 0, 0, time.UTC); !timestamp.Equal(want) {
		t.Errorf("timestamp = %v, want %v", timestamp, want)
	}
}

func TestNormalizeRowDropsNonObjectManifests(t *testing.T) {
	data, _, ok, err := NormalizeRow(loganalytics.Row{
		"Stage":             "ResponseComplete",
		"StageReceivedTime": "2026-01-10T03:00:00Z",
		"RequestObject":     "Request body is too large and omitted",
		"ResponseObject":    `{"kind":"Pod","metadata":{"name":"nginx"}}`,
	})
	if err != nil || !ok {
		t.Fatalf("NormalizeRow() = ok %v, err %v", ok, err)
	}
	reader := structured.NewNodeReader(structured.NewDefaultLazyJSONBlockStore().NewBuilder(1, 1024).Add(data))
	if reader.Has(structured.CompileFieldPath("requestObject")) {
		t.Errorf("requestObject must be omitted when it is not a JSON object: %s", data)
	}
	if got := reader.ReadStringOrDefault(structured.CompileFieldPath("responseObject.metadata.name"), ""); got != "nginx" {
		t.Errorf("responseObject.metadata.name = %q, want nginx", got)
	}
}

func TestNormalizeRowKeepsJSONPatchRequest(t *testing.T) {
	data, _, ok, err := NormalizeRow(loganalytics.Row{
		"Stage":             "ResponseComplete",
		"StageReceivedTime": "2026-01-10T03:00:00Z",
		"RequestObject":     `[{"op":"replace","path":"/spec/replicas","value":3}]`,
	})
	if err != nil || !ok {
		t.Fatalf("NormalizeRow() = ok %v, err %v", ok, err)
	}
	var decoded struct {
		RequestObject []map[string]any `json:"requestObject"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.RequestObject) != 1 || decoded.RequestObject[0]["path"] != "/spec/replicas" {
		t.Errorf("requestObject = %v, want the JSON Patch", decoded.RequestObject)
	}
}

func TestNormalizeRowKeepsLargeIntegers(t *testing.T) {
	data, _, ok, err := NormalizeRow(loganalytics.Row{
		"Stage":             "ResponseComplete",
		"StageReceivedTime": "2026-01-10T03:00:00Z",
		"ResponseObject":    `{"kind":"ConfigMap","metadata":{"generation":9007199254740993}}`,
	})
	if err != nil || !ok {
		t.Fatalf("NormalizeRow() = ok %v, err %v", ok, err)
	}
	var decoded struct {
		ResponseObject struct {
			Metadata struct {
				Generation json.Number `json:"generation"`
			} `json:"metadata"`
		} `json:"responseObject"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if got := decoded.ResponseObject.Metadata.Generation.String(); got != "9007199254740993" {
		t.Errorf("generation = %s, want 9007199254740993", got)
	}
}

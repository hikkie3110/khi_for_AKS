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

package aksevent

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
	"github.com/GoogleCloudPlatform/khi/pkg/common/structured"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/common/k8saudit"
)

var (
	pathObjectKind    = structured.CompileFieldPath("ObjectKind")
	pathNamespace     = structured.CompileFieldPath("Namespace")
	pathName          = structured.CompileFieldPath("Name")
	pathReason        = structured.CompileFieldPath("Reason")
	pathMessage       = structured.CompileFieldPath("Message")
	pathKubeEventType = structured.CompileFieldPath("KubeEventType")
)

// kindAPIVersions maps the kinds of built-in Kubernetes resources to their API versions because KubeEvents has no apiVersion column.
var kindAPIVersions = map[string]string{
	"pod":                     "core/v1",
	"node":                    "core/v1",
	"service":                 "core/v1",
	"endpoints":               "core/v1",
	"namespace":               "core/v1",
	"persistentvolume":        "core/v1",
	"persistentvolumeclaim":   "core/v1",
	"configmap":               "core/v1",
	"secret":                  "core/v1",
	"serviceaccount":          "core/v1",
	"replicationcontroller":   "core/v1",
	"deployment":              "apps/v1",
	"replicaset":              "apps/v1",
	"statefulset":             "apps/v1",
	"daemonset":               "apps/v1",
	"job":                     "batch/v1",
	"cronjob":                 "batch/v1",
	"horizontalpodautoscaler": "autoscaling/v2",
	"ingress":                 "networking.k8s.io/v1",
	"poddisruptionbudget":     "policy/v1",
	"lease":                   "coordination.k8s.io/v1",
	"endpointslice":           "discovery.k8s.io/v1",
	"storageclass":            "storage.k8s.io/v1",
	"volumeattachment":        "storage.k8s.io/v1",
}

// clusterScopedKinds lists the kinds of built-in cluster-scoped resources whose events must not be placed under a namespace.
var clusterScopedKinds = map[string]struct{}{
	"node":             {},
	"namespace":        {},
	"persistentvolume": {},
	"storageclass":     {},
	"volumeattachment": {},
}

// KubeEventFieldSet holds the fields of a KubeEvents row used to build timelines.
type KubeEventFieldSet struct {
	// Kind is the kind of the involved object as written in KubeEvents (e.g. "Pod").
	Kind string
	// Namespace is the namespace of the involved object.
	Namespace string
	// Name is the name of the involved object.
	Name string
	// Reason is the short machine-understandable reason of the event.
	Reason string
	// Message is the human-readable description of the event.
	Message string
	// Type is the event type, "Normal" or "Warning".
	Type string
}

// ResourceIdentity returns the identity of the involved object.
// Kinds unknown to KHI are placed under the "unknown" API version because KubeEvents has no apiVersion column.
func (f KubeEventFieldSet) ResourceIdentity() *k8saudit.ResourceIdentity {
	kind := strings.ToLower(f.Kind)
	if kind == "" {
		kind = "unknown"
	}
	apiVersion, found := kindAPIVersions[kind]
	if !found {
		apiVersion = "unknown"
	}
	namespace := f.Namespace
	if _, clusterScoped := clusterScopedKinds[kind]; clusterScoped {
		namespace = ""
	}
	name := f.Name
	if name == "" {
		name = "unknown"
	}
	return &k8saudit.ResourceIdentity{
		APIVersion: apiVersion,
		Kind:       kind,
		Namespace:  namespace,
		Name:       name,
	}
}

// ExtractKubeEvent extracts KubeEventFieldSet from a normalized KubeEvents row.
func ExtractKubeEvent(reader *structured.NodeReader) (KubeEventFieldSet, error) {
	if mock, ok := structured.GetMock[KubeEventFieldSet](reader); ok {
		return mock, nil
	}
	return KubeEventFieldSet{
		Kind:      reader.ReadStringOrDefault(pathObjectKind, ""),
		Namespace: reader.ReadStringOrDefault(pathNamespace, ""),
		Name:      reader.ReadStringOrDefault(pathName, ""),
		Reason:    reader.ReadStringOrDefault(pathReason, ""),
		Message:   reader.ReadStringOrDefault(pathMessage, ""),
		Type:      reader.ReadStringOrDefault(pathKubeEventType, ""),
	}, nil
}

// BuildQuery returns the KQL query reading the KubeEvents rows of the cluster.
func BuildQuery(cluster aks.ClusterIdentity) (string, error) {
	if cluster.Name == "" {
		return "", fmt.Errorf("cluster name must not be empty")
	}
	return fmt.Sprintf("KubeEvents\n| where %s\n| where isnotempty(ObjectKind)", cluster.ResourceIDFilter()), nil
}

// NormalizeRow converts a KubeEvents row to JSON keeping the column names.
// The timestamp is LastSeen, the last time the event occurred, falling back to TimeGenerated.
func NormalizeRow(row loganalytics.Row) (data []byte, timestamp time.Time, ok bool, err error) {
	timestamp, err = readTimestamp(row, "LastSeen", "TimeGenerated")
	if err != nil {
		return nil, time.Time{}, false, err
	}
	data, err = json.Marshal(row)
	if err != nil {
		return nil, time.Time{}, false, fmt.Errorf("failed to encode the KubeEvents row: %w", err)
	}
	return data, timestamp, true, nil
}

// readTimestamp reads the first non-empty datetime column from the given columns.
func readTimestamp(row loganalytics.Row, columns ...string) (time.Time, error) {
	for _, column := range columns {
		value, found := row[column]
		if !found || value == nil {
			continue
		}
		switch v := value.(type) {
		case time.Time:
			if v.IsZero() {
				continue
			}
			return v, nil
		case string:
			if v == "" {
				continue
			}
			timestamp, err := time.Parse(time.RFC3339Nano, v)
			if err != nil {
				return time.Time{}, fmt.Errorf("failed to parse the column %s %q: %w", column, v, err)
			}
			return timestamp, nil
		default:
			return time.Time{}, fmt.Errorf("the column %s has an unsupported type %T", column, value)
		}
	}
	return time.Time{}, fmt.Errorf("none of the columns %v has a timestamp", columns)
}

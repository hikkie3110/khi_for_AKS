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

package aks

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
)

var (
	clusterNamePattern       = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,62}$`)
	clusterResourceIDPattern = regexp.MustCompile(`(?i)^/subscriptions/([0-9a-f-]{36})/resourceGroups/([-\p{L}\p{N}_.()]{1,90})/providers/Microsoft\.ContainerService/managedClusters/([a-zA-Z0-9_-]{1,63})$`)
)

// ClusterIdentity identifies the AKS cluster to inspect.
type ClusterIdentity struct {
	// Name is the AKS cluster name.
	Name string
	// ResourceID is the Azure resource ID of the cluster in lower case. It is empty when only the name was given.
	ResourceID string
}

// ParseClusterIdentity parses a cluster name or a cluster resource ID
// (/subscriptions/<id>/resourceGroups/<group>/providers/Microsoft.ContainerService/managedClusters/<name>).
func ParseClusterIdentity(value string) (ClusterIdentity, error) {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "/") {
		matches := clusterResourceIDPattern.FindStringSubmatch(value)
		if matches == nil || !azurecommon.IsGUID(matches[1]) {
			return ClusterIdentity{}, fmt.Errorf("%q is not an AKS cluster resource ID like /subscriptions/<subscription ID>/resourceGroups/<resource group>/providers/Microsoft.ContainerService/managedClusters/<cluster name>", value)
		}
		return ClusterIdentity{Name: matches[3], ResourceID: strings.ToLower(value)}, nil
	}
	if !clusterNamePattern.MatchString(value) {
		return ClusterIdentity{}, fmt.Errorf("%q is not a valid AKS cluster name. It must start with an alphanumeric character and contain only alphanumeric characters, underscores and hyphens (up to 63 characters)", value)
	}
	return ClusterIdentity{Name: value}, nil
}

// ResourceIDFilter returns the KQL predicate matching the _ResourceId column of logs emitted from the cluster.
func (c ClusterIdentity) ResourceIDFilter() string {
	if c.ResourceID != "" {
		return fmt.Sprintf("_ResourceId =~ %s", azurecommon.QuoteKQLString(c.ResourceID))
	}
	return fmt.Sprintf("_ResourceId endswith %s", azurecommon.QuoteKQLString("/providers/microsoft.containerservice/managedclusters/"+strings.ToLower(c.Name)))
}

// ResourceIDWithChildrenFilter returns the KQL predicate matching the _ResourceId column of the cluster and its child resources such as agent pools.
func (c ClusterIdentity) ResourceIDWithChildrenFilter() string {
	if c.ResourceID != "" {
		return fmt.Sprintf("(_ResourceId =~ %s or _ResourceId startswith %s)", azurecommon.QuoteKQLString(c.ResourceID), azurecommon.QuoteKQLString(c.ResourceID+"/"))
	}
	suffix := "/providers/microsoft.containerservice/managedclusters/" + strings.ToLower(c.Name)
	return fmt.Sprintf("(_ResourceId endswith %s or _ResourceId contains %s)", azurecommon.QuoteKQLString(suffix), azurecommon.QuoteKQLString(suffix+"/"))
}

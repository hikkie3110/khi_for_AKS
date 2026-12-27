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
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParseClusterIdentity(t *testing.T) {
	testCases := []struct {
		name    string
		value   string
		want    ClusterIdentity
		wantErr bool
	}{
		{
			name:  "cluster name",
			value: " my-cluster_1 ",
			want:  ClusterIdentity{Name: "my-cluster_1"},
		},
		{
			name:  "cluster resource ID",
			value: "/subscriptions/0B4F8FFA-1A2B-4C3D-9E8F-0123456789AB/resourceGroups/My-RG/providers/Microsoft.ContainerService/managedClusters/My-Cluster",
			want: ClusterIdentity{
				Name:       "My-Cluster",
				ResourceID: "/subscriptions/0b4f8ffa-1a2b-4c3d-9e8f-0123456789ab/resourcegroups/my-rg/providers/microsoft.containerservice/managedclusters/my-cluster",
			},
		},
		{
			name:  "cluster resource ID with a non-ASCII resource group name",
			value: "/subscriptions/0b4f8ffa-1a2b-4c3d-9e8f-0123456789ab/resourceGroups/本番-rg(東日本)/providers/Microsoft.ContainerService/managedClusters/my-cluster",
			want: ClusterIdentity{
				Name:       "my-cluster",
				ResourceID: "/subscriptions/0b4f8ffa-1a2b-4c3d-9e8f-0123456789ab/resourcegroups/本番-rg(東日本)/providers/microsoft.containerservice/managedclusters/my-cluster",
			},
		},
		{
			name:    "resource ID of another resource type",
			value:   "/subscriptions/0b4f8ffa-1a2b-4c3d-9e8f-0123456789ab/resourceGroups/rg/providers/Microsoft.Compute/virtualMachines/vm",
			wantErr: true,
		},
		{
			name:    "resource ID with an invalid subscription ID",
			value:   "/subscriptions/------------------------------------/resourceGroups/rg/providers/Microsoft.ContainerService/managedClusters/c",
			wantErr: true,
		},
		{
			name:    "name with a quote",
			value:   `my"cluster`,
			wantErr: true,
		},
		{
			name:    "empty",
			value:   "",
			wantErr: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseClusterIdentity(tc.value)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ParseClusterIdentity(%q) error = %v, wantErr %v", tc.value, err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("ParseClusterIdentity(%q) mismatch (-want +got):\n%s", tc.value, diff)
			}
		})
	}
}

func TestClusterIdentityResourceIDFilter(t *testing.T) {
	testCases := []struct {
		name    string
		cluster ClusterIdentity
		want    string
	}{
		{
			name:    "name only",
			cluster: ClusterIdentity{Name: "My-Cluster"},
			want:    `_ResourceId endswith "/providers/microsoft.containerservice/managedclusters/my-cluster"`,
		},
		{
			name:    "resource ID",
			cluster: ClusterIdentity{Name: "c", ResourceID: "/subscriptions/s/resourcegroups/rg/providers/microsoft.containerservice/managedclusters/c"},
			want:    `_ResourceId =~ "/subscriptions/s/resourcegroups/rg/providers/microsoft.containerservice/managedclusters/c"`,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.cluster.ResourceIDFilter(); got != tc.want {
				t.Errorf("ResourceIDFilter() = %s, want %s", got, tc.want)
			}
		})
	}
}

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

package azurecommon

import (
	"testing"
	"time"
)

func TestIsGUID(t *testing.T) {
	testCases := []struct {
		value string
		want  bool
	}{
		{value: "0b4f8ffa-1a2b-4c3d-9e8f-0123456789ab", want: true},
		{value: "0B4F8FFA-1A2B-4C3D-9E8F-0123456789AB", want: true},
		{value: " 0b4f8ffa-1a2b-4c3d-9e8f-0123456789ab", want: false},
		{value: "0b4f8ffa1a2b4c3d9e8f0123456789ab", want: false},
		{value: "my-workspace", want: false},
		{value: "", want: false},
	}
	for _, tc := range testCases {
		t.Run(tc.value, func(t *testing.T) {
			if got := IsGUID(tc.value); got != tc.want {
				t.Errorf("IsGUID(%q) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

func TestQuoteKQLString(t *testing.T) {
	testCases := []struct {
		name  string
		value string
		want  string
	}{
		{name: "plain", value: "my-cluster", want: `"my-cluster"`},
		{name: "double quote", value: `a"b`, want: `"a\"b"`},
		{name: "backslash", value: `a\b`, want: `"a\\b"`},
		{name: "newline", value: "a\nb", want: `"a\nb"`},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := QuoteKQLString(tc.value); got != tc.want {
				t.Errorf("QuoteKQLString(%q) = %s, want %s", tc.value, got, tc.want)
			}
		})
	}
}

func TestKQLDateTime(t *testing.T) {
	got := KQLDateTime(time.Date(2026, 1, 10, 12, 30, 0, 500000000, time.FixedZone("JST", 9*60*60)))
	if want := "datetime(2026-01-10T03:30:00.5Z)"; got != want {
		t.Errorf("KQLDateTime() = %q, want %q", got, want)
	}
}

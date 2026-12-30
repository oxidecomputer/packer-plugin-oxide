// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package image

import (
	"strings"
	"testing"
)

func TestDatasourceConfigure(t *testing.T) {
	tests := []struct {
		name        string
		input       map[string]any
		wantProject string
		wantError   string
	}{
		{
			name:        "project image",
			input:       map[string]any{"name": "alpine", "project": "builds"},
			wantProject: "builds",
		},
		{
			name:  "silo image",
			input: map[string]any{"name": "alpine"},
		},
		{
			name:      "missing name",
			input:     map[string]any{"project": "builds"},
			wantError: "name is required",
		},
		{
			name:      "empty name",
			input:     map[string]any{"name": ""},
			wantError: "name is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var datasource Datasource
			err := datasource.Configure(tt.input)
			if tt.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantError) {
					t.Fatalf("Configure() error = %v, want %q", err, tt.wantError)
				}
				return
			}

			if err != nil {
				t.Fatalf("Configure() error: %v", err)
			}
			if got := datasource.config.Name; got != "alpine" {
				t.Errorf("image name = %q, want alpine", got)
			}
			if got := datasource.config.Project; got != tt.wantProject {
				t.Errorf("project = %q, want %q", got, tt.wantProject)
			}
		})
	}
}

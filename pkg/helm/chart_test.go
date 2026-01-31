/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package helm

import (
	"embed"
	"testing"
)

//go:embed testdata
var testFS embed.FS

func TestChartMetadataValidate(t *testing.T) {
	tests := []struct {
		name      string
		metadata  ChartMetadata
		wantError bool
		errorMsg  string
	}{
		{
			name: "valid metadata",
			metadata: ChartMetadata{
				APIVersion: "v2",
				Name:       "test-chart",
				Version:    "1.0.0",
			},
			wantError: false,
		},
		{
			name: "missing name",
			metadata: ChartMetadata{
				APIVersion: "v2",
				Version:    "1.0.0",
			},
			wantError: true,
			errorMsg:  "chart name is required",
		},
		{
			name: "missing version",
			metadata: ChartMetadata{
				APIVersion: "v2",
				Name:       "test-chart",
			},
			wantError: true,
			errorMsg:  "chart version is required",
		},
		{
			name: "missing apiVersion",
			metadata: ChartMetadata{
				Name:    "test-chart",
				Version: "1.0.0",
			},
			wantError: true,
			errorMsg:  "chart apiVersion is required",
		},
		{
			name: "unsupported apiVersion",
			metadata: ChartMetadata{
				APIVersion: "v1",
				Name:       "test-chart",
				Version:    "1.0.0",
			},
			wantError: true,
			errorMsg:  "unsupported chart apiVersion",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.metadata.Validate()
			if tt.wantError {
				if err == nil {
					t.Errorf("expected error but got none")
					return
				}
				if tt.errorMsg != "" && err.Error() != tt.errorMsg {
					// Check if error message contains expected substring
					if len(tt.errorMsg) > 0 && len(err.Error()) > 0 {
						// Just check if the error message starts with expected message
						if err.Error()[:len(tt.errorMsg)] != tt.errorMsg {
							t.Errorf("expected error message to start with %q, got %q", tt.errorMsg, err.Error())
						}
					}
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestDiscoverCharts(t *testing.T) {
	tests := []struct {
		name       string
		rootDir    string
		wantCharts int
		wantError  bool
	}{
		{
			name:       "discover valid charts",
			rootDir:    "testdata/charts",
			wantCharts: 2,
			wantError:  false,
		},
		{
			name:       "no charts found",
			rootDir:    "testdata/empty",
			wantCharts: 0,
			wantError:  true,
		},
		{
			name:       "invalid chart",
			rootDir:    "testdata/invalid",
			wantCharts: 0,
			wantError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			charts, err := DiscoverCharts(testFS, tt.rootDir)
			if tt.wantError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(charts) != tt.wantCharts {
				t.Errorf("expected %d charts, got %d", tt.wantCharts, len(charts))
			}
		})
	}
}

func TestChartGetFile(t *testing.T) {
	charts, err := DiscoverCharts(testFS, "testdata/charts")
	if err != nil {
		t.Fatalf("failed to discover charts: %v", err)
	}

	chart, exists := charts["example-chart"]
	if !exists {
		t.Fatal("example-chart not found")
	}

	tests := []struct {
		name      string
		path      string
		wantError bool
	}{
		{
			name:      "get Chart.yaml",
			path:      "Chart.yaml",
			wantError: false,
		},
		{
			name:      "get values.yaml",
			path:      "values.yaml",
			wantError: false,
		},
		{
			name:      "get non-existent file",
			path:      "nonexistent.yaml",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content, err := chart.GetFile(tt.path)
			if tt.wantError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(content) == 0 {
				t.Errorf("expected non-empty content")
			}
		})
	}
}

func TestChartHasTemplates(t *testing.T) {
	charts, err := DiscoverCharts(testFS, "testdata/charts")
	if err != nil {
		t.Fatalf("failed to discover charts: %v", err)
	}

	chart, exists := charts["example-chart"]
	if !exists {
		t.Fatal("example-chart not found")
	}

	if !chart.HasTemplates() {
		t.Error("expected chart to have templates")
	}
}

func TestChartListFiles(t *testing.T) {
	charts, err := DiscoverCharts(testFS, "testdata/charts")
	if err != nil {
		t.Fatalf("failed to discover charts: %v", err)
	}

	chart, exists := charts["example-chart"]
	if !exists {
		t.Fatal("example-chart not found")
	}

	files := chart.ListFiles()
	if len(files) == 0 {
		t.Error("expected chart to have files")
	}

	// Check for required files
	requiredFiles := []string{"Chart.yaml", "values.yaml"}
	for _, required := range requiredFiles {
		found := false
		for _, file := range files {
			if file == required {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected file %s not found in chart", required)
		}
	}
}

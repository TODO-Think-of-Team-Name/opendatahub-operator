package helm

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiscoverCharts(t *testing.T) {
	tests := []struct {
		name          string
		files         map[string]string
		expectedCount int
		expectError   bool
		errorMsg      string
	}{
		{
			name: "single valid chart",
			files: map[string]string{
				"mychart/Chart.yaml": `apiVersion: v2
name: mychart
version: 1.0.0
`,
				"mychart/templates/deployment.yaml": `apiVersion: apps/v1
kind: Deployment
metadata:
  name: test
`,
			},
			expectedCount: 1,
			expectError:   false,
		},
		{
			name: "multiple valid charts",
			files: map[string]string{
				"chart1/Chart.yaml": `apiVersion: v2
name: chart1
version: 1.0.0
`,
				"chart1/templates/deployment.yaml": `apiVersion: apps/v1
kind: Deployment
`,
				"chart2/Chart.yaml": `apiVersion: v2
name: chart2
version: 2.0.0
`,
				"chart2/templates/service.yaml": `apiVersion: v1
kind: Service
`,
			},
			expectedCount: 2,
			expectError:   false,
		},
		{
			name: "nested chart structure",
			files: map[string]string{
				"charts/mychart/Chart.yaml": `apiVersion: v2
name: mychart
version: 1.0.0
`,
				"charts/mychart/templates/deployment.yaml": `apiVersion: apps/v1
kind: Deployment
`,
			},
			expectedCount: 1,
			expectError:   false,
		},
		{
			name: "invalid Chart.yaml",
			files: map[string]string{
				"badchart/Chart.yaml": `apiVersion: v2
name: badchart
`,
				"badchart/templates/deployment.yaml": `apiVersion: apps/v1
kind: Deployment
`,
			},
			expectError: true,
			errorMsg:    "missing required field: version",
		},
		{
			name: "chart without templates",
			files: map[string]string{
				"notemplates/Chart.yaml": `apiVersion: v2
name: notemplates
version: 1.0.0
`,
			},
			expectedCount: 1,
			expectError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := fstest.MapFS{}
			for path, content := range tt.files {
				fsys[path] = &fstest.MapFile{
					Data: []byte(content),
				}
			}

			charts, err := DiscoverCharts(fsys)

			if tt.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				require.NoError(t, err)
				assert.Len(t, charts, tt.expectedCount)

				for _, chart := range charts {
					assert.NotEmpty(t, chart.Metadata.Name)
					assert.NotEmpty(t, chart.Metadata.Version)
					assert.NotEmpty(t, chart.Files)
				}
			}
		})
	}
}

func TestLoadChart(t *testing.T) {
	fsys := fstest.MapFS{
		"mychart/Chart.yaml": &fstest.MapFile{
			Data: []byte(`apiVersion: v2
name: mychart
version: 1.0.0
description: Test chart
`),
		},
		"mychart/values.yaml": &fstest.MapFile{
			Data: []byte(`replicaCount: 1
`),
		},
		"mychart/templates/deployment.yaml": &fstest.MapFile{
			Data: []byte(`apiVersion: apps/v1
kind: Deployment
`),
		},
		"mychart/templates/service.yaml": &fstest.MapFile{
			Data: []byte(`apiVersion: v1
kind: Service
`),
		},
	}

	chart, err := loadChart(fsys, "mychart")
	require.NoError(t, err)
	require.NotNil(t, chart)

	assert.Equal(t, "mychart", chart.Metadata.Name)
	assert.Equal(t, "1.0.0", chart.Metadata.Version)
	assert.Equal(t, "v2", chart.Metadata.APIVersion)
	assert.Equal(t, "Test chart", chart.Metadata.Description)

	assert.Len(t, chart.Files, 4)
	assert.Contains(t, chart.Files, "Chart.yaml")
	assert.Contains(t, chart.Files, "values.yaml")
	assert.Contains(t, chart.Files, "templates/deployment.yaml")
	assert.Contains(t, chart.Files, "templates/service.yaml")
}

func TestLoadChartMissingChartYaml(t *testing.T) {
	fsys := fstest.MapFS{
		"mychart/templates/deployment.yaml": &fstest.MapFile{
			Data: []byte(`apiVersion: apps/v1
kind: Deployment
`),
		},
	}

	chart, err := loadChart(fsys, "mychart")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no valid Chart.yaml found")
	assert.Nil(t, chart)
}

func TestValidateChartStructure(t *testing.T) {
	tests := []struct {
		name        string
		chart       *Chart
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid chart with templates",
			chart: &Chart{
				Metadata: ChartMetadata{
					Name:    "test",
					Version: "1.0.0",
				},
				Files: map[string][]byte{
					"Chart.yaml":               []byte("content"),
					"templates/deployment.yaml": []byte("content"),
				},
			},
			expectError: false,
		},
		{
			name: "chart missing Chart.yaml",
			chart: &Chart{
				Metadata: ChartMetadata{
					Name:    "test",
					Version: "1.0.0",
				},
				Files: map[string][]byte{
					"templates/deployment.yaml": []byte("content"),
				},
			},
			expectError: true,
			errorMsg:    "missing Chart.yaml",
		},
		{
			name: "chart without templates",
			chart: &Chart{
				Metadata: ChartMetadata{
					Name:    "test",
					Version: "1.0.0",
				},
				Files: map[string][]byte{
					"Chart.yaml":  []byte("content"),
					"values.yaml": []byte("content"),
				},
			},
			expectError: true,
			errorMsg:    "has no templates",
		},
		{
			name: "chart with multiple templates",
			chart: &Chart{
				Metadata: ChartMetadata{
					Name:    "test",
					Version: "1.0.0",
				},
				Files: map[string][]byte{
					"Chart.yaml":               []byte("content"),
					"templates/deployment.yaml": []byte("content"),
					"templates/service.yaml":    []byte("content"),
					"templates/configmap.yaml":  []byte("content"),
				},
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateChartStructure(tt.chart)

			if tt.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

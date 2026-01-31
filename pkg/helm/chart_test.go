package helm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseChartMetadata(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid chart metadata v2",
			input: `apiVersion: v2
name: test-chart
version: 1.0.0
description: A test chart
type: application
`,
			expectError: false,
		},
		{
			name: "valid chart metadata v1",
			input: `apiVersion: v1
name: test-chart
version: 1.0.0
`,
			expectError: false,
		},
		{
			name: "missing apiVersion",
			input: `name: test-chart
version: 1.0.0
`,
			expectError: true,
			errorMsg:    "missing required field: apiVersion",
		},
		{
			name: "missing name",
			input: `apiVersion: v2
version: 1.0.0
`,
			expectError: true,
			errorMsg:    "missing required field: name",
		},
		{
			name: "missing version",
			input: `apiVersion: v2
name: test-chart
`,
			expectError: true,
			errorMsg:    "missing required field: version",
		},
		{
			name: "unsupported apiVersion",
			input: `apiVersion: v3
name: test-chart
version: 1.0.0
`,
			expectError: true,
			errorMsg:    "unsupported Chart API version",
		},
		{
			name: "invalid yaml",
			input: `apiVersion: v2
name: test-chart
version: [invalid
`,
			expectError: true,
			errorMsg:    "failed to parse Chart.yaml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metadata, err := ParseChartMetadata([]byte(tt.input))

			if tt.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
				assert.Nil(t, metadata)
			} else {
				require.NoError(t, err)
				require.NotNil(t, metadata)
				assert.NotEmpty(t, metadata.Name)
				assert.NotEmpty(t, metadata.Version)
				assert.NotEmpty(t, metadata.APIVersion)
			}
		})
	}
}

func TestParseChartMetadataWithOptionalFields(t *testing.T) {
	input := `apiVersion: v2
name: test-chart
version: 1.0.0
description: A comprehensive test chart
type: application
keywords:
  - test
  - example
home: https://example.com
sources:
  - https://github.com/example/test-chart
appVersion: "1.0"
deprecated: false
annotations:
  category: testing
maintainers:
  - name: Test Maintainer
    email: test@example.com
    url: https://example.com
dependencies:
  - name: common
    version: 1.0.0
    repository: https://charts.example.com
`

	metadata, err := ParseChartMetadata([]byte(input))
	require.NoError(t, err)
	require.NotNil(t, metadata)

	assert.Equal(t, "v2", metadata.APIVersion)
	assert.Equal(t, "test-chart", metadata.Name)
	assert.Equal(t, "1.0.0", metadata.Version)
	assert.Equal(t, "A comprehensive test chart", metadata.Description)
	assert.Equal(t, "application", metadata.Type)
	assert.Equal(t, []string{"test", "example"}, metadata.Keywords)
	assert.Equal(t, "https://example.com", metadata.Home)
	assert.Equal(t, []string{"https://github.com/example/test-chart"}, metadata.Sources)
	assert.Equal(t, "1.0", metadata.AppVersion)
	assert.False(t, metadata.Deprecated)
	assert.Equal(t, "testing", metadata.Annotations["category"])
	assert.Len(t, metadata.Maintainers, 1)
	assert.Equal(t, "Test Maintainer", metadata.Maintainers[0].Name)
	assert.Len(t, metadata.Dependencies, 1)
	assert.Equal(t, "common", metadata.Dependencies[0].Name)
}

func TestValidateChartMetadata(t *testing.T) {
	tests := []struct {
		name        string
		metadata    *ChartMetadata
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid metadata",
			metadata: &ChartMetadata{
				APIVersion: "v2",
				Name:       "test",
				Version:    "1.0.0",
			},
			expectError: false,
		},
		{
			name: "missing apiVersion",
			metadata: &ChartMetadata{
				Name:    "test",
				Version: "1.0.0",
			},
			expectError: true,
			errorMsg:    "missing required field: apiVersion",
		},
		{
			name: "missing name",
			metadata: &ChartMetadata{
				APIVersion: "v2",
				Version:    "1.0.0",
			},
			expectError: true,
			errorMsg:    "missing required field: name",
		},
		{
			name: "missing version",
			metadata: &ChartMetadata{
				APIVersion: "v2",
				Name:       "test",
			},
			expectError: true,
			errorMsg:    "missing required field: version",
		},
		{
			name: "unsupported apiVersion",
			metadata: &ChartMetadata{
				APIVersion: "v99",
				Name:       "test",
				Version:    "1.0.0",
			},
			expectError: true,
			errorMsg:    "unsupported Chart API version",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateChartMetadata(tt.metadata)

			if tt.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

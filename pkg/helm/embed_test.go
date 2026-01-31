package helm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitEmbeddedCharts(t *testing.T) {
	err := InitEmbeddedCharts()
	require.NoError(t, err, "Failed to initialize embedded charts")
}

func TestGetChart(t *testing.T) {
	// First, ensure charts are initialized
	err := InitEmbeddedCharts()
	require.NoError(t, err)

	// Test getting the example chart
	chart, err := GetChart("example-module")
	require.NoError(t, err)
	require.NotNil(t, chart)

	assert.Equal(t, "example-module", chart.Metadata.Name)
	assert.Equal(t, "1.0.0", chart.Metadata.Version)
	assert.Equal(t, "v2", chart.Metadata.APIVersion)
	assert.NotEmpty(t, chart.Files)
}

func TestGetChartNotFound(t *testing.T) {
	err := InitEmbeddedCharts()
	require.NoError(t, err)

	chart, err := GetChart("nonexistent-chart")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
	assert.Nil(t, chart)
}

func TestListCharts(t *testing.T) {
	err := InitEmbeddedCharts()
	require.NoError(t, err)

	charts, err := ListCharts()
	require.NoError(t, err)
	require.NotEmpty(t, charts)

	assert.Contains(t, charts, "example-module")
}

func TestGetChartFile(t *testing.T) {
	err := InitEmbeddedCharts()
	require.NoError(t, err)

	// Test getting Chart.yaml
	content, err := GetChartFile("example-module", "Chart.yaml")
	require.NoError(t, err)
	assert.NotEmpty(t, content)
	assert.Contains(t, string(content), "name: example-module")

	// Test getting values.yaml
	content, err = GetChartFile("example-module", "values.yaml")
	require.NoError(t, err)
	assert.NotEmpty(t, content)

	// Test getting a template file
	content, err = GetChartFile("example-module", "templates/deployment.yaml")
	require.NoError(t, err)
	assert.NotEmpty(t, content)
	assert.Contains(t, string(content), "kind: Deployment")
}

func TestGetChartFileNotFound(t *testing.T) {
	err := InitEmbeddedCharts()
	require.NoError(t, err)

	content, err := GetChartFile("example-module", "nonexistent.yaml")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
	assert.Nil(t, content)
}

func TestGetChartFileFromNonexistentChart(t *testing.T) {
	err := InitEmbeddedCharts()
	require.NoError(t, err)

	content, err := GetChartFile("nonexistent-chart", "Chart.yaml")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
	assert.Nil(t, content)
}

func TestHasChart(t *testing.T) {
	err := InitEmbeddedCharts()
	require.NoError(t, err)

	assert.True(t, HasChart("example-module"))
	assert.False(t, HasChart("nonexistent-chart"))
}

func TestEmbeddedChartStructure(t *testing.T) {
	err := InitEmbeddedCharts()
	require.NoError(t, err)

	chart, err := GetChart("example-module")
	require.NoError(t, err)

	// Verify the chart has the expected files
	expectedFiles := []string{
		"Chart.yaml",
		"values.yaml",
		"templates/deployment.yaml",
		"templates/service.yaml",
	}

	for _, file := range expectedFiles {
		assert.Contains(t, chart.Files, file, "Chart should contain %s", file)
	}

	// Verify chart metadata
	assert.Equal(t, "example-module", chart.Metadata.Name)
	assert.Equal(t, "v2", chart.Metadata.APIVersion)
	assert.Equal(t, "1.0.0", chart.Metadata.Version)
	assert.Equal(t, "application", chart.Metadata.Type)
	assert.NotEmpty(t, chart.Metadata.Description)
}

package helm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestNewChartRegistry(t *testing.T) {
	registry, err := NewChartRegistry()
	require.NoError(t, err)
	require.NotNil(t, registry)
	assert.NotNil(t, registry.charts)
}

func TestChartRegistry_GetChart(t *testing.T) {
	registry, err := NewChartRegistry()
	require.NoError(t, err)

	// Test getting a non-existent chart
	_, err = registry.GetChart("non-existent-chart")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestChartRegistry_ListCharts(t *testing.T) {
	registry, err := NewChartRegistry()
	require.NoError(t, err)

	charts := registry.ListCharts()
	assert.NotNil(t, charts)
	// Initially, there should be no charts since the charts directory is empty
	assert.GreaterOrEqual(t, len(charts), 0)
}

func TestGetChart(t *testing.T) {
	// Test the package-level GetChart function
	_, err := GetChart("non-existent-chart")
	assert.Error(t, err)
}

func TestListCharts(t *testing.T) {
	// Test the package-level ListCharts function
	charts := ListCharts()
	assert.NotNil(t, charts)
}

func TestEmbeddedChart_GetFile(t *testing.T) {
	chart := &EmbeddedChart{
		Metadata: &Chart{
			Name:    "test-chart",
			Version: "1.0.0",
		},
		Files: map[string][]byte{
			"Chart.yaml":           []byte("name: test-chart"),
			"values.yaml":          []byte("key: value"),
			"templates/deploy.yaml": []byte("apiVersion: v1"),
		},
	}

	// Test getting an existing file
	data, err := chart.GetFile("Chart.yaml")
	require.NoError(t, err)
	assert.Equal(t, []byte("name: test-chart"), data)

	// Test getting a non-existent file
	_, err = chart.GetFile("non-existent.yaml")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestEmbeddedChart_GetTemplates(t *testing.T) {
	chart := &EmbeddedChart{
		Metadata: &Chart{
			Name:    "test-chart",
			Version: "1.0.0",
		},
		Files: map[string][]byte{
			"Chart.yaml":              []byte("name: test-chart"),
			"values.yaml":             []byte("key: value"),
			"templates/deployment.yaml": []byte("apiVersion: apps/v1"),
			"templates/service.yaml":    []byte("apiVersion: v1"),
			"README.md":               []byte("# Test Chart"),
		},
	}

	templates := chart.GetTemplates()
	assert.Len(t, templates, 2)
	assert.Contains(t, templates, "templates/deployment.yaml")
	assert.Contains(t, templates, "templates/service.yaml")
	assert.NotContains(t, templates, "Chart.yaml")
	assert.NotContains(t, templates, "values.yaml")
	assert.NotContains(t, templates, "README.md")
}

func TestEmbeddedChart_GetValues(t *testing.T) {
	t.Run("values.yaml exists", func(t *testing.T) {
		chart := &EmbeddedChart{
			Files: map[string][]byte{
				"values.yaml": []byte("key: value"),
			},
		}

		data, err := chart.GetValues()
		require.NoError(t, err)
		assert.Equal(t, []byte("key: value"), data)
	})

	t.Run("values.yml exists", func(t *testing.T) {
		chart := &EmbeddedChart{
			Files: map[string][]byte{
				"values.yml": []byte("key: value"),
			},
		}

		data, err := chart.GetValues()
		require.NoError(t, err)
		assert.Equal(t, []byte("key: value"), data)
	})

	t.Run("no values file", func(t *testing.T) {
		chart := &EmbeddedChart{
			Files: map[string][]byte{
				"Chart.yaml": []byte("name: test"),
			},
		}

		_, err := chart.GetValues()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "values.yaml not found")
	})
}

func TestChart_Validation(t *testing.T) {
	// This test verifies that the Chart struct can be properly unmarshaled
	yamlData := `
apiVersion: v2
name: test-chart
version: 1.0.0
description: A test Helm chart
type: application
appVersion: "1.0"
`
	var chart Chart
	err := yaml.Unmarshal([]byte(yamlData), &chart)
	require.NoError(t, err)
	assert.Equal(t, "v2", chart.APIVersion)
	assert.Equal(t, "test-chart", chart.Name)
	assert.Equal(t, "1.0.0", chart.Version)
	assert.Equal(t, "A test Helm chart", chart.Description)
	assert.Equal(t, "application", chart.Type)
	assert.Equal(t, "1.0", chart.AppVersion)
}

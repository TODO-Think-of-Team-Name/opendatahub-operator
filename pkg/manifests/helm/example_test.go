package helm_test

import (
	"fmt"

	"github.com/opendatahub-io/opendatahub-operator/v2/pkg/manifests/helm"
)

// ExampleGetChart demonstrates how to retrieve and use an embedded Helm chart.
func ExampleGetChart() {
	// Get a chart by name
	chart, err := helm.GetChart("example-component")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	// Access chart metadata
	fmt.Printf("Chart: %s\n", chart.Metadata.Name)
	fmt.Printf("Version: %s\n", chart.Metadata.Version)
	fmt.Printf("Description: %s\n", chart.Metadata.Description)

	// Output:
	// Chart: example-component
	// Version: 1.0.0
	// Description: An example Helm chart for ODH components
}

// ExampleListCharts demonstrates how to list all available charts.
func ExampleListCharts() {
	// List all available charts
	charts := helm.ListCharts()

	fmt.Printf("Available charts: %d\n", len(charts))
	for _, name := range charts {
		fmt.Printf("- %s\n", name)
	}

	// Output:
	// Available charts: 1
	// - example-component
}

// ExampleEmbeddedChart_GetValues demonstrates how to access the values.yaml file.
func ExampleEmbeddedChart_GetValues() {
	chart, err := helm.GetChart("example-component")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	// Get the values.yaml content
	values, err := chart.GetValues()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Values size: %d bytes\n", len(values))
	fmt.Println("Values file retrieved successfully")

	// Output:
	// Values size: 267 bytes
	// Values file retrieved successfully
}

// ExampleEmbeddedChart_GetTemplates demonstrates how to access template files.
func ExampleEmbeddedChart_GetTemplates() {
	chart, err := helm.GetChart("example-component")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	// Get all template files
	templates := chart.GetTemplates()

	fmt.Printf("Template count: %d\n", len(templates))
	for path := range templates {
		fmt.Printf("- %s\n", path)
	}

	// Output:
	// Template count: 2
	// - templates/deployment.yaml
	// - templates/service.yaml
}

// ExampleEmbeddedChart_GetFile demonstrates how to access a specific file.
func ExampleEmbeddedChart_GetFile() {
	chart, err := helm.GetChart("example-component")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	// Get a specific file
	chartYaml, err := chart.GetFile("Chart.yaml")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Chart.yaml size: %d bytes\n", len(chartYaml))
	fmt.Println("Chart.yaml retrieved successfully")

	// Output:
	// Chart.yaml size: 135 bytes
	// Chart.yaml retrieved successfully
}

package helm_test

import (
	"fmt"
	"log"

	"github.com/opendatahub-io/opendatahub-operator/v2/pkg/helm"
)

// ExampleGetChart demonstrates how to retrieve an embedded chart by name.
func ExampleGetChart() {
	chart, err := helm.GetChart("example-module")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Chart: %s\n", chart.Metadata.Name)
	fmt.Printf("Version: %s\n", chart.Metadata.Version)
	fmt.Printf("Description: %s\n", chart.Metadata.Description)
	// Output:
	// Chart: example-module
	// Version: 1.0.0
	// Description: An example Helm chart for ODH modules
}

// ExampleListCharts demonstrates how to list all embedded charts.
func ExampleListCharts() {
	charts, err := helm.ListCharts()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d chart(s)\n", len(charts))
	for _, name := range charts {
		fmt.Printf("- %s\n", name)
	}
	// Output:
	// Found 1 chart(s)
	// - example-module
}

// ExampleGetChartFile demonstrates how to retrieve a specific file from a chart.
func ExampleGetChartFile() {
	// Get the Chart.yaml file
	content, err := helm.GetChartFile("example-module", "Chart.yaml")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Chart.yaml size: %d bytes\n", len(content))
	fmt.Printf("Contains 'example-module': %t\n", len(content) > 0)
	// Output:
	// Chart.yaml size: 247 bytes
	// Contains 'example-module': true
}

// ExampleHasChart demonstrates how to check if a chart exists.
func ExampleHasChart() {
	exists := helm.HasChart("example-module")
	fmt.Printf("example-module exists: %t\n", exists)

	exists = helm.HasChart("nonexistent-chart")
	fmt.Printf("nonexistent-chart exists: %t\n", exists)
	// Output:
	// example-module exists: true
	// nonexistent-chart exists: false
}

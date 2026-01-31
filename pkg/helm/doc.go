// Package helm provides functionality for embedding and accessing Helm charts
// within the ODH operator binary.
//
// This package implements a build-time mechanism to discover and embed Helm charts
// based on standard Chart.yaml files. Charts are embedded using Go's embed directive
// and can be accessed at runtime by name.
//
// # Chart Discovery
//
// Charts are automatically discovered during build by scanning the charts/ directory
// for Chart.yaml files. Each chart must have:
//   - A valid Chart.yaml with required fields (apiVersion, name, version)
//   - At least one template file in the templates/ directory
//
// # Usage
//
// To access an embedded chart:
//
//	chart, err := helm.GetChart("my-module")
//	if err != nil {
//	    return err
//	}
//
// To get a specific file from a chart:
//
//	content, err := helm.GetChartFile("my-module", "templates/deployment.yaml")
//	if err != nil {
//	    return err
//	}
//
// To list all available charts:
//
//	charts, err := helm.ListCharts()
//	if err != nil {
//	    return err
//	}
//
// # Adding New Charts
//
// See docs/HELM_MODULES.md for detailed instructions on adding new Helm-based modules.
package helm

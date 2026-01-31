# Helm Chart Embedding

This package provides functionality to embed Helm charts into the ODH operator binary at build time.

## Overview

The Helm embedding mechanism allows the operator to be self-contained and not require runtime network access to fetch module manifests. Charts are discovered based on standard `Chart.yaml` files and embedded into the binary during the build process.

## Package Structure

- `chart.go` - Defines chart types and metadata parsing
- `discovery.go` - Chart discovery logic for finding and loading charts
- `embed.go` - Embedding mechanism and runtime chart access
- `charts/` - Directory containing Helm charts to be embedded

## Usage

### Accessing Embedded Charts

```go
import "github.com/opendatahub-io/opendatahub-operator/v2/pkg/helm"

// Get a chart by name
chart, err := helm.GetChart("example-module")
if err != nil {
    return err
}

// Access chart metadata
fmt.Printf("Chart: %s v%s\n", chart.Metadata.Name, chart.Metadata.Version)

// Get a specific file from the chart
templateContent, err := helm.GetChartFile("example-module", "templates/deployment.yaml")
if err != nil {
    return err
}

// List all available charts
charts, err := helm.ListCharts()
if err != nil {
    return err
}

// Check if a chart exists
if helm.HasChart("my-module") {
    // Chart is available
}
```

### Chart Structure

Each chart must follow the standard Helm chart structure:

```
charts/
└── my-module/
    ├── Chart.yaml          # Required: Chart metadata
    ├── values.yaml         # Optional: Default values
    └── templates/          # Required: At least one template file
        ├── deployment.yaml
        └── service.yaml
```

### Chart.yaml Requirements

The `Chart.yaml` file must contain the following required fields:

- `apiVersion`: Chart API version (v1 or v2)
- `name`: Chart name (used for runtime lookup)
- `version`: Chart version (SemVer format)

Example:

```yaml
apiVersion: v2
name: my-module
version: 1.0.0
description: My ODH module
type: application
```

## Build-Time Behavior

Charts are automatically discovered and embedded during the Go build process using the `//go:embed` directive. The build will fail with clear error messages if:

- A `Chart.yaml` file is invalid or missing required fields
- A chart has no template files
- Chart metadata cannot be parsed

## Runtime Behavior

On first access, the package:

1. Discovers all embedded charts in the `charts/` directory
2. Parses each `Chart.yaml` file
3. Validates chart structure
4. Indexes charts by name for fast lookup

Charts are loaded once and cached for the lifetime of the process.

## Error Handling

All public functions return errors that should be checked:

```go
chart, err := helm.GetChart("my-module")
if err != nil {
    // Handle error - chart not found or initialization failed
}
```

Common errors:
- Chart not found: The requested chart name doesn't exist
- Initialization failed: Chart discovery or validation failed
- File not found: The requested file doesn't exist in the chart

## Testing

The package includes comprehensive unit tests:

```bash
go test ./pkg/helm/...
```

Tests cover:
- Chart metadata parsing and validation
- Chart discovery from filesystem
- Embedded chart access
- Error conditions

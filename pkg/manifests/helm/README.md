# Helm Chart Embedding Package

This package provides functionality to embed Helm charts into the ODH operator binary at build time and access them at runtime.

## Overview

The `helm` package uses Go's `embed` directive to include Helm charts directly in the operator binary. This eliminates the need for runtime network access to fetch module manifests and ensures the operator is self-contained.

## Features

- **Automatic Discovery**: Discovers Helm charts by scanning for `Chart.yaml` files
- **Build-time Embedding**: Charts are embedded during compilation using `//go:embed`
- **Runtime Access**: Charts can be accessed by name at runtime
- **Validation**: Validates chart metadata during initialization
- **Type-safe API**: Provides a clean Go API for accessing chart contents

## Usage

### Accessing Charts

```go
import "github.com/opendatahub-io/opendatahub-operator/v2/pkg/manifests/helm"

// Get a chart by name
chart, err := helm.GetChart("example-component")
if err != nil {
    log.Fatalf("Failed to get chart: %v", err)
}

// Access metadata
fmt.Printf("Chart: %s v%s\n", chart.Metadata.Name, chart.Metadata.Version)

// Get values.yaml
values, err := chart.GetValues()
if err != nil {
    log.Fatalf("Failed to get values: %v", err)
}

// Get all templates
templates := chart.GetTemplates()
for path, content := range templates {
    fmt.Printf("Template: %s\n", path)
}

// Get a specific file
deployment, err := chart.GetFile("templates/deployment.yaml")
if err != nil {
    log.Fatalf("Failed to get deployment: %v", err)
}
```

### Listing Charts

```go
// List all available charts
charts := helm.ListCharts()
for _, name := range charts {
    fmt.Printf("Available: %s\n", name)
}
```

## API Reference

### Types

#### Chart

Represents Helm chart metadata from `Chart.yaml`:

```go
type Chart struct {
    APIVersion  string // Helm chart API version
    Name        string // Chart name
    Version     string // Chart version
    Description string // Chart description (optional)
    Type        string // Chart type (optional)
    AppVersion  string // Application version (optional)
}
```

#### EmbeddedChart

Represents a complete embedded Helm chart:

```go
type EmbeddedChart struct {
    Metadata *Chart              // Parsed Chart.yaml
    Files    map[string][]byte   // All chart files
}
```

Methods:
- `GetFile(path string) ([]byte, error)`: Get a specific file by path
- `GetTemplates() map[string][]byte`: Get all template files
- `GetValues() ([]byte, error)`: Get the values.yaml file

#### ChartRegistry

Manages the collection of embedded charts:

```go
type ChartRegistry struct {
    // private fields
}
```

Methods:
- `GetChart(name string) (*EmbeddedChart, error)`: Get a chart by name
- `ListCharts() []string`: List all available chart names

### Functions

#### GetChart

```go
func GetChart(name string) (*EmbeddedChart, error)
```

Retrieves an embedded chart by name from the default registry.

**Parameters:**
- `name`: The chart name (must match the `name` field in `Chart.yaml`)

**Returns:**
- `*EmbeddedChart`: The embedded chart
- `error`: Error if chart not found or other issues

#### ListCharts

```go
func ListCharts() []string
```

Returns a list of all available chart names from the default registry.

**Returns:**
- `[]string`: Slice of chart names

#### NewChartRegistry

```go
func NewChartRegistry() (*ChartRegistry, error)
```

Creates a new ChartRegistry by discovering and loading all embedded charts. This is called automatically during package initialization.

**Returns:**
- `*ChartRegistry`: The initialized registry
- `error`: Error if chart discovery or validation fails

## Implementation Details

### Chart Discovery

The package walks the embedded filesystem looking for `Chart.yaml` or `Chart.yml` files. Each file found triggers the loading of that chart.

### Validation

During initialization, each chart is validated to ensure:
1. `Chart.yaml` is valid YAML
2. Required fields are present: `apiVersion`, `name`, `version`
3. All chart files can be read

If validation fails, the package panics during initialization, causing the build to fail.

### File Paths

All file paths within a chart are relative to the chart directory. For example:
- `Chart.yaml`
- `values.yaml`
- `templates/deployment.yaml`
- `templates/service.yaml`

Use forward slashes (`/`) in paths, regardless of the operating system.

### Embed Directive

The package uses the following embed directive:

```go
//go:embed ../../../charts/*
var chartsFS embed.FS
```

This embeds all files under the `charts/` directory (relative to the module root) into the binary.

## Testing

The package includes comprehensive unit tests in `embed_test.go`:

```bash
go test ./pkg/manifests/helm/...
```

Tests cover:
- Chart registry initialization
- Chart retrieval
- File access
- Template filtering
- Values.yaml access
- Error handling

## Error Handling

The package provides clear error messages for common issues:

- `"chart %q not found"`: The requested chart doesn't exist
- `"file %q not found in chart"`: The requested file doesn't exist in the chart
- `"values.yaml not found in chart"`: The chart doesn't have a values.yaml file
- `"chart name is required in Chart.yaml"`: Chart.yaml is missing the name field
- `"failed to parse Chart.yaml"`: Chart.yaml is not valid YAML

## Limitations

### Current Implementation

- **Embedding only**: This implementation only handles embedding charts. Template rendering is not included.
- **No Helm engine**: The Helm template engine is not integrated. Charts are stored as raw templates.
- **No release management**: Release tracking and management are not implemented.

### Future Enhancements

Planned for follow-up stories:
- Helm template rendering engine integration
- Values merging and override support
- Release management
- Hook execution
- Chart dependencies

## Examples

See the `charts/example-component/` directory for a complete example chart that demonstrates:
- Proper Chart.yaml structure
- Values.yaml with default configuration
- Template files with Go template syntax
- Standard Kubernetes resources (Deployment, Service)

## Related Documentation

- [Helm Chart Embedding Guide](../../../docs/HELM_CHART_EMBEDDING.md)
- [Charts Directory README](../../../charts/README.md)
- [Component Integration Guide](../../../docs/COMPONENT_INTEGRATION.md)

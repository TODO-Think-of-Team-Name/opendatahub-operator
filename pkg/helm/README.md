# Helm Chart Embedding

This package provides functionality to embed Helm charts into the ODH operator binary at build time.

## Overview

The Helm chart embedding mechanism allows the operator to be self-contained and not require runtime network access to fetch module manifests. Charts are discovered based on standard `Chart.yaml` files and embedded into the operator binary during the build process.

## Features

- **Chart Discovery**: Automatically discovers Helm charts in designated directories by looking for `Chart.yaml` files
- **Validation**: Validates chart metadata to ensure all required fields are present
- **Embedding**: Embeds chart contents (templates, values, Chart.yaml) into the operator binary using Go's `embed` package
- **Runtime Access**: Provides a registry for accessing embedded charts at runtime by chart name
- **Error Handling**: Clear error messages for invalid or missing Chart.yaml files

## Usage

### Embedding Charts

To embed charts in your operator, use Go's `embed` directive:

```go
package main

import (
    "embed"
    "github.com/opendatahub-io/opendatahub-operator/v2/pkg/helm"
)

//go:embed charts
var chartsFS embed.FS

func main() {
    // Discover all charts in the embedded filesystem
    charts, err := helm.DiscoverCharts(chartsFS, "charts")
    if err != nil {
        panic(err)
    }

    // Create a registry and register all charts
    registry := helm.NewRegistry()
    if err := registry.RegisterAll(charts); err != nil {
        panic(err)
    }

    // Access a chart by name
    chart, err := registry.Get("my-chart")
    if err != nil {
        panic(err)
    }

    // Get a file from the chart
    values, err := chart.GetFile("values.yaml")
    if err != nil {
        panic(err)
    }
}
```

### Chart Structure

Charts must follow the standard Helm chart structure:

```
charts/
├── my-chart/
│   ├── Chart.yaml       # Required: Chart metadata
│   ├── values.yaml      # Optional: Default values
│   └── templates/       # Optional: Kubernetes manifests
│       ├── deployment.yaml
│       └── service.yaml
```

### Chart.yaml Requirements

The `Chart.yaml` file must include the following required fields:

- `apiVersion`: Must be "v2" (Helm 3)
- `name`: Chart name (used for registry lookup)
- `version`: Chart version

Example:

```yaml
apiVersion: v2
name: my-chart
description: A sample Helm chart
type: application
version: 1.0.0
appVersion: "1.0"
```

## API Reference

### Chart Discovery

```go
func DiscoverCharts(embedFS embed.FS, rootDir string) (map[string]*Chart, error)
```

Discovers all Helm charts in the given embedded filesystem by looking for `Chart.yaml` files.

### Registry

```go
type Registry struct { ... }

func NewRegistry() *Registry
func (r *Registry) Register(chart *Chart) error
func (r *Registry) RegisterAll(charts map[string]*Chart) error
func (r *Registry) Get(name string) (*Chart, error)
func (r *Registry) Has(name string) bool
func (r *Registry) List() []string
func (r *Registry) Count() int
func (r *Registry) GetMetadata(name string) (*ChartMetadata, error)
```

### Chart

```go
type Chart struct {
    Metadata ChartMetadata
    Files    map[string][]byte
}

func (c *Chart) GetFile(path string) ([]byte, error)
func (c *Chart) ListFiles() []string
func (c *Chart) HasTemplates() bool
```

## Adding New Helm-based Modules

To add a new Helm-based module to the operator:

1. Create a new directory under `charts/` with your chart name
2. Add a `Chart.yaml` file with required metadata
3. Add your Kubernetes manifests in the `templates/` directory
4. Optionally add a `values.yaml` file with default values
5. The chart will be automatically discovered and embedded during the build process

## Build Process

The build process automatically:

1. Discovers all charts in the designated directories
2. Validates Chart.yaml files
3. Embeds chart contents into the operator binary
4. Fails with clear error messages if validation fails

## Testing

Unit tests are provided for:

- Chart metadata validation
- Chart discovery
- Chart file access
- Registry operations

Run tests with:

```bash
go test ./pkg/helm/...
```

## Limitations

- This implementation focuses on embedding only
- Template rendering will be handled in follow-up stories
- Only Helm 3 charts (apiVersion: v2) are supported
- Charts must be in the embedded filesystem at build time

## Future Enhancements

- Template rendering support
- Values merging and overrides
- Chart dependencies
- Hooks support

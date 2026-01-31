# Helm Chart Embedding

This document describes the Helm chart embedding mechanism in the ODH operator, which allows Helm charts to be embedded into the operator binary at build time.

## Overview

The ODH operator supports embedding Helm charts directly into the binary to ensure the operator is self-contained and doesn't require runtime network access to fetch module manifests. This mechanism:

- Discovers Helm charts based on standard `Chart.yaml` files
- Embeds chart contents into the operator binary during build
- Provides runtime access to embedded charts by name
- Validates charts during the build process

## Architecture

### Components

1. **Chart Discovery**: Automatically discovers Helm charts in the `charts/` directory by looking for `Chart.yaml` files
2. **Chart Validation**: Validates that each chart has required fields (`apiVersion`, `name`, `version`)
3. **Chart Embedding**: Uses Go's `embed` package to include all chart files in the binary
4. **Chart Registry**: Provides a runtime registry for accessing embedded charts by name

### Package Structure

```
pkg/manifests/helm/
├── embed.go       # Chart embedding and registry implementation
└── embed_test.go  # Unit tests for chart embedding
```

## Adding a New Helm-Based Module

To add a new Helm-based module to the operator, follow these steps:

### 1. Create the Chart Directory Structure

Create a new directory under `charts/` with the standard Helm chart structure:

```bash
mkdir -p charts/my-component/templates
```

### 2. Create Chart.yaml

Create a `Chart.yaml` file with the required metadata:

```yaml
apiVersion: v2
name: my-component
version: 1.0.0
description: Description of my component
type: application
appVersion: "1.0"
```

**Required fields:**
- `apiVersion`: Helm chart API version (use `v2` for Helm 3)
- `name`: Unique chart name
- `version`: Chart version in semver format

**Optional fields:**
- `description`: Human-readable description
- `type`: Chart type (`application` or `library`)
- `appVersion`: Version of the application being deployed

### 3. Create values.yaml

Create a `values.yaml` file with default configuration values:

```yaml
# Default values for my-component
replicaCount: 1

image:
  repository: my-component
  pullPolicy: IfNotPresent
  tag: "latest"

service:
  type: ClusterIP
  port: 80
```

### 4. Add Kubernetes Manifest Templates

Create Kubernetes manifest templates in the `templates/` directory:

**templates/deployment.yaml:**
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ .Release.Name }}-my-component
spec:
  replicas: {{ .Values.replicaCount }}
  selector:
    matchLabels:
      app: {{ .Release.Name }}-my-component
  template:
    metadata:
      labels:
        app: {{ .Release.Name }}-my-component
    spec:
      containers:
      - name: my-component
        image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"
        imagePullPolicy: {{ .Values.image.pullPolicy }}
```

### 5. Build the Operator

Rebuild the operator to embed the new chart:

```bash
make build
```

The build process will:
- Discover the new chart
- Validate the `Chart.yaml` file
- Embed all chart files into the binary
- Fail with clear error messages if validation fails

## Using Embedded Charts at Runtime

### Accessing Charts

Use the `helm` package to access embedded charts in your code:

```go
import "github.com/opendatahub-io/opendatahub-operator/v2/pkg/manifests/helm"

// Get a specific chart by name
chart, err := helm.GetChart("my-component")
if err != nil {
    return fmt.Errorf("failed to get chart: %w", err)
}

// Access chart metadata
fmt.Printf("Chart: %s v%s\n", chart.Metadata.Name, chart.Metadata.Version)
fmt.Printf("Description: %s\n", chart.Metadata.Description)
```

### Listing Available Charts

```go
// List all available charts
charts := helm.ListCharts()
for _, name := range charts {
    fmt.Printf("Available chart: %s\n", name)
}
```

### Accessing Chart Files

```go
// Get the values.yaml file
valuesData, err := chart.GetValues()
if err != nil {
    return fmt.Errorf("failed to get values: %w", err)
}

// Get all template files
templates := chart.GetTemplates()
for path, data := range templates {
    fmt.Printf("Template: %s (%d bytes)\n", path, len(data))
}

// Get a specific file
data, err := chart.GetFile("templates/deployment.yaml")
if err != nil {
    return fmt.Errorf("failed to get file: %w", err)
}
```

### EmbeddedChart API

The `EmbeddedChart` type provides the following methods:

- `GetFile(path string) ([]byte, error)`: Get a specific file by path
- `GetTemplates() map[string][]byte`: Get all template files
- `GetValues() ([]byte, error)`: Get the values.yaml file

The `Metadata` field contains the parsed `Chart.yaml` information:

```go
type Chart struct {
    APIVersion  string
    Name        string
    Version     string
    Description string
    Type        string
    AppVersion  string
}
```

## Chart Validation

During the build process, charts are validated to ensure:

1. **Chart.yaml exists**: Each chart directory must contain a `Chart.yaml` or `Chart.yml` file
2. **Required fields are present**:
   - `apiVersion` must be specified
   - `name` must be non-empty
   - `version` must be specified
3. **Valid YAML syntax**: The `Chart.yaml` file must be parseable
4. **Unique names**: Each chart must have a unique name

If validation fails, the build will fail with a clear error message indicating the problem.

## Template Rendering

**Note**: The current implementation supports chart embedding only. Template rendering functionality will be added in follow-up stories.

For now, charts are stored in their raw template form. You can access the template files and implement custom rendering logic as needed.

Future enhancements will include:
- Helm template rendering engine integration
- Values merging and override support
- Release management
- Hook execution

## Example

See the `charts/example-component/` directory for a complete example of a Helm chart that can be embedded in the operator.

## Troubleshooting

### Build Errors

**Error: "chart name is required in Chart.yaml"**
- Ensure your `Chart.yaml` has a `name` field with a non-empty value

**Error: "chart version is required in Chart.yaml"**
- Ensure your `Chart.yaml` has a `version` field

**Error: "failed to parse Chart.yaml"**
- Verify that your `Chart.yaml` is valid YAML syntax
- Use a YAML validator or linter to check for syntax errors

**Error: "failed to read Chart.yaml"**
- Ensure the file is named exactly `Chart.yaml` or `Chart.yml`
- Check file permissions

### Runtime Errors

**Error: "chart 'name' not found"**
- Ensure the chart was added before the operator was built
- Rebuild the operator with `make build`
- Verify the chart name matches exactly (case-sensitive)

**Error: "file 'path' not found in chart"**
- Check that the file exists in the chart directory
- Verify the path is relative to the chart root
- Use forward slashes (`/`) in paths, not backslashes

## Best Practices

1. **Follow Helm conventions**: Use standard Helm chart structure and naming
2. **Keep charts simple**: Focus on essential Kubernetes resources
3. **Document values**: Add comments in `values.yaml` to explain options
4. **Version appropriately**: Follow semantic versioning for chart versions
5. **Test locally**: Validate chart structure before committing
6. **Minimize chart size**: Only include necessary files
7. **Use meaningful names**: Chart names should clearly identify the component

## References

- [Helm Chart Structure](https://helm.sh/docs/topics/charts/)
- [Helm Chart.yaml Specification](https://helm.sh/docs/topics/charts/#the-chartyaml-file)
- [Helm Template Guide](https://helm.sh/docs/chart_template_guide/)
- [Go embed Package](https://pkg.go.dev/embed)
- [Component Integration Guide](./COMPONENT_INTEGRATION.md)

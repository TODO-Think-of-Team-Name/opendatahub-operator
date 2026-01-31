# Helm Chart Embedding - Quick Start

This is a quick reference for using the Helm chart embedding feature.

## For Users: Accessing Embedded Charts

```go
import "github.com/opendatahub-io/opendatahub-operator/v2/pkg/helm"

// Get a chart
chart, err := helm.GetChart("example-module")
if err != nil {
    log.Fatal(err)
}

// Use chart metadata
fmt.Printf("Chart: %s v%s\n", chart.Metadata.Name, chart.Metadata.Version)

// Get a template file
deployment, err := helm.GetChartFile("example-module", "templates/deployment.yaml")
if err != nil {
    log.Fatal(err)
}

// List all available charts
charts, err := helm.ListCharts()
for _, name := range charts {
    fmt.Println(name)
}

// Check if a chart exists
if helm.HasChart("my-module") {
    // Chart is available
}
```

## For Developers: Adding a New Chart

### 1. Create Chart Directory

```bash
mkdir -p pkg/helm/charts/my-module/templates
```

### 2. Create Chart.yaml

```yaml
apiVersion: v2
name: my-module
version: 1.0.0
description: My ODH module
type: application
```

### 3. Create values.yaml (optional)

```yaml
replicaCount: 1
image:
  repository: my-image
  tag: latest
```

### 4. Create Templates

Create at least one file in `templates/`:

```yaml
# templates/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ .Release.Name }}-{{ .Chart.Name }}
spec:
  replicas: {{ .Values.replicaCount }}
  template:
    spec:
      containers:
      - name: {{ .Chart.Name }}
        image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"
```

### 5. Build

```bash
make build
```

Your chart is now embedded and accessible via `helm.GetChart("my-module")`!

## Common Patterns

### Iterate Over Chart Files

```go
chart, _ := helm.GetChart("my-module")
for path, content := range chart.Files {
    fmt.Printf("File: %s (%d bytes)\n", path, len(content))
}
```

### Access Chart Metadata

```go
chart, _ := helm.GetChart("my-module")
fmt.Printf("Name: %s\n", chart.Metadata.Name)
fmt.Printf("Version: %s\n", chart.Metadata.Version)
fmt.Printf("Description: %s\n", chart.Metadata.Description)
fmt.Printf("Type: %s\n", chart.Metadata.Type)
```

### Error Handling

```go
chart, err := helm.GetChart("my-module")
if err != nil {
    // Chart not found or initialization failed
    return fmt.Errorf("failed to get chart: %w", err)
}

content, err := helm.GetChartFile("my-module", "values.yaml")
if err != nil {
    // File not found in chart
    return fmt.Errorf("failed to get file: %w", err)
}
```

## Validation

Charts are validated at build time. The build will fail if:

- Chart.yaml is missing `apiVersion`, `name`, or `version`
- Chart.yaml has invalid YAML syntax
- Chart has no template files
- Chart.yaml has unsupported API version (not v1 or v2)

## Documentation

- **Full User Guide**: [../../docs/HELM_MODULES.md](../../docs/HELM_MODULES.md)
- **Package Documentation**: [README.md](README.md)
- **Example Chart**: [charts/example-module/](charts/example-module/)

## Testing

```bash
# Run all helm package tests
go test ./pkg/helm/... -v

# Run specific test
go test ./pkg/helm/ -run TestGetChart -v

# Run with coverage
go test ./pkg/helm/... -cover
```

## Troubleshooting

**Chart not found at runtime**
- Verify chart name matches directory name
- Check Chart.yaml has correct `name` field
- Rebuild the operator

**Build fails with "missing required field"**
- Ensure Chart.yaml has `apiVersion`, `name`, and `version`

**Build fails with "has no templates"**
- Add at least one file to the `templates/` directory

## Example Chart

See `pkg/helm/charts/example-module/` for a complete working example with:
- Chart.yaml with all standard fields
- values.yaml with configuration
- Deployment and Service templates

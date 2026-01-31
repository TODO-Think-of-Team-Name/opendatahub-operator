# Helm Charts

This directory contains Helm charts that are embedded into the ODH operator binary at build time.

## Overview

The ODH operator uses Go's `embed` package to include Helm charts directly in the binary, eliminating the need for runtime network access to fetch module manifests. Charts are discovered automatically during the build process based on the presence of `Chart.yaml` files.

## Directory Structure

Each Helm chart should follow the standard Helm chart structure:

```
charts/
├── example-component/
│   ├── Chart.yaml          # Required: Chart metadata
│   ├── values.yaml         # Optional: Default values
│   ├── templates/          # Optional: Kubernetes manifest templates
│   │   ├── deployment.yaml
│   │   └── service.yaml
│   └── README.md           # Optional: Chart documentation
```

## Adding a New Helm-Based Module

To add a new Helm-based module to the operator:

1. **Create the chart directory**:
   ```bash
   mkdir -p charts/my-component/templates
   ```

2. **Create Chart.yaml** with required metadata:
   ```yaml
   apiVersion: v2
   name: my-component
   version: 1.0.0
   description: Description of my component
   type: application
   appVersion: "1.0"
   ```

   Required fields:
   - `apiVersion`: Helm chart API version (use `v2`)
   - `name`: Chart name (must be unique)
   - `version`: Chart version (semver format)

3. **Create values.yaml** with default configuration:
   ```yaml
   # Default values for my-component
   replicaCount: 1
   image:
     repository: my-component
     tag: latest
   ```

4. **Add Kubernetes manifest templates** in the `templates/` directory:
   - Use Go template syntax for dynamic values
   - Reference values using `{{ .Values.key }}`
   - Use Helm built-in objects like `{{ .Release.Name }}`

5. **Build the operator** to embed the new chart:
   ```bash
   make build
   ```

## Chart Validation

During the build process, the operator validates all charts:

- **Chart.yaml must exist** in each chart directory
- **Required fields must be present**: `apiVersion`, `name`, `version`
- **Chart.yaml must be valid YAML** and parsable
- **Build will fail** with clear error messages if validation fails

## Accessing Charts at Runtime

Charts can be accessed programmatically in the operator code:

```go
import "github.com/opendatahub-io/opendatahub-operator/v2/pkg/manifests/helm"

// Get a specific chart
chart, err := helm.GetChart("my-component")
if err != nil {
    // Handle error
}

// Access chart metadata
fmt.Println(chart.Metadata.Name)
fmt.Println(chart.Metadata.Version)

// Get chart files
valuesData, err := chart.GetValues()
templates := chart.GetTemplates()

// List all available charts
charts := helm.ListCharts()
```

## Chart Rendering

**Note**: The current implementation supports chart embedding only. Template rendering functionality will be added in follow-up stories. For now, charts are stored in their raw template form and can be accessed for custom rendering logic.

## Example Chart

The `example-component` chart in this directory demonstrates the basic structure and can be used as a template for creating new charts.

## Best Practices

1. **Keep charts simple**: Focus on the essential Kubernetes resources needed for the component
2. **Use meaningful names**: Chart names should match the component they deploy
3. **Document values**: Add comments in `values.yaml` to explain configuration options
4. **Version appropriately**: Follow semantic versioning for chart versions
5. **Test locally**: Validate your chart structure before committing

## Troubleshooting

### Build fails with "chart name is required"
Ensure your `Chart.yaml` has a `name` field with a non-empty value.

### Build fails with "failed to parse Chart.yaml"
Verify that your `Chart.yaml` is valid YAML syntax. Use a YAML validator or linter.

### Chart not found at runtime
Ensure the chart directory contains a `Chart.yaml` file and the operator was rebuilt after adding the chart.

## References

- [Helm Chart Structure](https://helm.sh/docs/topics/charts/)
- [Helm Chart.yaml Specification](https://helm.sh/docs/topics/charts/#the-chartyaml-file)
- [Go embed Package](https://pkg.go.dev/embed)

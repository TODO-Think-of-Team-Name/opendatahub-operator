# Embedded Helm Charts

This directory contains Helm charts that are embedded into the ODH operator binary at build time.

## Directory Structure

Each subdirectory represents a Helm chart that will be embedded:

```
charts/
├── example-module/     # Example chart demonstrating the structure
│   ├── Chart.yaml      # Chart metadata (required)
│   ├── values.yaml     # Default values (optional)
│   └── templates/      # Kubernetes manifests (required)
│       ├── deployment.yaml
│       └── service.yaml
└── your-module/        # Add your charts here
    ├── Chart.yaml
    ├── values.yaml
    └── templates/
        └── ...
```

## Adding a New Chart

1. Create a new directory with your chart name (lowercase, hyphen-separated)
2. Add a `Chart.yaml` file with required metadata
3. Create a `templates/` directory with at least one Kubernetes manifest
4. Optionally add a `values.yaml` file with default configuration

See [../../docs/HELM_MODULES.md](../../docs/HELM_MODULES.md) for detailed instructions.

## Requirements

Each chart must:
- Have a valid `Chart.yaml` with `apiVersion`, `name`, and `version` fields
- Contain at least one file in the `templates/` directory
- Use standard Helm chart structure

## Build Process

Charts in this directory are automatically:
1. Discovered during the build process
2. Validated for correct structure
3. Embedded into the operator binary using Go's embed directive

No manual build steps are required.

## Runtime Access

Charts can be accessed at runtime using the helm package:

```go
import "github.com/opendatahub-io/opendatahub-operator/v2/pkg/helm"

chart, err := helm.GetChart("your-module")
if err != nil {
    return err
}
```

## Example Chart

The `example-module/` directory contains a complete example chart demonstrating:
- Proper Chart.yaml structure
- Default values configuration
- Kubernetes Deployment and Service templates
- Template variable usage

Use this as a reference when creating new charts.

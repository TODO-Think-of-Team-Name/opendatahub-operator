# Adding Helm-Based Modules to ODH Operator

This guide explains how to add new Helm-based modules to the OpenDataHub operator.

## Overview

The ODH operator supports embedding Helm charts at build time, allowing modules to be packaged directly into the operator binary. This eliminates the need for runtime network access to fetch manifests and ensures the operator is self-contained.

## Prerequisites

- Basic understanding of Helm charts
- Familiarity with Kubernetes manifests
- Go development environment (for testing)

## Step-by-Step Guide

### 1. Create Chart Directory Structure

Create a new directory under `pkg/helm/charts/` with your module name:

```bash
mkdir -p pkg/helm/charts/my-module/templates
```

### 2. Create Chart.yaml

Create a `Chart.yaml` file with the required metadata:

```yaml
apiVersion: v2
name: my-module
description: Description of my module
type: application
version: 1.0.0
appVersion: "1.0"
keywords:
  - opendatahub
  - my-module
home: https://opendatahub.io
maintainers:
  - name: Your Name
    email: your.email@example.com
```

**Required Fields:**
- `apiVersion`: Must be `v1` or `v2` (recommend `v2`)
- `name`: Unique identifier for your module (used for runtime lookup)
- `version`: SemVer version of the chart

**Optional but Recommended:**
- `description`: Brief description of the module
- `type`: Chart type (`application` or `library`)
- `appVersion`: Version of the application being deployed
- `keywords`: Search keywords
- `maintainers`: List of maintainers

### 3. Create values.yaml

Define default configuration values:

```yaml
# Default values for my-module
replicaCount: 1

image:
  repository: quay.io/opendatahub/my-module
  pullPolicy: IfNotPresent
  tag: "latest"

service:
  type: ClusterIP
  port: 8080

resources:
  limits:
    cpu: 500m
    memory: 512Mi
  requests:
    cpu: 100m
    memory: 128Mi

# Module-specific configuration
config:
  enableFeatureX: true
  logLevel: info
```

### 4. Create Templates

Add Kubernetes manifest templates in the `templates/` directory. Templates use Go templating syntax with Helm-specific functions.

**Example: templates/deployment.yaml**

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ .Release.Name }}-{{ .Chart.Name }}
  namespace: {{ .Release.Namespace }}
  labels:
    app: {{ .Chart.Name }}
    release: {{ .Release.Name }}
    app.kubernetes.io/name: {{ .Chart.Name }}
    app.kubernetes.io/version: {{ .Chart.AppVersion }}
spec:
  replicas: {{ .Values.replicaCount }}
  selector:
    matchLabels:
      app: {{ .Chart.Name }}
      release: {{ .Release.Name }}
  template:
    metadata:
      labels:
        app: {{ .Chart.Name }}
        release: {{ .Release.Name }}
    spec:
      containers:
      - name: {{ .Chart.Name }}
        image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"
        imagePullPolicy: {{ .Values.image.pullPolicy }}
        ports:
        - name: http
          containerPort: {{ .Values.service.port }}
          protocol: TCP
        resources:
          {{- toYaml .Values.resources | nindent 10 }}
        env:
        - name: LOG_LEVEL
          value: {{ .Values.config.logLevel }}
```

**Example: templates/service.yaml**

```yaml
apiVersion: v1
kind: Service
metadata:
  name: {{ .Release.Name }}-{{ .Chart.Name }}
  namespace: {{ .Release.Namespace }}
  labels:
    app: {{ .Chart.Name }}
    release: {{ .Release.Name }}
spec:
  type: {{ .Values.service.type }}
  ports:
  - port: {{ .Values.service.port }}
    targetPort: http
    protocol: TCP
    name: http
  selector:
    app: {{ .Chart.Name }}
    release: {{ .Release.Name }}
```

### 5. Validate Your Chart

Before building, validate your chart structure:

```bash
# Run unit tests to ensure chart is discoverable
make unit-test

# Or test the helm package specifically
go test ./pkg/helm/...
```

The build will fail with clear error messages if:
- `Chart.yaml` is missing or invalid
- Required fields are missing
- No template files exist
- YAML syntax is incorrect

### 6. Build the Operator

Build the operator to embed your chart:

```bash
make build
```

The chart will be automatically discovered and embedded during the build process.

### 7. Access Your Chart at Runtime

Use the helm package to access your embedded chart:

```go
import "github.com/opendatahub-io/opendatahub-operator/v2/pkg/helm"

// Get the chart
chart, err := helm.GetChart("my-module")
if err != nil {
    return fmt.Errorf("failed to get chart: %w", err)
}

// Access metadata
fmt.Printf("Loaded chart: %s v%s\n", chart.Metadata.Name, chart.Metadata.Version)

// Get specific files
valuesContent, err := helm.GetChartFile("my-module", "values.yaml")
if err != nil {
    return err
}

deploymentTemplate, err := helm.GetChartFile("my-module", "templates/deployment.yaml")
if err != nil {
    return err
}
```

## Chart Directory Structure

Your final chart structure should look like:

```
pkg/helm/charts/my-module/
├── Chart.yaml              # Required: Chart metadata
├── values.yaml             # Recommended: Default values
├── templates/              # Required: At least one template
│   ├── deployment.yaml
│   ├── service.yaml
│   ├── configmap.yaml
│   └── _helpers.tpl       # Optional: Template helpers
└── README.md              # Optional: Chart documentation
```

## Best Practices

### Chart Naming
- Use lowercase with hyphens (e.g., `my-module`, not `MyModule`)
- Keep names concise and descriptive
- Ensure the name in `Chart.yaml` matches the directory name

### Versioning
- Follow Semantic Versioning (SemVer)
- Increment version when making changes
- Use `appVersion` for the application version

### Templates
- Use consistent labeling across resources
- Include `app`, `release`, and `app.kubernetes.io/*` labels
- Make resources configurable via values
- Use template helpers for repeated logic

### Values
- Provide sensible defaults
- Document all values with comments
- Group related values together
- Use nested structures for organization

### Testing
- Test chart discovery with unit tests
- Validate template rendering
- Test with different value configurations
- Ensure all required resources are created

## Troubleshooting

### Build Fails: "Chart.yaml missing required field"
Ensure your `Chart.yaml` includes `apiVersion`, `name`, and `version`.

### Build Fails: "chart has no templates"
Add at least one file to the `templates/` directory.

### Chart Not Found at Runtime
- Verify the chart name matches the directory name
- Check that `Chart.yaml` has the correct `name` field
- Rebuild the operator to embed the chart

### Invalid YAML Syntax
- Validate YAML syntax using a linter
- Check for proper indentation
- Ensure template syntax is correct

## Example Charts

See the example chart at `pkg/helm/charts/example-module/` for a complete reference implementation.

## Additional Resources

- [Helm Chart Documentation](https://helm.sh/docs/topics/charts/)
- [Helm Template Guide](https://helm.sh/docs/chart_template_guide/)
- [Go Template Documentation](https://pkg.go.dev/text/template)
- [Kubernetes API Reference](https://kubernetes.io/docs/reference/kubernetes-api/)

## Future Enhancements

Note: The current implementation focuses on embedding only. Future enhancements will include:
- Template rendering with custom values
- Chart dependency resolution
- Helm hooks support
- Chart testing framework integration

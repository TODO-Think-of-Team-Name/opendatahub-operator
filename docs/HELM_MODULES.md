# Adding Helm-based Modules to ODH Operator

This guide explains how to add new modules to the OpenDataHub operator using Helm charts.

## Overview

The ODH operator supports embedding Helm charts at build time, allowing modules to be packaged as standard Helm charts and embedded directly into the operator binary. This approach:

- Eliminates runtime network dependencies for fetching manifests
- Provides a standard, familiar format for packaging Kubernetes resources
- Enables version management through Chart.yaml
- Simplifies module development and testing

## Prerequisites

- Basic understanding of Helm charts
- Familiarity with Kubernetes manifests
- Knowledge of the ODH operator architecture

## Chart Structure

All Helm charts must be placed in the `charts/` directory at the root of the repository. Each chart follows the standard Helm chart structure:

```
charts/
└── your-module-name/
    ├── Chart.yaml          # Required: Chart metadata
    ├── values.yaml         # Optional: Default configuration values
    └── templates/          # Optional: Kubernetes manifest templates
        ├── deployment.yaml
        ├── service.yaml
        └── ...
```

## Step-by-Step Guide

### 1. Create Chart Directory

Create a new directory under `charts/` with your module name:

```bash
mkdir -p charts/your-module-name/templates
```

### 2. Create Chart.yaml

Create a `Chart.yaml` file with the required metadata:

```yaml
apiVersion: v2
name: your-module-name
description: A brief description of your module
type: application
version: 1.0.0
appVersion: "1.0"
keywords:
  - opendatahub
  - machine-learning
home: https://opendatahub.io
```

**Required fields:**
- `apiVersion`: Must be "v2" (Helm 3)
- `name`: Chart name (must match directory name)
- `version`: Chart version (semantic versioning)

**Optional but recommended fields:**
- `description`: Brief description of the module
- `type`: Chart type (usually "application")
- `appVersion`: Version of the application being deployed
- `keywords`: Tags for categorization
- `home`: Project homepage URL

### 3. Create values.yaml

Define default configuration values in `values.yaml`:

```yaml
# Enable/disable the module
enabled: true

# Deployment configuration
replicaCount: 1

# Container image configuration
image:
  repository: quay.io/opendatahub/your-module
  pullPolicy: IfNotPresent
  tag: "latest"

# Service configuration
service:
  type: ClusterIP
  port: 8080

# Resource limits and requests
resources:
  limits:
    cpu: 500m
    memory: 512Mi
  requests:
    cpu: 100m
    memory: 128Mi
```

### 4. Create Kubernetes Manifests

Add your Kubernetes manifests as templates in the `templates/` directory.

**Example Deployment** (`templates/deployment.yaml`):

```yaml
{{- if .Values.enabled }}
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ .Chart.Name }}
  labels:
    app: {{ .Chart.Name }}
    app.kubernetes.io/name: {{ .Chart.Name }}
    app.kubernetes.io/version: {{ .Chart.AppVersion }}
spec:
  replicas: {{ .Values.replicaCount }}
  selector:
    matchLabels:
      app: {{ .Chart.Name }}
  template:
    metadata:
      labels:
        app: {{ .Chart.Name }}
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
{{- end }}
```

**Example Service** (`templates/service.yaml`):

```yaml
{{- if .Values.enabled }}
apiVersion: v1
kind: Service
metadata:
  name: {{ .Chart.Name }}
  labels:
    app: {{ .Chart.Name }}
spec:
  type: {{ .Values.service.type }}
  ports:
  - port: {{ .Values.service.port }}
    targetPort: http
    protocol: TCP
    name: http
  selector:
    app: {{ .Chart.Name }}
{{- end }}
```

### 5. Validate Your Chart

Before committing, validate your chart structure:

1. Ensure `Chart.yaml` has all required fields
2. Verify YAML syntax is correct
3. Check that template variables reference values defined in `values.yaml`
4. Test template rendering locally (if Helm is installed):

```bash
helm template charts/your-module-name
```

### 6. Build and Test

The chart will be automatically discovered and embedded during the operator build:

```bash
make build
```

If there are any issues with your chart (missing required fields, invalid YAML, etc.), the build will fail with a clear error message.

## Best Practices

### Chart Naming

- Use lowercase with hyphens (kebab-case)
- Keep names concise but descriptive
- Match the directory name to the chart name

### Values Organization

- Group related values together
- Use nested structures for clarity
- Provide sensible defaults
- Document each value with comments

### Template Guidelines

- Use the `{{- if .Values.enabled }}` pattern to allow disabling modules
- Reference chart metadata using `.Chart.Name`, `.Chart.Version`, etc.
- Use `.Values` for all configurable parameters
- Add appropriate labels for resource management
- Follow Kubernetes best practices for resource definitions

### Version Management

- Follow semantic versioning (MAJOR.MINOR.PATCH)
- Increment PATCH for bug fixes
- Increment MINOR for new features
- Increment MAJOR for breaking changes
- Update `appVersion` when the underlying application version changes

## Chart Discovery Process

During the build process, the operator:

1. Scans the `charts/` directory for `Chart.yaml` files
2. Validates each chart's metadata
3. Loads all chart files (templates, values, etc.)
4. Embeds the charts into the operator binary
5. Makes charts available at runtime through the chart registry

## Runtime Access

Once embedded, charts can be accessed at runtime:

```go
// Get a chart from the registry
chart, err := helm.GetChartRegistry().Get("your-module-name")
if err != nil {
    return err
}

// Access chart metadata
metadata := chart.Metadata
log.Info("Chart info", "name", metadata.Name, "version", metadata.Version)

// Get chart files
values, err := chart.GetFile("values.yaml")
if err != nil {
    return err
}
```

## Troubleshooting

### Build Fails with "chart name is required"

Ensure your `Chart.yaml` includes the `name` field.

### Build Fails with "unsupported chart apiVersion"

Only Helm 3 charts are supported. Set `apiVersion: v2` in your `Chart.yaml`.

### Chart Not Found at Runtime

Verify:
- Chart directory is under `charts/`
- `Chart.yaml` exists and is valid
- Chart name in `Chart.yaml` matches the directory name
- Build completed successfully

### Invalid YAML Syntax

Use a YAML validator or linter to check your files:

```bash
yamllint charts/your-module-name/
```

## Examples

See the `charts/sample-module/` directory for a complete example of a Helm-based module.

## Limitations

Current implementation:

- ✅ Chart discovery and embedding
- ✅ Metadata validation
- ✅ Runtime chart access
- ⏳ Template rendering (planned for future release)
- ⏳ Values merging and overrides (planned for future release)
- ⏳ Chart dependencies (planned for future release)

## Next Steps

After adding your Helm chart:

1. Create or update the corresponding component controller
2. Implement reconciliation logic to deploy the chart
3. Add integration tests
4. Update documentation

## References

- [Helm Chart Documentation](https://helm.sh/docs/topics/charts/)
- [Helm Best Practices](https://helm.sh/docs/chart_best_practices/)
- [ODH Operator Architecture](DESIGN.md)
- [Component Integration Guide](COMPONENT_INTEGRATION.md)

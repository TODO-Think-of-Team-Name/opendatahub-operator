package helm

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// Chart represents a Helm chart with its metadata and contents.
type Chart struct {
	// Metadata contains the parsed Chart.yaml information
	Metadata ChartMetadata
	// Files contains all files in the chart (templates, values, etc.)
	Files map[string][]byte
}

// ChartMetadata represents the structure of a Chart.yaml file.
// This follows the Helm Chart.yaml specification.
type ChartMetadata struct {
	// APIVersion is the chart API version (required)
	APIVersion string `yaml:"apiVersion"`
	// Name is the name of the chart (required)
	Name string `yaml:"name"`
	// Version is a SemVer 2 version (required)
	Version string `yaml:"version"`
	// KubeVersion is a SemVer constraint specifying the version of Kubernetes required
	KubeVersion string `yaml:"kubeVersion,omitempty"`
	// Description is a single-sentence description of this project
	Description string `yaml:"description,omitempty"`
	// Type is the type of the chart (application or library)
	Type string `yaml:"type,omitempty"`
	// Keywords is a list of keywords about this project
	Keywords []string `yaml:"keywords,omitempty"`
	// Home is the URL of this project's home page
	Home string `yaml:"home,omitempty"`
	// Sources is a list of URLs to source code for this project
	Sources []string `yaml:"sources,omitempty"`
	// Dependencies is a list of dependencies for this chart
	Dependencies []ChartDependency `yaml:"dependencies,omitempty"`
	// Maintainers is a list of maintainers
	Maintainers []ChartMaintainer `yaml:"maintainers,omitempty"`
	// Icon is a URL to an SVG or PNG image to be used as an icon
	Icon string `yaml:"icon,omitempty"`
	// AppVersion is the version of the app that this contains
	AppVersion string `yaml:"appVersion,omitempty"`
	// Deprecated indicates whether this chart is deprecated
	Deprecated bool `yaml:"deprecated,omitempty"`
	// Annotations are additional mappings uninterpreted by Helm
	Annotations map[string]string `yaml:"annotations,omitempty"`
}

// ChartDependency represents a chart dependency.
type ChartDependency struct {
	Name       string `yaml:"name"`
	Version    string `yaml:"version"`
	Repository string `yaml:"repository,omitempty"`
	Condition  string `yaml:"condition,omitempty"`
	Tags       []string `yaml:"tags,omitempty"`
	Enabled    bool   `yaml:"enabled,omitempty"`
}

// ChartMaintainer represents a chart maintainer.
type ChartMaintainer struct {
	Name  string `yaml:"name,omitempty"`
	Email string `yaml:"email,omitempty"`
	URL   string `yaml:"url,omitempty"`
}

// ParseChartMetadata parses Chart.yaml content into ChartMetadata.
func ParseChartMetadata(data []byte) (*ChartMetadata, error) {
	var metadata ChartMetadata
	if err := yaml.Unmarshal(data, &metadata); err != nil {
		return nil, fmt.Errorf("failed to parse Chart.yaml: %w", err)
	}

	if err := validateChartMetadata(&metadata); err != nil {
		return nil, err
	}

	return &metadata, nil
}

// validateChartMetadata validates that required fields are present.
func validateChartMetadata(metadata *ChartMetadata) error {
	if metadata.APIVersion == "" {
		return fmt.Errorf("Chart.yaml missing required field: apiVersion")
	}
	if metadata.Name == "" {
		return fmt.Errorf("Chart.yaml missing required field: name")
	}
	if metadata.Version == "" {
		return fmt.Errorf("Chart.yaml missing required field: version")
	}

	// Validate API version is supported
	if metadata.APIVersion != "v2" && metadata.APIVersion != "v1" {
		return fmt.Errorf("unsupported Chart API version: %s (supported: v1, v2)", metadata.APIVersion)
	}

	return nil
}

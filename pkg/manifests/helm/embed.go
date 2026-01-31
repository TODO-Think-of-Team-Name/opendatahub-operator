package helm

import (
	"embed"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// chartsFS embeds all Helm charts from the charts directory at build time.
// The path is relative to the module root.
//
//go:embed ../../../charts/*
var chartsFS embed.FS

// Chart represents metadata from a Helm Chart.yaml file.
type Chart struct {
	APIVersion  string `yaml:"apiVersion"`
	Name        string `yaml:"name"`
	Version     string `yaml:"version"`
	Description string `yaml:"description,omitempty"`
	Type        string `yaml:"type,omitempty"`
	AppVersion  string `yaml:"appVersion,omitempty"`
}

// ChartRegistry provides access to embedded Helm charts.
type ChartRegistry struct {
	charts map[string]*EmbeddedChart
}

// EmbeddedChart represents a complete embedded Helm chart.
type EmbeddedChart struct {
	Metadata *Chart
	Files    map[string][]byte
}

var defaultRegistry *ChartRegistry

// init initializes the default chart registry at startup.
func init() {
	var err error
	defaultRegistry, err = NewChartRegistry()
	if err != nil {
		panic(fmt.Sprintf("failed to initialize chart registry: %v", err))
	}
}

// NewChartRegistry creates a new ChartRegistry by discovering and loading all embedded charts.
func NewChartRegistry() (*ChartRegistry, error) {
	registry := &ChartRegistry{
		charts: make(map[string]*EmbeddedChart),
	}

	if err := registry.discoverCharts(); err != nil {
		return nil, fmt.Errorf("failed to discover charts: %w", err)
	}

	return registry, nil
}

// discoverCharts walks the embedded filesystem to find and load all Helm charts.
func (r *ChartRegistry) discoverCharts() error {
	return fs.WalkDir(chartsFS, "charts", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Look for Chart.yaml files
		if !d.IsDir() && (d.Name() == "Chart.yaml" || d.Name() == "Chart.yml") {
			chartDir := filepath.Dir(path)
			if err := r.loadChart(chartDir); err != nil {
				return fmt.Errorf("failed to load chart from %s: %w", chartDir, err)
			}
		}

		return nil
	})
}

// loadChart loads a single Helm chart from the specified directory.
func (r *ChartRegistry) loadChart(chartDir string) error {
	// Read and parse Chart.yaml
	chartYAMLPath := filepath.Join(chartDir, "Chart.yaml")
	chartYAMLData, err := chartsFS.ReadFile(chartYAMLPath)
	if err != nil {
		// Try Chart.yml as fallback
		chartYAMLPath = filepath.Join(chartDir, "Chart.yml")
		chartYAMLData, err = chartsFS.ReadFile(chartYAMLPath)
		if err != nil {
			return fmt.Errorf("failed to read Chart.yaml: %w", err)
		}
	}

	var metadata Chart
	if err := yaml.Unmarshal(chartYAMLData, &metadata); err != nil {
		return fmt.Errorf("failed to parse Chart.yaml: %w", err)
	}

	// Validate required fields
	if metadata.Name == "" {
		return fmt.Errorf("chart name is required in Chart.yaml")
	}
	if metadata.Version == "" {
		return fmt.Errorf("chart version is required in Chart.yaml")
	}
	if metadata.APIVersion == "" {
		return fmt.Errorf("chart apiVersion is required in Chart.yaml")
	}

	// Load all files in the chart directory
	files := make(map[string][]byte)
	err = fs.WalkDir(chartsFS, chartDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			data, err := chartsFS.ReadFile(path)
			if err != nil {
				return fmt.Errorf("failed to read file %s: %w", path, err)
			}

			// Store file with relative path from chart directory
			relPath, err := filepath.Rel(chartDir, path)
			if err != nil {
				return fmt.Errorf("failed to get relative path for %s: %w", path, err)
			}

			files[relPath] = data
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to load chart files: %w", err)
	}

	embeddedChart := &EmbeddedChart{
		Metadata: &metadata,
		Files:    files,
	}

	r.charts[metadata.Name] = embeddedChart

	return nil
}

// GetChart retrieves an embedded chart by name.
func (r *ChartRegistry) GetChart(name string) (*EmbeddedChart, error) {
	chart, ok := r.charts[name]
	if !ok {
		return nil, fmt.Errorf("chart %q not found", name)
	}
	return chart, nil
}

// ListCharts returns a list of all available chart names.
func (r *ChartRegistry) ListCharts() []string {
	names := make([]string, 0, len(r.charts))
	for name := range r.charts {
		names = append(names, name)
	}
	return names
}

// GetChart retrieves an embedded chart by name from the default registry.
func GetChart(name string) (*EmbeddedChart, error) {
	return defaultRegistry.GetChart(name)
}

// ListCharts returns a list of all available chart names from the default registry.
func ListCharts() []string {
	return defaultRegistry.ListCharts()
}

// GetFile retrieves a specific file from the embedded chart.
func (c *EmbeddedChart) GetFile(path string) ([]byte, error) {
	// Normalize path separators
	path = filepath.ToSlash(path)

	data, ok := c.Files[path]
	if !ok {
		return nil, fmt.Errorf("file %q not found in chart", path)
	}
	return data, nil
}

// GetTemplates returns all template files from the chart.
func (c *EmbeddedChart) GetTemplates() map[string][]byte {
	templates := make(map[string][]byte)
	for path, data := range c.Files {
		if strings.HasPrefix(path, "templates/") {
			templates[path] = data
		}
	}
	return templates
}

// GetValues returns the values.yaml file content if it exists.
func (c *EmbeddedChart) GetValues() ([]byte, error) {
	if data, ok := c.Files["values.yaml"]; ok {
		return data, nil
	}
	if data, ok := c.Files["values.yml"]; ok {
		return data, nil
	}
	return nil, fmt.Errorf("values.yaml not found in chart")
}

/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package helm

import (
	"embed"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// ChartMetadata represents the metadata from a Helm Chart.yaml file
type ChartMetadata struct {
	APIVersion  string   `yaml:"apiVersion"`
	Name        string   `yaml:"name"`
	Version     string   `yaml:"version"`
	Description string   `yaml:"description,omitempty"`
	Type        string   `yaml:"type,omitempty"`
	Keywords    []string `yaml:"keywords,omitempty"`
	Home        string   `yaml:"home,omitempty"`
	Sources     []string `yaml:"sources,omitempty"`
	AppVersion  string   `yaml:"appVersion,omitempty"`
}

// Chart represents an embedded Helm chart with its metadata and files
type Chart struct {
	Metadata ChartMetadata
	Files    map[string][]byte
}

// Validate checks if the chart metadata is valid
func (c *ChartMetadata) Validate() error {
	if c.Name == "" {
		return fmt.Errorf("chart name is required")
	}
	if c.Version == "" {
		return fmt.Errorf("chart version is required")
	}
	if c.APIVersion == "" {
		return fmt.Errorf("chart apiVersion is required")
	}
	// Validate API version is v2 (Helm 3)
	if c.APIVersion != "v2" {
		return fmt.Errorf("unsupported chart apiVersion: %s (only v2 is supported)", c.APIVersion)
	}
	return nil
}

// DiscoverCharts discovers all Helm charts in the given embedded filesystem
// by looking for Chart.yaml files
func DiscoverCharts(embedFS embed.FS, rootDir string) (map[string]*Chart, error) {
	charts := make(map[string]*Chart)

	err := fs.WalkDir(embedFS, rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Look for Chart.yaml files
		if !d.IsDir() && d.Name() == "Chart.yaml" {
			chartDir := filepath.Dir(path)
			chart, err := loadChart(embedFS, chartDir)
			if err != nil {
				return fmt.Errorf("failed to load chart from %s: %w", chartDir, err)
			}

			if err := chart.Metadata.Validate(); err != nil {
				return fmt.Errorf("invalid chart metadata in %s: %w", path, err)
			}

			// Check for duplicate chart names
			if _, exists := charts[chart.Metadata.Name]; exists {
				return fmt.Errorf("duplicate chart name found: %s", chart.Metadata.Name)
			}

			charts[chart.Metadata.Name] = chart
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	if len(charts) == 0 {
		return nil, fmt.Errorf("no valid Helm charts found in %s", rootDir)
	}

	return charts, nil
}

// loadChart loads a Helm chart from the given directory in the embedded filesystem
func loadChart(embedFS embed.FS, chartDir string) (*Chart, error) {
	chart := &Chart{
		Files: make(map[string][]byte),
	}

	// Read Chart.yaml
	chartYamlPath := filepath.Join(chartDir, "Chart.yaml")
	chartYamlData, err := embedFS.ReadFile(chartYamlPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read Chart.yaml: %w", err)
	}

	if err := yaml.Unmarshal(chartYamlData, &chart.Metadata); err != nil {
		return nil, fmt.Errorf("failed to parse Chart.yaml: %w", err)
	}

	// Walk the chart directory and load all files
	err = fs.WalkDir(embedFS, chartDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		// Read file content
		content, err := embedFS.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", path, err)
		}

		// Store file with relative path from chart directory
		relPath, err := filepath.Rel(chartDir, path)
		if err != nil {
			return fmt.Errorf("failed to get relative path for %s: %w", path, err)
		}

		// Normalize path separators for consistency
		relPath = filepath.ToSlash(relPath)
		chart.Files[relPath] = content

		return nil
	})

	if err != nil {
		return nil, err
	}

	return chart, nil
}

// GetFile retrieves a file from the chart by its relative path
func (c *Chart) GetFile(path string) ([]byte, error) {
	// Normalize path separators
	path = filepath.ToSlash(path)

	content, exists := c.Files[path]
	if !exists {
		return nil, fmt.Errorf("file not found in chart: %s", path)
	}

	return content, nil
}

// ListFiles returns all file paths in the chart
func (c *Chart) ListFiles() []string {
	files := make([]string, 0, len(c.Files))
	for path := range c.Files {
		files = append(files, path)
	}
	return files
}

// HasTemplates checks if the chart has any template files
func (c *Chart) HasTemplates() bool {
	for path := range c.Files {
		if strings.HasPrefix(path, "templates/") {
			return true
		}
	}
	return false
}

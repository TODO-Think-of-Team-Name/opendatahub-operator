package helm

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

// DiscoverCharts discovers all Helm charts in the given filesystem.
// It looks for Chart.yaml files and loads all associated chart files.
func DiscoverCharts(fsys fs.FS) (map[string]*Chart, error) {
	charts := make(map[string]*Chart)
	chartDirs := make(map[string]bool)

	// First pass: find all Chart.yaml files
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip if not a file
		if d.IsDir() {
			return nil
		}

		// Check if this is a Chart.yaml file
		if d.Name() == "Chart.yaml" {
			chartDir := filepath.Dir(path)
			chartDirs[chartDir] = true
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to walk filesystem: %w", err)
	}

	// Second pass: load each chart
	for chartDir := range chartDirs {
		chart, err := loadChart(fsys, chartDir)
		if err != nil {
			return nil, fmt.Errorf("failed to load chart from %s: %w", chartDir, err)
		}
		charts[chart.Metadata.Name] = chart
	}

	return charts, nil
}

// loadChart loads a single chart from the given directory.
func loadChart(fsys fs.FS, chartDir string) (*Chart, error) {
	chart := &Chart{
		Files: make(map[string][]byte),
	}

	// Load all files in the chart directory
	err := fs.WalkDir(fsys, chartDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if d.IsDir() {
			return nil
		}

		// Read file content
		content, err := fs.ReadFile(fsys, path)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", path, err)
		}

		// Store file with relative path from chart directory
		relPath, err := filepath.Rel(chartDir, path)
		if err != nil {
			return fmt.Errorf("failed to get relative path for %s: %w", path, err)
		}

		// Normalize path separators to forward slashes
		relPath = filepath.ToSlash(relPath)
		chart.Files[relPath] = content

		// Parse Chart.yaml if this is the metadata file
		if d.Name() == "Chart.yaml" {
			metadata, err := ParseChartMetadata(content)
			if err != nil {
				return fmt.Errorf("invalid Chart.yaml in %s: %w", chartDir, err)
			}
			chart.Metadata = *metadata
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	// Validate that Chart.yaml was found
	if chart.Metadata.Name == "" {
		return nil, fmt.Errorf("no valid Chart.yaml found in %s", chartDir)
	}

	return chart, nil
}

// ValidateChartStructure validates that a chart has the expected structure.
func ValidateChartStructure(chart *Chart) error {
	// Check for Chart.yaml
	if _, ok := chart.Files["Chart.yaml"]; !ok {
		return fmt.Errorf("chart %s missing Chart.yaml", chart.Metadata.Name)
	}

	// Check for templates directory (at least one template file)
	hasTemplates := false
	for path := range chart.Files {
		if strings.HasPrefix(path, "templates/") {
			hasTemplates = true
			break
		}
	}

	if !hasTemplates {
		return fmt.Errorf("chart %s has no templates", chart.Metadata.Name)
	}

	return nil
}

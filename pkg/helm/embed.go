package helm

import (
	"embed"
	"fmt"
	"io/fs"
	"sync"
)

//go:embed charts/*
var chartsFS embed.FS

var (
	// embeddedCharts holds all discovered charts, indexed by name
	embeddedCharts map[string]*Chart
	// initOnce ensures charts are loaded only once
	initOnce sync.Once
	// initError stores any error that occurred during initialization
	initError error
)

// InitEmbeddedCharts initializes the embedded charts.
// This is called automatically on first access, but can be called explicitly
// to handle errors during initialization.
func InitEmbeddedCharts() error {
	initOnce.Do(func() {
		// Get the charts subdirectory from the embedded filesystem
		chartsSubFS, err := fs.Sub(chartsFS, "charts")
		if err != nil {
			initError = fmt.Errorf("failed to access charts directory: %w", err)
			return
		}

		// Discover all charts
		charts, err := DiscoverCharts(chartsSubFS)
		if err != nil {
			initError = fmt.Errorf("failed to discover charts: %w", err)
			return
		}

		// Validate each chart
		for name, chart := range charts {
			if err := ValidateChartStructure(chart); err != nil {
				initError = fmt.Errorf("chart %s failed validation: %w", name, err)
				return
			}
		}

		embeddedCharts = charts
	})

	return initError
}

// GetChart retrieves an embedded chart by name.
// Returns an error if the chart is not found or if initialization failed.
func GetChart(name string) (*Chart, error) {
	if err := InitEmbeddedCharts(); err != nil {
		return nil, err
	}

	chart, ok := embeddedCharts[name]
	if !ok {
		return nil, fmt.Errorf("chart %s not found", name)
	}

	return chart, nil
}

// ListCharts returns the names of all embedded charts.
func ListCharts() ([]string, error) {
	if err := InitEmbeddedCharts(); err != nil {
		return nil, err
	}

	names := make([]string, 0, len(embeddedCharts))
	for name := range embeddedCharts {
		names = append(names, name)
	}

	return names, nil
}

// GetChartFile retrieves a specific file from an embedded chart.
func GetChartFile(chartName, filePath string) ([]byte, error) {
	chart, err := GetChart(chartName)
	if err != nil {
		return nil, err
	}

	content, ok := chart.Files[filePath]
	if !ok {
		return nil, fmt.Errorf("file %s not found in chart %s", filePath, chartName)
	}

	return content, nil
}

// HasChart checks if a chart with the given name is embedded.
func HasChart(name string) bool {
	if err := InitEmbeddedCharts(); err != nil {
		return false
	}

	_, ok := embeddedCharts[name]
	return ok
}

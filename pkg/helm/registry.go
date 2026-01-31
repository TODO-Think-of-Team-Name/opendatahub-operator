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
	"fmt"
	"sync"
)

// Registry manages embedded Helm charts and provides runtime access
type Registry struct {
	charts map[string]*Chart
	mu     sync.RWMutex
}

// NewRegistry creates a new chart registry
func NewRegistry() *Registry {
	return &Registry{
		charts: make(map[string]*Chart),
	}
}

// Register adds a chart to the registry
func (r *Registry) Register(chart *Chart) error {
	if chart == nil {
		return fmt.Errorf("cannot register nil chart")
	}

	if err := chart.Metadata.Validate(); err != nil {
		return fmt.Errorf("invalid chart metadata: %w", err)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.charts[chart.Metadata.Name]; exists {
		return fmt.Errorf("chart already registered: %s", chart.Metadata.Name)
	}

	r.charts[chart.Metadata.Name] = chart
	return nil
}

// Get retrieves a chart by name
func (r *Registry) Get(name string) (*Chart, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	chart, exists := r.charts[name]
	if !exists {
		return nil, fmt.Errorf("chart not found: %s", name)
	}

	return chart, nil
}

// Has checks if a chart exists in the registry
func (r *Registry) Has(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.charts[name]
	return exists
}

// List returns all registered chart names
func (r *Registry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.charts))
	for name := range r.charts {
		names = append(names, name)
	}
	return names
}

// Count returns the number of registered charts
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.charts)
}

// GetMetadata retrieves only the metadata for a chart
func (r *Registry) GetMetadata(name string) (*ChartMetadata, error) {
	chart, err := r.Get(name)
	if err != nil {
		return nil, err
	}

	return &chart.Metadata, nil
}

// RegisterAll registers multiple charts at once
func (r *Registry) RegisterAll(charts map[string]*Chart) error {
	for _, chart := range charts {
		if err := r.Register(chart); err != nil {
			return err
		}
	}
	return nil
}

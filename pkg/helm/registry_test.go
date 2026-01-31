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
	"testing"
)

func TestNewRegistry(t *testing.T) {
	registry := NewRegistry()
	if registry == nil {
		t.Fatal("expected non-nil registry")
	}

	if registry.Count() != 0 {
		t.Errorf("expected empty registry, got %d charts", registry.Count())
	}
}

func TestRegistryRegister(t *testing.T) {
	registry := NewRegistry()

	chart := &Chart{
		Metadata: ChartMetadata{
			APIVersion: "v2",
			Name:       "test-chart",
			Version:    "1.0.0",
		},
		Files: make(map[string][]byte),
	}

	err := registry.Register(chart)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if registry.Count() != 1 {
		t.Errorf("expected 1 chart, got %d", registry.Count())
	}
}

func TestRegistryRegisterNil(t *testing.T) {
	registry := NewRegistry()

	err := registry.Register(nil)
	if err == nil {
		t.Error("expected error when registering nil chart")
	}
}

func TestRegistryRegisterDuplicate(t *testing.T) {
	registry := NewRegistry()

	chart := &Chart{
		Metadata: ChartMetadata{
			APIVersion: "v2",
			Name:       "test-chart",
			Version:    "1.0.0",
		},
		Files: make(map[string][]byte),
	}

	err := registry.Register(chart)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Try to register again
	err = registry.Register(chart)
	if err == nil {
		t.Error("expected error when registering duplicate chart")
	}
}

func TestRegistryRegisterInvalid(t *testing.T) {
	registry := NewRegistry()

	chart := &Chart{
		Metadata: ChartMetadata{
			// Missing required fields
			APIVersion: "v2",
		},
		Files: make(map[string][]byte),
	}

	err := registry.Register(chart)
	if err == nil {
		t.Error("expected error when registering invalid chart")
	}
}

func TestRegistryGet(t *testing.T) {
	registry := NewRegistry()

	chart := &Chart{
		Metadata: ChartMetadata{
			APIVersion: "v2",
			Name:       "test-chart",
			Version:    "1.0.0",
		},
		Files: make(map[string][]byte),
	}

	err := registry.Register(chart)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	retrieved, err := registry.Get("test-chart")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if retrieved.Metadata.Name != "test-chart" {
		t.Errorf("expected chart name 'test-chart', got '%s'", retrieved.Metadata.Name)
	}
}

func TestRegistryGetNotFound(t *testing.T) {
	registry := NewRegistry()

	_, err := registry.Get("nonexistent")
	if err == nil {
		t.Error("expected error when getting nonexistent chart")
	}
}

func TestRegistryHas(t *testing.T) {
	registry := NewRegistry()

	chart := &Chart{
		Metadata: ChartMetadata{
			APIVersion: "v2",
			Name:       "test-chart",
			Version:    "1.0.0",
		},
		Files: make(map[string][]byte),
	}

	err := registry.Register(chart)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !registry.Has("test-chart") {
		t.Error("expected chart to exist")
	}

	if registry.Has("nonexistent") {
		t.Error("expected chart to not exist")
	}
}

func TestRegistryList(t *testing.T) {
	registry := NewRegistry()

	charts := []*Chart{
		{
			Metadata: ChartMetadata{
				APIVersion: "v2",
				Name:       "chart1",
				Version:    "1.0.0",
			},
			Files: make(map[string][]byte),
		},
		{
			Metadata: ChartMetadata{
				APIVersion: "v2",
				Name:       "chart2",
				Version:    "1.0.0",
			},
			Files: make(map[string][]byte),
		},
	}

	for _, chart := range charts {
		err := registry.Register(chart)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	names := registry.List()
	if len(names) != 2 {
		t.Errorf("expected 2 chart names, got %d", len(names))
	}
}

func TestRegistryGetMetadata(t *testing.T) {
	registry := NewRegistry()

	chart := &Chart{
		Metadata: ChartMetadata{
			APIVersion:  "v2",
			Name:        "test-chart",
			Version:     "1.0.0",
			Description: "Test description",
		},
		Files: make(map[string][]byte),
	}

	err := registry.Register(chart)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	metadata, err := registry.GetMetadata("test-chart")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if metadata.Name != "test-chart" {
		t.Errorf("expected name 'test-chart', got '%s'", metadata.Name)
	}

	if metadata.Description != "Test description" {
		t.Errorf("expected description 'Test description', got '%s'", metadata.Description)
	}
}

func TestRegistryRegisterAll(t *testing.T) {
	registry := NewRegistry()

	charts := map[string]*Chart{
		"chart1": {
			Metadata: ChartMetadata{
				APIVersion: "v2",
				Name:       "chart1",
				Version:    "1.0.0",
			},
			Files: make(map[string][]byte),
		},
		"chart2": {
			Metadata: ChartMetadata{
				APIVersion: "v2",
				Name:       "chart2",
				Version:    "1.0.0",
			},
			Files: make(map[string][]byte),
		},
	}

	err := registry.RegisterAll(charts)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if registry.Count() != 2 {
		t.Errorf("expected 2 charts, got %d", registry.Count())
	}
}

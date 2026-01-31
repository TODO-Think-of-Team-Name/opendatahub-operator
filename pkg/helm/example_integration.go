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

// This file provides an example of how to integrate Helm chart embedding
// into the operator. This is for documentation purposes only.

/*
Example integration in cmd/main.go:

import (
	"embed"
	"github.com/opendatahub-io/opendatahub-operator/v2/pkg/helm"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

//go:embed charts
var chartsFS embed.FS

var (
	chartRegistry *helm.Registry
	setupLog      = logf.Log.WithName("setup")
)

func init() {
	// Initialize the chart registry during operator startup
	if err := initializeChartRegistry(); err != nil {
		setupLog.Error(err, "failed to initialize chart registry")
		os.Exit(1)
	}
}

func initializeChartRegistry() error {
	// Discover all charts in the embedded filesystem
	charts, err := helm.DiscoverCharts(chartsFS, "charts")
	if err != nil {
		return fmt.Errorf("failed to discover charts: %w", err)
	}

	setupLog.Info("discovered charts", "count", len(charts))

	// Create registry and register all charts
	chartRegistry = helm.NewRegistry()
	if err := chartRegistry.RegisterAll(charts); err != nil {
		return fmt.Errorf("failed to register charts: %w", err)
	}

	// Log registered charts
	for _, name := range chartRegistry.List() {
		metadata, _ := chartRegistry.GetMetadata(name)
		setupLog.Info("registered chart",
			"name", metadata.Name,
			"version", metadata.Version,
			"description", metadata.Description)
	}

	return nil
}

// GetChartRegistry returns the global chart registry
func GetChartRegistry() *helm.Registry {
	return chartRegistry
}

Example usage in a controller:

func (r *MyReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := r.Log.WithValues("myresource", req.NamespacedName)

	// Get the chart from the registry
	chart, err := helm.GetChartRegistry().Get("sample-module")
	if err != nil {
		log.Error(err, "failed to get chart")
		return ctrl.Result{}, err
	}

	// Access chart files
	values, err := chart.GetFile("values.yaml")
	if err != nil {
		log.Error(err, "failed to get values.yaml")
		return ctrl.Result{}, err
	}

	// Use the chart data for deployment
	// (Template rendering will be implemented in follow-up stories)

	return ctrl.Result{}, nil
}
*/

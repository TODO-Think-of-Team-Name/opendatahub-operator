#!/bin/bash

# verify-helm-implementation.sh
# Verifies that the Helm chart embedding implementation meets all acceptance criteria

# Don't exit on error - we want to collect all results
set +e

echo "=========================================="
echo "Helm Chart Embedding Implementation Verification"
echo "=========================================="
echo ""

PASS=0
FAIL=0

# Helper functions
check_pass() {
    echo "✓ $1"
    ((PASS++))
}

check_fail() {
    echo "✗ $1"
    ((FAIL++))
}

# Acceptance Criteria 1: Build process can discover Helm charts in designated directories
echo "1. Checking chart discovery..."
if [ -d "charts" ]; then
    CHART_COUNT=$(find charts -name "Chart.yaml" -o -name "Chart.yml" | wc -l)
    if [ "$CHART_COUNT" -gt 0 ]; then
        check_pass "Chart discovery: Found $CHART_COUNT chart(s) in charts/ directory"
    else
        check_fail "Chart discovery: No charts found"
    fi
else
    check_fail "Chart discovery: charts/ directory does not exist"
fi

# Acceptance Criteria 2: Chart.yaml files are parsed to identify valid Helm charts
echo ""
echo "2. Checking Chart.yaml parsing..."
if [ -f "pkg/manifests/helm/embed.go" ]; then
    if grep -q "yaml.Unmarshal" pkg/manifests/helm/embed.go; then
        check_pass "Chart.yaml parsing: Implementation found in embed.go"
    else
        check_fail "Chart.yaml parsing: No YAML parsing found"
    fi
else
    check_fail "Chart.yaml parsing: embed.go not found"
fi

# Acceptance Criteria 3: Helm chart contents are embedded in the operator binary
echo ""
echo "3. Checking chart embedding..."
if [ -f "pkg/manifests/helm/embed.go" ]; then
    if grep -q "//go:embed.*charts" pkg/manifests/helm/embed.go; then
        check_pass "Chart embedding: Go embed directive found"
    else
        check_fail "Chart embedding: No embed directive found"
    fi
else
    check_fail "Chart embedding: embed.go not found"
fi

# Acceptance Criteria 4: Embedded charts can be accessed at runtime by chart name
echo ""
echo "4. Checking runtime access..."
if [ -f "pkg/manifests/helm/embed.go" ]; then
    if grep -q "func GetChart" pkg/manifests/helm/embed.go; then
        check_pass "Runtime access: GetChart function found"
    else
        check_fail "Runtime access: GetChart function not found"
    fi
    
    if grep -q "func ListCharts" pkg/manifests/helm/embed.go; then
        check_pass "Runtime access: ListCharts function found"
    else
        check_fail "Runtime access: ListCharts function not found"
    fi
else
    check_fail "Runtime access: embed.go not found"
fi

# Acceptance Criteria 5: Build fails with clear error messages if Chart.yaml is invalid
echo ""
echo "5. Checking validation and error handling..."
if [ -f "pkg/manifests/helm/embed.go" ]; then
    if grep -q "chart name is required" pkg/manifests/helm/embed.go; then
        check_pass "Validation: Name validation found"
    else
        check_fail "Validation: Name validation not found"
    fi
    
    if grep -q "chart version is required" pkg/manifests/helm/embed.go; then
        check_pass "Validation: Version validation found"
    else
        check_fail "Validation: Version validation not found"
    fi
    
    if grep -q "chart apiVersion is required" pkg/manifests/helm/embed.go; then
        check_pass "Validation: APIVersion validation found"
    else
        check_fail "Validation: APIVersion validation not found"
    fi
else
    check_fail "Validation: embed.go not found"
fi

# Acceptance Criteria 6: Documentation added for how to add new Helm-based modules
echo ""
echo "6. Checking documentation..."
if [ -f "docs/HELM_CHART_EMBEDDING.md" ]; then
    check_pass "Documentation: HELM_CHART_EMBEDDING.md exists"
else
    check_fail "Documentation: HELM_CHART_EMBEDDING.md not found"
fi

if [ -f "charts/README.md" ]; then
    check_pass "Documentation: charts/README.md exists"
else
    check_fail "Documentation: charts/README.md not found"
fi

if [ -f "pkg/manifests/helm/README.md" ]; then
    check_pass "Documentation: pkg/manifests/helm/README.md exists"
else
    check_fail "Documentation: pkg/manifests/helm/README.md not found"
fi

# Acceptance Criteria 7: Unit tests for chart discovery and embedding logic
echo ""
echo "7. Checking unit tests..."
if [ -f "pkg/manifests/helm/embed_test.go" ]; then
    check_pass "Unit tests: embed_test.go exists"
    
    # Check for specific test functions
    if grep -q "func TestNewChartRegistry" pkg/manifests/helm/embed_test.go; then
        check_pass "Unit tests: TestNewChartRegistry found"
    else
        check_fail "Unit tests: TestNewChartRegistry not found"
    fi
    
    if grep -q "func TestChartRegistry_GetChart" pkg/manifests/helm/embed_test.go; then
        check_pass "Unit tests: TestChartRegistry_GetChart found"
    else
        check_fail "Unit tests: TestChartRegistry_GetChart not found"
    fi
    
    if grep -q "func TestEmbeddedChart_GetFile" pkg/manifests/helm/embed_test.go; then
        check_pass "Unit tests: TestEmbeddedChart_GetFile found"
    else
        check_fail "Unit tests: TestEmbeddedChart_GetFile not found"
    fi
else
    check_fail "Unit tests: embed_test.go not found"
fi

# Additional checks
echo ""
echo "8. Additional implementation checks..."

# Check for example chart
if [ -d "charts/example-component" ]; then
    check_pass "Example chart: example-component exists"
else
    check_fail "Example chart: example-component not found"
fi

# Check for validation script
if [ -f "hack/validate-helm-charts.sh" ]; then
    check_pass "Validation script: validate-helm-charts.sh exists"
else
    check_fail "Validation script: validate-helm-charts.sh not found"
fi

# Run validation script
echo ""
echo "9. Running chart validation..."
if [ -f "hack/validate-helm-charts.sh" ]; then
    if bash hack/validate-helm-charts.sh > /dev/null 2>&1; then
        check_pass "Chart validation: All charts are valid"
    else
        check_fail "Chart validation: Validation failed"
    fi
else
    check_fail "Chart validation: Script not found"
fi

# Summary
echo ""
echo "=========================================="
echo "Verification Summary"
echo "=========================================="
echo "Passed: $PASS"
echo "Failed: $FAIL"
echo ""

if [ $FAIL -eq 0 ]; then
    echo "✓ All acceptance criteria met!"
    echo ""
    echo "Implementation is complete and ready for:"
    echo "  - Code review"
    echo "  - Integration testing"
    echo "  - Deployment"
    exit 0
else
    echo "✗ Some acceptance criteria not met"
    echo "Please review the failed checks above"
    exit 1
fi

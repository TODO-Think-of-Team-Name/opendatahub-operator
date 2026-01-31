#!/bin/bash

# validate-helm-charts.sh
# Validates Helm charts in the charts/ directory before build

set -e

CHARTS_DIR="charts"
EXIT_CODE=0

echo "Validating Helm charts in ${CHARTS_DIR}/"

if [ ! -d "${CHARTS_DIR}" ]; then
    echo "Error: ${CHARTS_DIR} directory does not exist"
    exit 1
fi

# Find all Chart.yaml files
CHART_FILES=$(find "${CHARTS_DIR}" -name "Chart.yaml" -o -name "Chart.yml")

if [ -z "${CHART_FILES}" ]; then
    echo "Warning: No Chart.yaml files found in ${CHARTS_DIR}/"
    echo "This is acceptable if no Helm charts are being used yet."
    exit 0
fi

# Validate each chart
for CHART_FILE in ${CHART_FILES}; do
    CHART_DIR=$(dirname "${CHART_FILE}")
    CHART_NAME=$(basename "${CHART_DIR}")
    
    echo ""
    echo "Validating chart: ${CHART_NAME}"
    echo "  Location: ${CHART_DIR}"
    
    # Check if Chart.yaml is valid YAML
    if ! python3 -c "import yaml; yaml.safe_load(open('${CHART_FILE}'))" 2>/dev/null; then
        echo "  ✗ Error: ${CHART_FILE} is not valid YAML"
        EXIT_CODE=1
        continue
    fi
    
    # Check required fields
    API_VERSION=$(python3 -c "import yaml; print(yaml.safe_load(open('${CHART_FILE}')).get('apiVersion', ''))" 2>/dev/null)
    NAME=$(python3 -c "import yaml; print(yaml.safe_load(open('${CHART_FILE}')).get('name', ''))" 2>/dev/null)
    VERSION=$(python3 -c "import yaml; print(yaml.safe_load(open('${CHART_FILE}')).get('version', ''))" 2>/dev/null)
    
    if [ -z "${API_VERSION}" ]; then
        echo "  ✗ Error: apiVersion is required in ${CHART_FILE}"
        EXIT_CODE=1
    else
        echo "  ✓ apiVersion: ${API_VERSION}"
    fi
    
    if [ -z "${NAME}" ]; then
        echo "  ✗ Error: name is required in ${CHART_FILE}"
        EXIT_CODE=1
    else
        echo "  ✓ name: ${NAME}"
    fi
    
    if [ -z "${VERSION}" ]; then
        echo "  ✗ Error: version is required in ${CHART_FILE}"
        EXIT_CODE=1
    else
        echo "  ✓ version: ${VERSION}"
    fi
    
    # Check for templates directory
    if [ -d "${CHART_DIR}/templates" ]; then
        TEMPLATE_COUNT=$(find "${CHART_DIR}/templates" -type f -name "*.yaml" -o -name "*.yml" | wc -l)
        echo "  ✓ templates directory exists (${TEMPLATE_COUNT} template files)"
    else
        echo "  ⚠ Warning: templates directory not found (chart may be empty)"
    fi
    
    # Check for values.yaml
    if [ -f "${CHART_DIR}/values.yaml" ] || [ -f "${CHART_DIR}/values.yml" ]; then
        echo "  ✓ values.yaml exists"
    else
        echo "  ⚠ Warning: values.yaml not found"
    fi
done

echo ""
if [ ${EXIT_CODE} -eq 0 ]; then
    echo "✓ All Helm charts are valid"
else
    echo "✗ Helm chart validation failed"
fi

exit ${EXIT_CODE}

#!/usr/bin/env bash
set -euo pipefail

if [[ "${1:-}" == "--help" ]]; then
  cat <<'EOF'
Run pretty integration tests from the host machine.

Usage:
  ./scripts/test-integration.sh

Environment:
  INTEGRATION_REPORT_HTML  Output HTML report path

Examples:
  ./scripts/test-integration.sh
  INTEGRATION_REPORT_HTML=tmp/test-reports/integration-custom.html ./scripts/test-integration.sh
EOF
  exit 0
fi

if [[ -f "/.dockerenv" ]]; then
  echo "Integration tests need access to the host Docker daemon." >&2
  echo "Run this command from your host shell instead:" >&2
  echo "  ./scripts/test-integration.sh" >&2
  exit 1
fi

report_html="${INTEGRATION_REPORT_HTML:-tmp/test-reports/integration-latest.html}"

./scripts/test-pretty.sh \
  --report-html "$report_html" \
  -tags=integration \
  ./internal/data_access \
  -count=1

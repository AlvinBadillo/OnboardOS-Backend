#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'EOF'
Organized test entrypoint for the backend.

Usage:
  ./scripts/test-suite.sh [unit|integration|perf|perf-integration|all]

Examples:
  ./scripts/test-suite.sh unit
  ./scripts/test-suite.sh integration
  ./scripts/test-suite.sh perf
  ./scripts/test-suite.sh perf-integration
  ./scripts/test-suite.sh all
EOF
}

mode="${1:-all}"

case "$mode" in
  -h|--help)
    usage
    exit 0
    ;;
  unit)
    echo "==> Unit tests"
    ./scripts/test-pretty.sh --report-html tmp/test-reports/unit-latest.html ./... -count=1
    ;;
  integration)
    echo "==> Integration tests"
    ./scripts/test-integration.sh
    ;;
  perf)
    echo "==> Performance benchmarks"
    ./scripts/perf-test.sh
    ;;
  perf-integration)
    echo "==> Integration performance benchmarks"
    ./scripts/perf-integration.sh
    ;;
  all)
    echo "==> Unit tests"
    ./scripts/test-pretty.sh --report-html tmp/test-reports/unit-latest.html ./... -count=1
    echo
    echo "==> Integration tests"
    ./scripts/test-integration.sh
    echo
    echo "==> Performance benchmarks"
    ./scripts/perf-test.sh
    echo
    echo "==> Integration performance benchmarks"
    ./scripts/perf-integration.sh
    ;;
  *)
    echo "unknown mode: $mode" >&2
    echo >&2
    usage >&2
    exit 1
    ;;
esac

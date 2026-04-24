#!/usr/bin/env bash
set -euo pipefail

report_html="${PERF_INTEGRATION_REPORT_HTML:-tmp/test-reports/perf-integration-latest.html}"

while [[ $# -gt 0 ]]; do
  case "${1}" in
    --help)
      cat <<'EOF'
Run organized DB-backed integration performance benchmarks from the host machine.

Usage:
  ./scripts/perf-integration.sh [--report-html <path>] [additional go test args...]

Environment:
  PERF_INTEGRATION_COUNT      Number of benchmark passes (default: 1)
  PERF_INTEGRATION_BENCHTIME  Go benchmark time per pass (default: 1x)
  PERF_INTEGRATION_REPORT_HTML Output HTML report path (default: tmp/test-reports/perf-integration-latest.html)

Examples:
  ./scripts/perf-integration.sh
  PERF_INTEGRATION_COUNT=3 PERF_INTEGRATION_BENCHTIME=2x ./scripts/perf-integration.sh
EOF
      exit 0
      ;;
    --report-html)
      if [[ $# -lt 2 ]]; then
        echo "--report-html requires a file path" >&2
        exit 1
      fi
      report_html="$2"
      shift 2
      ;;
    *)
      break
      ;;
  esac
done

if [[ -f "/.dockerenv" ]]; then
  echo "Integration performance benchmarks need access to the host Docker daemon." >&2
  echo "Run this command from your host shell instead:" >&2
  echo "  ./scripts/perf-integration.sh" >&2
  exit 1
fi

count="${PERF_INTEGRATION_COUNT:-1}"
benchtime="${PERF_INTEGRATION_BENCHTIME:-1x}"
cache_dir="${GOCACHE:-/tmp/onboarding-go-cache}"
raw_output_file="$(mktemp /tmp/onboarding-perf-integration-output.XXXXXX)"

mkdir -p "$cache_dir"
mkdir -p "$(dirname "$report_html")"

set +e
GOCACHE="$cache_dir" go test -tags=integration ./internal/data_access \
  -run '^$' \
  -bench '^BenchmarkIntegrationStorePerformance$' \
  -benchmem \
  -count "$count" \
  -benchtime "$benchtime" \
  "$@" | tee "$raw_output_file" | awk '
BEGIN {
  total=0
  print "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
  print "⚡ Integration Performance Benchmarks"
  print "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
}

/^BenchmarkIntegrationStorePerformance\// {
  name=$1
  sub(/^BenchmarkIntegrationStorePerformance\//, "", name)
  sub(/-[0-9]+$/, "", name)

  ns=$3 + 0
  ms=ns / 1000000
  allocs=$7 + 0
  bytes=$5 + 0

  printf "• %-36s %9.3f ms/op   %8.0f B/op   %5.0f allocs/op\n", name, ms, bytes, allocs
  total++
  next
}

/^ok[[:space:]]+/ {
  print ""
  print $0
  next
}

/^FAIL/ || /^panic:/ || /^--- FAIL:/ {
  print $0 > "/dev/stderr"
}

END {
  print ""
  print "Benchmarks reported: " total
  print "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
  if (total == 0) {
    exit 1
  }
}
'
statuses=("${PIPESTATUS[@]}")
test_status=${statuses[0]:-1}
tee_status=${statuses[1]:-1}
awk_status=${statuses[2]:-1}
set -e

./scripts/render-perf-report.sh "$raw_output_file" "$report_html"
./scripts/render-reports-index.sh "$(dirname "$report_html")"
echo "HTML report: $report_html"
rm -f "$raw_output_file"

if [[ $test_status -ne 0 ]]; then
  exit "$test_status"
fi

if [[ $tee_status -ne 0 ]]; then
  exit "$tee_status"
fi

exit "$awk_status"

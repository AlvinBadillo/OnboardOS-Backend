#!/usr/bin/env bash
set -euo pipefail

report_html="${PERF_REPORT_HTML:-tmp/test-reports/perf-latest.html}"

while [[ $# -gt 0 ]]; do
  case "${1}" in
    --help)
      cat <<'EOF'
Run organized API response-time benchmarks.

Usage:
  ./scripts/perf-test.sh [--report-html <path>] [additional go test args...]

Environment:
  PERF_COUNT     Number of benchmark passes (default: 3)
  PERF_BENCHTIME Go benchmark time per pass (default: 1s)
  PERF_REPORT_HTML Output HTML report path (default: tmp/test-reports/perf-latest.html)

Examples:
  ./scripts/perf-test.sh
  ./scripts/perf-test.sh --report-html tmp/test-reports/perf-custom.html
  PERF_COUNT=5 PERF_BENCHTIME=2s ./scripts/perf-test.sh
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

count="${PERF_COUNT:-3}"
benchtime="${PERF_BENCHTIME:-1s}"
cache_dir="${GOCACHE:-/tmp/onboarding-go-cache}"
raw_output_file="$(mktemp /tmp/onboarding-perf-output.XXXXXX)"

mkdir -p "$cache_dir"
mkdir -p "$(dirname "$report_html")"

set +e
GOCACHE="$cache_dir" go test ./internal/handlers \
  -run '^$' \
  -bench '^BenchmarkAPIResponseTimes$' \
  -benchmem \
  -count "$count" \
  -benchtime "$benchtime" \
  "$@" | tee "$raw_output_file" | awk '
BEGIN {
  total=0
  print "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
  print "⚡ API Performance Benchmarks"
  print "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
}

/^BenchmarkAPIResponseTimes\// {
  name=$1
  sub(/^BenchmarkAPIResponseTimes\//, "", name)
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

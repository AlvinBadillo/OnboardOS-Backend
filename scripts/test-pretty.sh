#!/usr/bin/env bash
set -euo pipefail

report_html=""

while [[ $# -gt 0 ]]; do
  case "${1}" in
    --help)
      cat <<'EOF'
Pretty Go test runner (emoji output)

Usage:
  ./scripts/test-pretty.sh [--report-html <path>] [go test args...]

Examples:
  ./scripts/test-pretty.sh ./... -count=1
  ./scripts/test-pretty.sh --report-html tmp/test-reports/unit-latest.html ./... -count=1
  ./scripts/test-pretty.sh -tags=integration ./internal/data_access -count=1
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

if [[ $# -eq 0 ]]; then
  set -- ./... -count=1
fi

json_file="$(mktemp /tmp/onboarding-test-json.XXXXXX)"
cache_dir="${GOCACHE:-/tmp/onboarding-go-cache}"

mkdir -p "$cache_dir"

set +e
GOCACHE="$cache_dir" go test -json "$@" | tee "$json_file" | awk '
BEGIN {
  run_count=0
  pass_count=0
  fail_count=0
  skip_count=0
  pkg_pass_count=0
  pkg_fail_count=0
  infra_fail_count=0
}

function action_icon(action) {
  if (action == "run")  return "🟡"
  if (action == "pass") return "✅"
  if (action == "fail") return "❌"
  if (action == "skip") return "⏭️"
  return "•"
}

function decode_output(s) {
  gsub(/\\\\n/, "\n", s)
  gsub(/\\\\t/, "\t", s)
  gsub(/\\"/, "\"", s)
  gsub(/\\\\r/, "", s)
  return s
}

{
  action=""
  pkg=""
  test=""
  out=""

  if (match($0, /"Action":"[^"]+"/)) {
    action = substr($0, RSTART + 10, RLENGTH - 11)
  } else {
    next
  }

  if (match($0, /"Package":"[^"]+"/)) {
    pkg = substr($0, RSTART + 11, RLENGTH - 12)
  }
  if (match($0, /"Test":"[^"]+"/)) {
    test = substr($0, RSTART + 8, RLENGTH - 9)
  }
  if (match($0, /"Output":"([^"\\]|\\.)*"/)) {
    out = substr($0, RSTART + 10, RLENGTH - 11)
    out = decode_output(out)
  }

  if (action == "run" && test != "") {
    run_count++
    print action_icon(action) " RUN  " test " [" pkg "]"
  } else if (action == "pass" && test != "") {
    pass_count++
    print action_icon(action) " PASS " test
  } else if (action == "fail" && test != "") {
    fail_count++
    print action_icon(action) " FAIL " test
  } else if (action == "skip" && test != "") {
    skip_count++
    print action_icon(action) " SKIP " test
  } else if (action == "pass" && test == "" && pkg != "") {
    pkg_pass_count++
    print "📦 PASS " pkg
  } else if (action == "fail" && test == "" && pkg != "") {
    pkg_fail_count++
    print "📦 FAIL " pkg
    if (fail_count == 0) {
      infra_fail_count++
    }
  } else if (action == "output" && out != "") {
    # Show meaningful package output so infra/build/testcontainer failures are visible.
    if (out ~ /(FAIL|panic:|Error:|error:|cannot connect|permission denied|timeout|build failed|no such host|rootless Docker not found)/) {
      gsub(/\n+$/, "", out)
      if (out != "") print "   ↳ " out
    }
  }
}

END {
  print ""
  print "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
  print "🧪 Test Summary"
  print "🟡 Run:  " run_count
  print "✅ Pass: " pass_count
  print "❌ Fail: " fail_count
  print "⏭️ Skip: " skip_count
  print "📦 Package pass: " pkg_pass_count
  print "📦 Package fail: " pkg_fail_count
  if (infra_fail_count > 0 && fail_count == 0) {
    print "⚠️  Infra/build failures detected before tests started: " infra_fail_count
  }
  print "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
}
'
statuses=("${PIPESTATUS[@]}")
test_status=${statuses[0]:-1}
tee_status=${statuses[1]:-1}
awk_status=${statuses[2]:-1}
set -e

if [[ -n "$report_html" ]]; then
  mkdir -p "$(dirname "$report_html")"
  ./scripts/render-test-report.sh "$json_file" "$report_html"
  ./scripts/render-reports-index.sh "$(dirname "$report_html")"
  echo "HTML report: $report_html"
fi

rm -f "$json_file"

if [[ $test_status -ne 0 ]]; then
  exit "$test_status"
fi

if [[ $tee_status -ne 0 ]]; then
  exit "$tee_status"
fi

exit "$awk_status"

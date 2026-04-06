#!/usr/bin/env bash
set -euo pipefail

if [[ "${1:-}" == "--help" ]]; then
  cat <<'EOF'
Pretty Go test runner (emoji output)

Usage:
  ./scripts/test-pretty.sh [go test args...]

Examples:
  ./scripts/test-pretty.sh ./... -count=1
  ./scripts/test-pretty.sh -tags=integration ./internal/data_access -count=1
EOF
  exit 0
fi

if [[ $# -eq 0 ]]; then
  set -- ./... -count=1
fi

go test -json "$@" | awk '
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
    if (out ~ /(FAIL|panic:|Error:|error:|cannot connect|permission denied|timeout|build failed|no such host)/) {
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

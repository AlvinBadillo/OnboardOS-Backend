#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "Usage: ./scripts/render-test-report.sh <go-test-json-file> <output-html>" >&2
  exit 1
fi

input_json="$1"
output_html="$2"
generated_at="$(date '+%Y-%m-%d %H:%M:%S %Z')"

awk -v generated_at="$generated_at" '
function extract_field(line, field,    pattern) {
  pattern = "\"" field "\":\"([^\"\\\\]|\\\\.)*\""
  if (match(line, pattern)) {
    return substr(line, RSTART + length(field) + 4, RLENGTH - length(field) - 5)
  }
  return ""
}

function extract_elapsed(line,    value) {
  if (match(line, /"Elapsed":[0-9.]+/)) {
    value = substr(line, RSTART + 10, RLENGTH - 10)
    return value + 0
  }
  return -1
}

function decode_output(s) {
  gsub(/\\\\n/, "\n", s)
  gsub(/\\\\t/, "\t", s)
  gsub(/\\"/, "\"", s)
  gsub(/\\\\r/, "", s)
  gsub(/\\\\\//, "/", s)
  return s
}

function html_escape(s) {
  gsub(/&/, "\\&amp;", s)
  gsub(/</, "\\&lt;", s)
  gsub(/>/, "\\&gt;", s)
  gsub(/"/, "\\&quot;", s)
  return s
}

function status_class(status) {
  if (status == "pass") return "pass"
  if (status == "fail") return "fail"
  if (status == "skip") return "skip"
  return "other"
}

function status_label(status) {
  if (status == "pass") return "PASS"
  if (status == "fail") return "FAIL"
  if (status == "skip") return "SKIP"
  if (status == "run") return "RUN"
  return "OTHER"
}

function status_color(status) {
  if (status == "pass") return "#34d399"
  if (status == "fail") return "#f87171"
  if (status == "skip") return "#fbbf24"
  return "#94a3b8"
}

function format_seconds(value) {
  if (value < 0) return "-"
  return sprintf("%.3fs", value)
}

function trim_label(s, max_len) {
  if (length(s) <= max_len) return s
  return substr(s, 1, max_len - 1) "…"
}

function push_top(kind, name, status, elapsed, limit,    i, j) {
  if (elapsed <= 0) return
  if (!(kind in top_count)) top_count[kind] = 0

  if (top_count[kind] < limit) {
    i = ++top_count[kind]
  } else if (elapsed <= top_elapsed[kind, limit]) {
    return
  } else {
    i = limit
  }

  while (i > 1 && elapsed > top_elapsed[kind, i - 1]) {
    top_elapsed[kind, i] = top_elapsed[kind, i - 1]
    top_name[kind, i] = top_name[kind, i - 1]
    top_status[kind, i] = top_status[kind, i - 1]
    i--
  }

  top_elapsed[kind, i] = elapsed
  top_name[kind, i] = name
  top_status[kind, i] = status

  for (j = top_count[kind] + 1; j <= limit; j++) {
    delete top_elapsed[kind, j]
    delete top_name[kind, j]
    delete top_status[kind, j]
  }
}

function print_chart(kind, title,    limit, max_elapsed, width, height, left_pad, right_pad, top_pad, bottom_pad, plot_width, plot_height, i, x, y, radius, label, value, status, axis_y, tick_value) {
  limit = top_count[kind]
  if (limit == 0) return

  max_elapsed = top_elapsed[kind, 1]
  if (max_elapsed <= 0) max_elapsed = 1

  width = 820
  height = 260
  left_pad = 56
  right_pad = 24
  top_pad = 18
  bottom_pad = 56
  plot_width = width - left_pad - right_pad
  plot_height = height - top_pad - bottom_pad

  print "  <section class=\"panel\">"
  printf "    <div class=\"section-head\"><div><span>runtime diagnostic</span><h2>%s</h2></div><p>Dots rank the slowest completed test cases. Use this to discuss test-suite cost, not application speed.</p></div>\n", html_escape(title)
  printf "    <svg viewBox=\"0 0 %d %d\" class=\"chart\" role=\"img\" aria-label=\"%s\">\n", width, height, html_escape(title)
  print "      <rect x=\"0\" y=\"0\" width=\"100%\" height=\"100%\" rx=\"8\" fill=\"#111827\"></rect>"

  for (i = 0; i <= 4; i++) {
    tick_value = max_elapsed * i / 4
    axis_y = top_pad + plot_height - (tick_value / max_elapsed) * plot_height
    printf "      <line x1=\"%d\" y1=\"%.1f\" x2=\"%d\" y2=\"%.1f\" stroke=\"#334155\" stroke-width=\"1\"></line>\n", left_pad, axis_y, width - right_pad, axis_y
    printf "      <text x=\"%d\" y=\"%.1f\" fill=\"#94a3b8\" font-size=\"11\" text-anchor=\"end\" dy=\"4\">%.3fs</text>\n", left_pad - 8, axis_y, tick_value
  }

  printf "      <line x1=\"%d\" y1=\"%d\" x2=\"%d\" y2=\"%d\" stroke=\"#475569\" stroke-width=\"1.5\"></line>\n", left_pad, top_pad + plot_height, width - right_pad, top_pad + plot_height
  printf "      <line x1=\"%d\" y1=\"%d\" x2=\"%d\" y2=\"%d\" stroke=\"#475569\" stroke-width=\"1.5\"></line>\n", left_pad, top_pad, left_pad, top_pad + plot_height

  for (i = 1; i <= limit; i++) {
    x = left_pad + ((i - 1) * plot_width / ((limit > 1) ? (limit - 1) : 1))
    value = top_elapsed[kind, i]
    y = top_pad + plot_height - (value / max_elapsed) * plot_height
    status = top_status[kind, i]
    radius = 7 + ((value / max_elapsed) * 9)
    label = trim_label(top_name[kind, i], 24)

    printf "      <circle cx=\"%.1f\" cy=\"%.1f\" r=\"%.1f\" fill=\"%s\" fill-opacity=\"0.88\" stroke=\"#e2e8f0\" stroke-width=\"1\">\n", x, y, radius, status_color(status)
    printf "        <title>%s (%s, %.3fs)</title>\n", html_escape(top_name[kind, i]), status_label(status), value
    print "      </circle>"

    if (i <= 5) {
      printf "      <text x=\"%.1f\" y=\"%.1f\" fill=\"#e2e8f0\" font-size=\"11\" text-anchor=\"middle\">%s</text>\n", x, y - radius - 8, html_escape(trim_label(top_name[kind, i], 18))
    }

    printf "      <text x=\"%.1f\" y=\"%d\" fill=\"#94a3b8\" font-size=\"10\" text-anchor=\"middle\">#%d</text>\n", x, height - 24, i
    printf "      <text x=\"%.1f\" y=\"%d\" fill=\"#cbd5e1\" font-size=\"10\" text-anchor=\"middle\">%.3fs</text>\n", x, height - 10, value
  }

  print "    </svg>"
  print "  </section>"
}

function print_top_table(kind, title, col_heading,    i, count, name, status, value) {
  count = top_count[kind]
  if (count == 0) return

  print "  <section class=\"panel\">"
  printf "    <div class=\"section-head\"><div><span>ranked evidence</span><h2>%s</h2></div><p>These rows explain where this Go test run spends time.</p></div>\n", html_escape(title)
  print "    <table>"
  printf "      <thead><tr><th>#</th><th>Status</th><th>%s</th><th>Elapsed</th></tr></thead>\n", html_escape(col_heading)
  print "      <tbody>"
  for (i = 1; i <= count; i++) {
    name = top_name[kind, i]
    status = top_status[kind, i]
    value = top_elapsed[kind, i]
    printf "        <tr class=\"%s\"><td>%d</td><td class=\"status %s\">%s</td><td>%s</td><td>%s</td></tr>\n", status_class(status), i, status_class(status), status_label(status), html_escape(name), format_seconds(value)
  }
  print "      </tbody>"
  print "    </table>"
  print "  </section>"
}

BEGIN {
  run_count=0
  pass_count=0
  fail_count=0
  skip_count=0
  pkg_pass_count=0
  pkg_fail_count=0
  infra_fail_count=0
  output_count=0
  package_count=0
  test_count=0
  total_package_elapsed=0
  tests_with_elapsed=0
  total_test_elapsed=0
  top_count["test"] = 0
  top_count["package"] = 0
}

{
  action = extract_field($0, "Action")
  if (action == "") next

  pkg = extract_field($0, "Package")
  test = extract_field($0, "Test")
  out = decode_output(extract_field($0, "Output"))
  elapsed = extract_elapsed($0)

  if (pkg != "" && !(pkg in package_seen)) {
    package_seen[pkg] = 1
    package_order[++package_count] = pkg
  }

  if (test != "") {
    key = pkg SUBSEP test
    if (!(key in test_seen)) {
      test_seen[key] = 1
      test_order[++test_count] = key
    }
  }

  if (action == "run" && test != "") {
    run_count++
    test_status[key] = "run"
  } else if (action == "pass" && test != "") {
    pass_count++
    test_status[key] = "pass"
    if (elapsed >= 0) {
      test_elapsed[key] = elapsed
      total_test_elapsed += elapsed
      tests_with_elapsed++
      push_top("test", pkg " :: " test, "pass", elapsed, 12)
    }
  } else if (action == "fail" && test != "") {
    fail_count++
    test_status[key] = "fail"
    if (elapsed >= 0) {
      test_elapsed[key] = elapsed
      total_test_elapsed += elapsed
      tests_with_elapsed++
      push_top("test", pkg " :: " test, "fail", elapsed, 12)
    }
  } else if (action == "skip" && test != "") {
    skip_count++
    test_status[key] = "skip"
    if (elapsed >= 0) {
      test_elapsed[key] = elapsed
      total_test_elapsed += elapsed
      tests_with_elapsed++
      push_top("test", pkg " :: " test, "skip", elapsed, 12)
    }
  } else if (action == "pass" && test == "" && pkg != "") {
    pkg_pass_count++
    package_status[pkg] = "pass"
    if (elapsed >= 0) {
      package_elapsed[pkg] = elapsed
      total_package_elapsed += elapsed
      push_top("package", pkg, "pass", elapsed, 8)
    }
  } else if (action == "fail" && test == "" && pkg != "") {
    pkg_fail_count++
    package_status[pkg] = "fail"
    if (elapsed >= 0) {
      package_elapsed[pkg] = elapsed
      total_package_elapsed += elapsed
      push_top("package", pkg, "fail", elapsed, 8)
    }
    if (fail_count == 0) {
      infra_fail_count++
    }
  } else if (action == "output" && out != "") {
    if (out ~ /(FAIL|panic:|Error:|error:|cannot connect|permission denied|timeout|build failed|no such host|rootless Docker not found)/) {
      gsub(/\n+$/, "", out)
      if (out != "") {
        output_lines[++output_count] = html_escape(out)
      }
    }
  }
}

END {
  overall = "PASS"
  overview = "All recorded checks completed successfully."
  avg_test_elapsed = (tests_with_elapsed > 0) ? (total_test_elapsed / tests_with_elapsed) : -1
  slowest_test_name = (top_count["test"] > 0) ? top_name["test", 1] : "n/a"
  slowest_test_elapsed = (top_count["test"] > 0) ? top_elapsed["test", 1] : -1
  slowest_package_name = (top_count["package"] > 0) ? top_name["package", 1] : "n/a"
  slowest_package_elapsed = (top_count["package"] > 0) ? top_elapsed["package", 1] : -1

  if (pkg_fail_count > 0 || fail_count > 0 || infra_fail_count > 0) {
    overall = "FAIL"
    overview = "The run finished with failures or infrastructure issues that need attention."
  } else if (skip_count > 0) {
    overview = "The run passed, with some checks skipped."
  } else if (run_count == 0 && pkg_fail_count == 0) {
    overview = "No individual tests were recorded in this run."
  }

  print "<!doctype html>"
  print "<html lang=\"en\">"
  print "<head>"
  print "  <meta charset=\"utf-8\">"
  print "  <meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">"
  print "  <title>Test Report</title>"
  print "  <style>"
  print "    :root { color-scheme: light dark; }"
  print "    body { font-family: Inter, Arial, sans-serif; margin: 0; background: #0f172a; color: #e5eefb; line-height: 1.45; }"
  print "    .page { width: min(1120px, calc(100% - 48px)); margin: 0 auto; padding: 30px 0 48px; }"
  print "    h1, h2, h3 { margin: 0 0 10px; letter-spacing: 0; }"
  print "    h1 { font-size: clamp(1.8rem, 3vw, 2.7rem); line-height: 1.05; }"
  print "    h2 { font-size: clamp(1.1rem, 2vw, 1.45rem); }"
  print "    p { margin: 0 0 12px; color: #c7d2e3; }"
  print "    .lede { max-width: 900px; font-size: 1rem; color: #d8e1ef; }"
  print "    .summary, .insights, .evidence { display: grid; grid-template-columns: repeat(auto-fit, minmax(190px, 1fr)); gap: 12px; margin: 20px 0 22px; }"
  print "    .metric, .panel { background: #111827; border: 1px solid #263247; border-radius: 8px; box-shadow: 0 18px 44px rgba(2, 6, 23, 0.22); }"
  print "    .metric { padding: 14px; min-height: 104px; }"
  print "    .metric strong { display: block; font-size: clamp(1.08rem, 2vw, 1.55rem); color: #f8fafc; overflow-wrap: anywhere; }"
  print "    .metric strong.small { font-size: clamp(0.95rem, 1.5vw, 1.15rem); line-height: 1.35; }"
  print "    .metric p { margin: 8px 0 0; font-size: 0.88rem; }"
  print "    .metric span { color: #94a3b8; font-size: 0.92rem; }"
  print "    .metric.pass { border-color: rgba(52,211,153,0.55); }"
  print "    .metric.warn { border-color: rgba(251,191,36,0.65); }"
  print "    .metric.fail { border-color: rgba(248,113,113,0.65); }"
  print "    .panel { padding: 16px; margin: 0 0 20px; }"
  print "    .panel-copy { margin-bottom: 14px; }"
  print "    .section-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 20px; margin-bottom: 10px; }"
  print "    .section-head span { color: #34d399; font-size: 0.78rem; font-weight: 800; text-transform: uppercase; }"
  print "    .section-head p { max-width: 420px; font-size: 0.9rem; text-align: right; }"
  print "    .badge { display: inline-block; padding: 6px 10px; border-radius: 6px; font-weight: 700; margin-bottom: 12px; }"
  print "    .badge.pass { background: #052e16; color: #86efac; }"
  print "    .badge.fail { background: #450a0a; color: #fca5a5; }"
  print "    .chart { width: 100%; height: auto; display: block; border-radius: 8px; }"
  print "    table { width: 100%; border-collapse: collapse; margin: 12px 0 0; background: #101827; border: 1px solid #263247; border-radius: 8px; overflow: hidden; }"
  print "    th, td { text-align: left; padding: 10px 12px; border-bottom: 1px solid #1f2a3d; vertical-align: top; }"
  print "    th { color: #9aa8bd; font-weight: 700; font-size: 0.78rem; text-transform: uppercase; }"
  print "    td { overflow-wrap: anywhere; }"
  print "    tr.pass td:first-child, .status.pass { color: #86efac; }"
  print "    tr.fail td:first-child, .status.fail { color: #fca5a5; }"
  print "    tr.skip td:first-child, .status.skip { color: #fcd34d; }"
  print "    pre { background: #0f172a; border: 1px solid #334155; border-radius: 8px; padding: 14px; overflow: auto; white-space: pre-wrap; }"
  print "    .muted { color: #94a3b8; }"
  print "    @media (max-width: 780px) { .section-head { display: block; } .section-head p { text-align: left; max-width: none; } }"
  print "  </style>"
  print "</head>"
  print "<body>"
  print "<main class=\"page\">"
  printf "  <div class=\"badge %s\">%s</div>\n", tolower(overall), overall
  print "  <h1>Backend Test Evidence</h1>"
  printf "  <p class=\"lede\">%s</p>\n", html_escape(overview)
  printf "  <p>Generated %s</p>\n", html_escape(generated_at)

  print "  <section class=\"summary\">"
  printf "    <div class=\"metric\"><strong>%d</strong><span>Recorded checks</span></div>\n", run_count
  printf "    <div class=\"metric\"><strong>%d</strong><span>Checks passed</span></div>\n", pass_count
  printf "    <div class=\"metric\"><strong>%d</strong><span>Checks failed</span></div>\n", fail_count
  printf "    <div class=\"metric\"><strong>%d</strong><span>Checks skipped</span></div>\n", skip_count
  printf "    <div class=\"metric\"><strong>%d</strong><span>Packages passed</span></div>\n", pkg_pass_count
  printf "    <div class=\"metric\"><strong>%d</strong><span>Packages failed</span></div>\n", pkg_fail_count
  print "  </section>"

  print "  <section class=\"insights\">"
  printf "    <div class=\"metric\"><strong>%s</strong><span>Total package wall time</span></div>\n", format_seconds(total_package_elapsed)
  printf "    <div class=\"metric\"><strong>%s</strong><span>Average recorded test time</span></div>\n", format_seconds(avg_test_elapsed)
  printf "    <div class=\"metric\"><strong class=\"small\">%s</strong><span>Slowest package</span></div>\n", html_escape(trim_label(slowest_package_name, 64))
  printf "    <div class=\"metric\"><strong>%s</strong><span>Slowest package time</span></div>\n", format_seconds(slowest_package_elapsed)
  printf "    <div class=\"metric\"><strong class=\"small\">%s</strong><span>Slowest test</span></div>\n", html_escape(trim_label(slowest_test_name, 64))
  printf "    <div class=\"metric\"><strong>%s</strong><span>Slowest test time</span></div>\n", format_seconds(slowest_test_elapsed)
  print "  </section>"

  print "  <section class=\"evidence\">"
  printf "    <div class=\"metric %s\"><span>What this proves</span><strong>%d/%d checks passed</strong><p>This Go test run exercised backend behavior across packages and table-driven subtests.</p></div>\n", ((fail_count > 0 || pkg_fail_count > 0) ? "fail" : "pass"), pass_count, run_count
  printf "    <div class=\"metric %s\"><span>Package health</span><strong>%d/%d packages passed</strong><p>Package failures would indicate compile, setup, or package-level test problems.</p></div>\n", (pkg_fail_count > 0 ? "fail" : "pass"), pkg_pass_count, pkg_pass_count + pkg_fail_count
  printf "    <div class=\"metric warn\"><span>Runtime signal</span><strong>%s slowest test</strong><p>%s</p></div>\n", format_seconds(slowest_test_elapsed), html_escape(trim_label(slowest_test_name, 72))
  print "  </section>"

  print_top_table("test", "Slowest Recorded Checks", "Check")
  print_top_table("package", "Slowest Packages", "Package")
  print_chart("test", "Runtime Distribution Of Slowest Tests")

  print "  <section class=\"panel\">"
  print "    <div class=\"section-head\"><div><span>package-level evidence</span><h2>Packages</h2></div><p>Package status shows whether all backend layers compiled and completed their tests.</p></div>"
  print "    <table>"
  print "      <thead><tr><th>Status</th><th>Package</th><th>Elapsed</th></tr></thead>"
  print "      <tbody>"
  for (i = 1; i <= package_count; i++) {
    pkg = package_order[i]
    status = package_status[pkg]
    if (status == "") status = "other"
    elapsed_value = "-"
    if (pkg in package_elapsed) elapsed_value = format_seconds(package_elapsed[pkg])
    printf "        <tr class=\"%s\"><td class=\"status %s\">%s</td><td>%s</td><td>%s</td></tr>\n", status_class(status), status_class(status), status_label(status), html_escape(pkg), elapsed_value
  }
  print "      </tbody>"
  print "    </table>"
  print "  </section>"

  print "  <section class=\"panel\">"
  print "    <div class=\"section-head\"><div><span>complete evidence log</span><h2>All Recorded Checks</h2></div><p>Complete per-check results captured from the Go JSON event stream.</p></div>"
  print "    <table>"
  print "      <thead><tr><th>Status</th><th>Package</th><th>Test</th><th>Elapsed</th></tr></thead>"
  print "      <tbody>"
  for (i = 1; i <= test_count; i++) {
    split(test_order[i], parts, SUBSEP)
    pkg = parts[1]
    test = parts[2]
    status = test_status[test_order[i]]
    if (status == "" || status == "run") status = "other"
    elapsed_value = "-"
    if (test_order[i] in test_elapsed) elapsed_value = format_seconds(test_elapsed[test_order[i]])
    printf "        <tr class=\"%s\"><td class=\"status %s\">%s</td><td>%s</td><td>%s</td><td>%s</td></tr>\n", status_class(status), status_class(status), status_label(status), html_escape(pkg), html_escape(test), elapsed_value
  }
  print "      </tbody>"
  print "    </table>"
  print "  </section>"

  if (infra_fail_count > 0 || output_count > 0) {
    print "  <section class=\"panel\">"
    print "    <h2>Important Output</h2>"
    print "    <pre>"
    if (infra_fail_count > 0) {
      printf "Infra/build failures detected before tests started: %d\n\n", infra_fail_count
    }
    for (i = 1; i <= output_count; i++) {
      print output_lines[i]
      if (i < output_count) print ""
    }
    print "    </pre>"
    print "  </section>"
  }

  print "  <p class=\"muted\">Open this file in your browser and use Print to save it as PDF.</p>"
  print "</main>"
  print "</body>"
  print "</html>"
}
' "$input_json" > "$output_html"

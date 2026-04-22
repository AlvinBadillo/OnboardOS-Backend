#!/usr/bin/env bash
set -euo pipefail

reports_dir="${1:-tmp/test-reports}"
output_file="${2:-$reports_dir/index.html}"
generated_at="$(date '+%Y-%m-%d %H:%M:%S %Z')"

mkdir -p "$reports_dir"

find "$reports_dir" -maxdepth 1 -type f -name '*.html' ! -name "$(basename "$output_file")" | sort | awk -v generated_at="$generated_at" -v reports_dir="$reports_dir" '
function html_escape(s) {
  gsub(/&/, "\\&amp;", s)
  gsub(/</, "\\&lt;", s)
  gsub(/>/, "\\&gt;", s)
  gsub(/"/, "\\&quot;", s)
  return s
}

function basename_of(path,    parts, n) {
  n = split(path, parts, "/")
  return parts[n]
}

function report_kind(name) {
  if (name ~ /^unit-/) return "Unit Tests"
  if (name ~ /^integration-/) return "Integration Tests"
  if (name ~ /^perf-/) return "Performance"
  return "Report"
}

function report_color(kind) {
  if (kind == "Unit Tests") return "#38bdf8"
  if (kind == "Integration Tests") return "#34d399"
  if (kind == "Performance") return "#f59e0b"
  return "#c084fc"
}

BEGIN {
  count = 0
}

{
  files[++count] = $0
}

END {
  print "<!doctype html>"
  print "<html lang=\"en\">"
  print "<head>"
  print "  <meta charset=\"utf-8\">"
  print "  <meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">"
  print "  <title>Test Reports Dashboard</title>"
  print "  <style>"
  print "    :root { color-scheme: light dark; }"
  print "    body { font-family: Inter, Arial, sans-serif; margin: 24px; background: #0b1220; color: #e5eefb; line-height: 1.45; }"
  print "    h1, h2 { margin: 0 0 10px; }"
  print "    p { margin: 0 0 12px; color: #c7d2e3; }"
  print "    .lede { max-width: 900px; font-size: 1rem; }"
  print "    .summary { display: grid; grid-template-columns: repeat(auto-fit, minmax(170px, 1fr)); gap: 12px; margin: 20px 0 28px; }"
  print "    .metric, .card { background: #111827; border: 1px solid #334155; border-radius: 8px; }"
  print "    .metric { padding: 14px; }"
  print "    .metric strong { display: block; font-size: 1.5rem; color: #f8fafc; }"
  print "    .metric span { color: #94a3b8; font-size: 0.92rem; }"
  print "    .cards { display: grid; grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); gap: 16px; }"
  print "    .card { padding: 16px; }"
  print "    .kind { display: inline-block; padding: 4px 8px; border-radius: 6px; font-size: 0.86rem; font-weight: 700; margin-bottom: 12px; color: #0b1220; }"
  print "    .card a { color: #f8fafc; text-decoration: none; font-weight: 700; }"
  print "    .card a:hover { text-decoration: underline; }"
  print "    .meta { color: #94a3b8; font-size: 0.92rem; }"
  print "    .empty { background: #111827; border: 1px dashed #334155; border-radius: 8px; padding: 20px; }"
  print "    .muted { color: #94a3b8; }"
  print "  </style>"
  print "</head>"
  print "<body>"
  print "  <h1>Test Reports Dashboard</h1>"
  print "  <p class=\"lede\">A single place for the latest unit, integration, and performance artifacts. Open any report in your browser, then Print to save it as PDF.</p>"
  printf "  <p>Generated %s</p>\n", html_escape(generated_at)
  print "  <section class=\"summary\">"
  printf "    <div class=\"metric\"><strong>%d</strong><span>Reports available</span></div>\n", count
  printf "    <div class=\"metric\"><strong>%s</strong><span>Folder</span></div>\n", html_escape(reports_dir)
  print "  </section>"

  if (count == 0) {
    print "  <div class=\"empty\">No reports found yet. Run a test or performance script that generates HTML output.</div>"
  } else {
    print "  <section class=\"cards\">"
    for (i = count; i >= 1; i--) {
      name = basename_of(files[i])
      kind = report_kind(name)
      color = report_color(kind)
      print "    <article class=\"card\">"
      printf "      <div class=\"kind\" style=\"background:%s;\">%s</div>\n", color, html_escape(kind)
      printf "      <h2><a href=\"%s\">%s</a></h2>\n", html_escape(name), html_escape(name)
      printf "      <p class=\"meta\">%s</p>\n", html_escape(files[i])
      print "    </article>"
    }
    print "  </section>"
  }

  print "  <p class=\"muted\">This dashboard is regenerated automatically when HTML reports are written.</p>"
  print "</body>"
  print "</html>"
}
' > "$output_file"

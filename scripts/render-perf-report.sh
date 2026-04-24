#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "Usage: ./scripts/render-perf-report.sh <benchmark-output-file> <output-html>" >&2
  exit 1
fi

input_file="$1"
output_html="$2"
generated_at="$(date '+%Y-%m-%d %H:%M:%S %Z')"

awk -v generated_at="$generated_at" '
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
  return "other"
}

function status_color(name) {
  if (name ~ /create/) return "#38bdf8"
  if (name ~ /list/) return "#34d399"
  if (name ~ /get/) return "#fbbf24"
  return "#c084fc"
}

function trim_label(s, max_len) {
  if (length(s) <= max_len) return s
  return substr(s, 1, max_len - 1) "…"
}

function humanize_suite(s,    i, c, prev, out) {
  out = ""
  for (i = 1; i <= length(s); i++) {
    c = substr(s, i, 1)
    prev = (i > 1) ? substr(s, i - 1, 1) : ""
    if (c == "_") {
      out = out " "
      continue
    }
    if (i > 1 && c ~ /[A-Z]/ && prev ~ /[a-z0-9]/) {
      out = out " "
    }
    out = out c
  }
  return out
}

function print_scatter_chart(    width, height, left_pad, right_pad, top_pad, bottom_pad, plot_width, plot_height, max_ms, max_bytes, i, x, y, radius, name) {
  if (sample_count == 0) return

  width = 860
  height = 360
  left_pad = 72
  right_pad = 28
  top_pad = 24
  bottom_pad = 56
  plot_width = width - left_pad - right_pad
  plot_height = height - top_pad - bottom_pad
  max_ms = max_latency_ms
  max_bytes = max_bytes_per_op
  if (max_ms <= 0) max_ms = 1
  if (max_bytes <= 0) max_bytes = 1

  print "  <section class=\"panel\">"
  print "    <h2>Benchmark Cluster</h2>"
  print "    <p class=\"panel-copy\">Each point is one benchmark sample. Farther right means more latency, higher means more memory per operation, and larger circles mean more allocations.</p>"
  printf "    <svg viewBox=\"0 0 %d %d\" class=\"chart\" role=\"img\" aria-label=\"Benchmark cluster chart\">\n", width, height
  print "      <rect x=\"0\" y=\"0\" width=\"100%\" height=\"100%\" rx=\"8\" fill=\"#111827\"></rect>"

  for (i = 0; i <= 4; i++) {
    y = top_pad + plot_height - (i / 4) * plot_height
    printf "      <line x1=\"%d\" y1=\"%.1f\" x2=\"%d\" y2=\"%.1f\" stroke=\"#334155\" stroke-width=\"1\"></line>\n", left_pad, y, width - right_pad, y
    printf "      <text x=\"%d\" y=\"%.1f\" fill=\"#94a3b8\" font-size=\"11\" text-anchor=\"end\" dy=\"4\">%.0f B/op</text>\n", left_pad - 8, y, (max_bytes * i / 4)
  }

  for (i = 0; i <= 4; i++) {
    x = left_pad + (i / 4) * plot_width
    printf "      <line x1=\"%.1f\" y1=\"%d\" x2=\"%.1f\" y2=\"%d\" stroke=\"#1f2937\" stroke-width=\"1\"></line>\n", x, top_pad, x, top_pad + plot_height
    printf "      <text x=\"%.1f\" y=\"%d\" fill=\"#94a3b8\" font-size=\"11\" text-anchor=\"middle\">%.3f ms/op</text>\n", x, height - 18, (max_ms * i / 4)
  }

  printf "      <line x1=\"%d\" y1=\"%d\" x2=\"%d\" y2=\"%d\" stroke=\"#475569\" stroke-width=\"1.5\"></line>\n", left_pad, top_pad + plot_height, width - right_pad, top_pad + plot_height
  printf "      <line x1=\"%d\" y1=\"%d\" x2=\"%d\" y2=\"%d\" stroke=\"#475569\" stroke-width=\"1.5\"></line>\n", left_pad, top_pad, left_pad, top_pad + plot_height

  for (i = 1; i <= sample_count; i++) {
    x = left_pad + (latency_ms[i] / max_ms) * plot_width
    y = top_pad + plot_height - (bytes_per_op[i] / max_bytes) * plot_height
    radius = 6 + ((allocs_per_op[i] / max_allocs_per_op) * 8)
    if (max_allocs_per_op <= 0) radius = 8
    name = sample_name[i]

    printf "      <circle cx=\"%.1f\" cy=\"%.1f\" r=\"%.1f\" fill=\"%s\" fill-opacity=\"0.82\" stroke=\"#e5eefb\" stroke-width=\"1\">\n", x, y, radius, status_color(name)
    printf "        <title>%s | %.3f ms/op | %.0f B/op | %.0f allocs/op</title>\n", html_escape(name), latency_ms[i], bytes_per_op[i], allocs_per_op[i]
    print "      </circle>"
  }

  print "    </svg>"
  print "  </section>"
}

function print_bar_chart(    width, height, left_pad, right_pad, top_pad, bottom_pad, plot_width, bar_gap, bar_width, i, x, y, bar_height, label) {
  if (benchmark_count == 0) return

  width = 860
  height = 340
  left_pad = 64
  right_pad = 28
  top_pad = 24
  bottom_pad = 92
  plot_width = width - left_pad - right_pad
  bar_gap = 24
  bar_width = (plot_width - (benchmark_count - 1) * bar_gap) / benchmark_count
  if (bar_width < 36) bar_width = 36

  print "  <section class=\"panel\">"
  print "    <h2>Average Latency By Benchmark</h2>"
  print "    <p class=\"panel-copy\">This is the rolled-up view by benchmark name, averaging all repeated samples from the same run.</p>"
  printf "    <svg viewBox=\"0 0 %d %d\" class=\"chart\" role=\"img\" aria-label=\"Average latency by benchmark\">\n", width, height
  print "      <rect x=\"0\" y=\"0\" width=\"100%\" height=\"100%\" rx=\"8\" fill=\"#111827\"></rect>"

  for (i = 0; i <= 4; i++) {
    y = top_pad + (height - top_pad - bottom_pad) - (i / 4) * (height - top_pad - bottom_pad)
    printf "      <line x1=\"%d\" y1=\"%.1f\" x2=\"%d\" y2=\"%.1f\" stroke=\"#334155\" stroke-width=\"1\"></line>\n", left_pad, y, width - right_pad, y
    printf "      <text x=\"%d\" y=\"%.1f\" fill=\"#94a3b8\" font-size=\"11\" text-anchor=\"end\" dy=\"4\">%.3f</text>\n", left_pad - 8, y, max_avg_latency * i / 4
  }

  for (i = 1; i <= benchmark_count; i++) {
    x = left_pad + (i - 1) * (bar_width + bar_gap)
    bar_height = 0
    if (max_avg_latency > 0) {
      bar_height = (avg_latency[benchmark_order[i]] / max_avg_latency) * (height - top_pad - bottom_pad)
    }
    y = height - bottom_pad - bar_height
    printf "      <rect x=\"%.1f\" y=\"%.1f\" width=\"%.1f\" height=\"%.1f\" rx=\"6\" fill=\"%s\"></rect>\n", x, y, bar_width, bar_height, status_color(benchmark_order[i])
    printf "      <text x=\"%.1f\" y=\"%.1f\" fill=\"#e5eefb\" font-size=\"11\" text-anchor=\"middle\">%.3f</text>\n", x + bar_width / 2, y - 8, avg_latency[benchmark_order[i]]
    label = trim_label(benchmark_order[i], 18)
    printf "      <text x=\"%.1f\" y=\"%d\" fill=\"#94a3b8\" font-size=\"11\" text-anchor=\"middle\">%s</text>\n", x + bar_width / 2, height - 38, html_escape(label)
  }

  print "    </svg>"
  print "  </section>"
}

BEGIN {
  sample_count = 0
  benchmark_count = 0
  max_latency_ms = 0
  max_bytes_per_op = 0
  max_allocs_per_op = 0
  max_avg_latency = 0
  run_status = "pass"
}

/^Benchmark[^[:space:]]+\// {
  sample_name[++sample_count] = $1
  raw_name[sample_count] = $1
  suite_name[sample_count] = $1
  sub(/^Benchmark/, "", suite_name[sample_count])
  sub(/\/.*/, "", suite_name[sample_count])
  if (sample_count == 1) {
    report_suite = suite_name[sample_count]
  }
  sub(/^Benchmark[^/]+\//, "", sample_name[sample_count])
  sub(/-[0-9]+$/, "", sample_name[sample_count])

  latency_ms[sample_count] = ($3 + 0) / 1000000
  bytes_per_op[sample_count] = $5 + 0
  allocs_per_op[sample_count] = $7 + 0

  benchmark = sample_name[sample_count]
  if (!(benchmark in benchmark_seen)) {
    benchmark_seen[benchmark] = 1
    benchmark_order[++benchmark_count] = benchmark
    benchmark_runs[benchmark] = 0
    benchmark_latency_sum[benchmark] = 0
    benchmark_bytes_sum[benchmark] = 0
    benchmark_allocs_sum[benchmark] = 0
  }

  benchmark_runs[benchmark]++
  benchmark_latency_sum[benchmark] += latency_ms[sample_count]
  benchmark_bytes_sum[benchmark] += bytes_per_op[sample_count]
  benchmark_allocs_sum[benchmark] += allocs_per_op[sample_count]

  if (latency_ms[sample_count] > max_latency_ms) max_latency_ms = latency_ms[sample_count]
  if (bytes_per_op[sample_count] > max_bytes_per_op) max_bytes_per_op = bytes_per_op[sample_count]
  if (allocs_per_op[sample_count] > max_allocs_per_op) max_allocs_per_op = allocs_per_op[sample_count]
}

/^ok[[:space:]]+/ {
  ok_line = $0
}

/^FAIL/ || /^panic:/ || /^--- FAIL:/ {
  run_status = "fail"
  if (important_count < 20) important_lines[++important_count] = $0
}

END {
  overall = (run_status == "fail" || sample_count == 0) ? "FAIL" : "PASS"
  if (report_suite == "") report_suite = "Benchmark Run"
  suite_title = humanize_suite(report_suite)
  overview = (overall == "PASS") ? "Benchmarks completed and captured latency, memory, and allocation samples for each measured operation." : "The benchmark run did not finish cleanly. Review the important output section."

  for (i = 1; i <= benchmark_count; i++) {
    benchmark = benchmark_order[i]
    avg_latency[benchmark] = benchmark_latency_sum[benchmark] / benchmark_runs[benchmark]
    avg_bytes[benchmark] = benchmark_bytes_sum[benchmark] / benchmark_runs[benchmark]
    avg_allocs[benchmark] = benchmark_allocs_sum[benchmark] / benchmark_runs[benchmark]
    if (avg_latency[benchmark] > max_avg_latency) max_avg_latency = avg_latency[benchmark]
  }

  print "<!doctype html>"
  print "<html lang=\"en\">"
  print "<head>"
  print "  <meta charset=\"utf-8\">"
  print "  <meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">"
  print "  <title>Performance Report</title>"
  print "  <style>"
  print "    :root { color-scheme: light dark; }"
  print "    body { font-family: Inter, Arial, sans-serif; margin: 24px; background: #0b1220; color: #e5eefb; line-height: 1.45; }"
  print "    h1, h2 { margin: 0 0 10px; }"
  print "    p { margin: 0 0 12px; color: #c7d2e3; }"
  print "    .lede { max-width: 900px; font-size: 1rem; }"
  print "    .summary { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 12px; margin: 20px 0 28px; }"
  print "    .metric, .panel { background: #111827; border: 1px solid #334155; border-radius: 8px; }"
  print "    .metric { padding: 14px; }"
  print "    .metric strong { display: block; font-size: 1.5rem; color: #f8fafc; }"
  print "    .metric span { color: #94a3b8; font-size: 0.92rem; }"
  print "    .panel { padding: 16px; margin: 0 0 20px; }"
  print "    .panel-copy { margin-bottom: 14px; }"
  print "    .badge { display: inline-block; padding: 6px 10px; border-radius: 6px; font-weight: 700; margin-bottom: 12px; }"
  print "    .badge.pass { background: #052e16; color: #86efac; }"
  print "    .badge.fail { background: #450a0a; color: #fca5a5; }"
  print "    .chart { width: 100%; height: auto; display: block; border-radius: 8px; }"
  print "    table { width: 100%; border-collapse: collapse; margin: 12px 0 0; background: #111827; border: 1px solid #334155; }"
  print "    th, td { text-align: left; padding: 10px 12px; border-bottom: 1px solid #1e293b; vertical-align: top; }"
  print "    th { color: #94a3b8; font-weight: 600; }"
  print "    tr.pass td:first-child, .status.pass { color: #86efac; }"
  print "    tr.fail td:first-child, .status.fail { color: #fca5a5; }"
  print "    pre { background: #0f172a; border: 1px solid #334155; border-radius: 8px; padding: 14px; overflow: auto; white-space: pre-wrap; }"
  print "    .muted { color: #94a3b8; }"
  print "  </style>"
  print "</head>"
  print "<body>"
  printf "  <div class=\"badge %s\">%s</div>\n", tolower(overall), overall
  printf "  <h1>%s Performance Report</h1>\n", html_escape(suite_title)
  printf "  <p class=\"lede\">%s</p>\n", html_escape(overview)
  printf "  <p>Generated %s</p>\n", html_escape(generated_at)

  slowest_name = (benchmark_count > 0) ? benchmark_order[1] : "n/a"
  slowest_avg = -1
  for (i = 1; i <= benchmark_count; i++) {
    benchmark = benchmark_order[i]
    if (slowest_avg < avg_latency[benchmark]) {
      slowest_avg = avg_latency[benchmark]
      slowest_name = benchmark
    }
  }

  print "  <section class=\"summary\">"
  printf "    <div class=\"metric\"><strong>%d</strong><span>Benchmark samples</span></div>\n", sample_count
  printf "    <div class=\"metric\"><strong>%d</strong><span>Unique benchmarks</span></div>\n", benchmark_count
  printf "    <div class=\"metric\"><strong>%.3f ms/op</strong><span>Max sample latency</span></div>\n", max_latency_ms
  printf "    <div class=\"metric\"><strong>%.0f B/op</strong><span>Max sample memory</span></div>\n", max_bytes_per_op
  printf "    <div class=\"metric\"><strong>%.0f allocs/op</strong><span>Max sample allocations</span></div>\n", max_allocs_per_op
  printf "    <div class=\"metric\"><strong>%s</strong><span>Slowest average benchmark</span></div>\n", html_escape(slowest_name)
  printf "    <div class=\"metric\"><strong>%s</strong><span>Benchmark suite</span></div>\n", html_escape(suite_title)
  print "  </section>"

  print_scatter_chart()
  print_bar_chart()

  print "  <section class=\"panel\">"
  print "    <h2>Benchmark Summary</h2>"
  print "    <table>"
  print "      <thead><tr><th>Benchmark</th><th>Runs</th><th>Avg latency</th><th>Avg bytes/op</th><th>Avg allocs/op</th></tr></thead>"
  print "      <tbody>"
  for (i = 1; i <= benchmark_count; i++) {
    benchmark = benchmark_order[i]
    printf "        <tr class=\"pass\"><td>%s</td><td>%d</td><td>%.3f ms/op</td><td>%.0f B/op</td><td>%.0f allocs/op</td></tr>\n", html_escape(benchmark), benchmark_runs[benchmark], avg_latency[benchmark], avg_bytes[benchmark], avg_allocs[benchmark]
  }
  print "      </tbody>"
  print "    </table>"
  print "  </section>"

  print "  <section class=\"panel\">"
  print "    <h2>Raw Samples</h2>"
  print "    <p class=\"panel-copy\">Repeated samples from the benchmark run. Useful for spotting noisy runs and outliers.</p>"
  print "    <table>"
  print "      <thead><tr><th>#</th><th>Benchmark</th><th>Latency</th><th>Bytes/op</th><th>Allocs/op</th></tr></thead>"
  print "      <tbody>"
  for (i = 1; i <= sample_count; i++) {
    printf "        <tr class=\"pass\"><td>%d</td><td>%s</td><td>%.3f ms/op</td><td>%.0f B/op</td><td>%.0f allocs/op</td></tr>\n", i, html_escape(sample_name[i]), latency_ms[i], bytes_per_op[i], allocs_per_op[i]
  }
  print "      </tbody>"
  print "    </table>"
  print "  </section>"

  if (important_count > 0) {
    print "  <section class=\"panel\">"
    print "    <h2>Important Output</h2>"
    print "    <pre>"
    for (i = 1; i <= important_count; i++) print html_escape(important_lines[i])
    print "    </pre>"
    print "  </section>"
  }

  if (ok_line != "") {
    print "  <p class=\"muted\">" html_escape(ok_line) "</p>"
  }
  print "  <p class=\"muted\">Open this file in your browser and use Print to save it as PDF.</p>"
  print "</body>"
  print "</html>"
}
' "$input_file" > "$output_html"

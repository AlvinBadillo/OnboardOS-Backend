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
  if (name ~ /create|add/) return "#38bdf8"
  if (name ~ /list/) return "#34d399"
  if (name ~ /get/) return "#fbbf24"
  if (name ~ /reuse/) return "#2dd4bf"
  if (name ~ /reorder/) return "#f59e0b"
  if (name ~ /publish/) return "#22c55e"
  if (name ~ /complete|close/) return "#fb923c"
  if (name ~ /assign/) return "#818cf8"
  if (name ~ /update|patch/) return "#a78bfa"
  if (name ~ /delete/) return "#fb7185"
  return "#c084fc"
}

function operation_kind(name) {
  if (name ~ /reuse/) return "Reuse workflows"
  if (name ~ /reorder/) return "Ordering workflows"
  if (name ~ /publish/) return "Publishing workflows"
  if (name ~ /complete|close/) return "Completion workflows"
  if (name ~ /assign/) return "Assignment workflows"
  if (name ~ /create|add/) return "Create workflows"
  if (name ~ /list/) return "List/search workflows"
  if (name ~ /get/) return "Detail lookup workflows"
  if (name ~ /update|patch/) return "Update workflows"
  if (name ~ /delete/) return "Delete workflows"
  return "Other workflows"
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
  gsub(/APIResponse/, "API Response", out)
  gsub(/HTTPResponse/, "HTTP Response", out)
  return out
}

function print_scatter_chart(    width, height, left_pad, right_pad, top_pad, bottom_pad, plot_width, plot_height, max_ms, i, x, y, radius, name, tick_value, axis_y) {
  if (sample_count == 0) return

  width = 860
  height = 280
  left_pad = 68
  right_pad = 28
  top_pad = 24
  bottom_pad = 56
  plot_width = width - left_pad - right_pad
  plot_height = height - top_pad - bottom_pad
  max_ms = max_latency_ms
  if (max_ms <= 0) max_ms = 1

  print "  <section class=\"panel\">"
  print "    <div class=\"section-head\"><div><span>latency samples</span><h2>Individual Sample Latency</h2></div><p>Every dot is one benchmark sample. Higher dots are slower; this view helps spot noisy runs.</p></div>"
  printf "    <svg viewBox=\"0 0 %d %d\" class=\"chart\" role=\"img\" aria-label=\"Benchmark latency samples\">\n", width, height
  print "      <rect x=\"0\" y=\"0\" width=\"100%\" height=\"100%\" rx=\"8\" fill=\"#0f172a\"></rect>"

  for (i = 0; i <= 4; i++) {
    tick_value = max_ms * i / 4
    axis_y = top_pad + plot_height - (tick_value / max_ms) * plot_height
    printf "      <line x1=\"%d\" y1=\"%.1f\" x2=\"%d\" y2=\"%.1f\" stroke=\"#263247\" stroke-width=\"1\"></line>\n", left_pad, axis_y, width - right_pad, axis_y
    printf "      <text x=\"%d\" y=\"%.1f\" fill=\"#9aa8bd\" font-size=\"11\" text-anchor=\"end\" dy=\"4\">%.3f ms</text>\n", left_pad - 8, axis_y, tick_value
  }

  for (i = 0; i <= 4; i++) {
    x = left_pad + (i / 4) * plot_width
    printf "      <line x1=\"%.1f\" y1=\"%d\" x2=\"%.1f\" y2=\"%d\" stroke=\"#1b2537\" stroke-width=\"1\"></line>\n", x, top_pad, x, top_pad + plot_height
    printf "      <text x=\"%.1f\" y=\"%d\" fill=\"#9aa8bd\" font-size=\"11\" text-anchor=\"middle\">#%d</text>\n", x, height - 18, (sample_count * i / 4)
  }

  printf "      <line x1=\"%d\" y1=\"%d\" x2=\"%d\" y2=\"%d\" stroke=\"#46576f\" stroke-width=\"1.5\"></line>\n", left_pad, top_pad + plot_height, width - right_pad, top_pad + plot_height
  printf "      <line x1=\"%d\" y1=\"%d\" x2=\"%d\" y2=\"%d\" stroke=\"#46576f\" stroke-width=\"1.5\"></line>\n", left_pad, top_pad, left_pad, top_pad + plot_height

  for (i = 1; i <= sample_count; i++) {
    x = left_pad + ((i - 1) / ((sample_count > 1) ? (sample_count - 1) : 1)) * plot_width
    y = top_pad + plot_height - (latency_ms[i] / max_ms) * plot_height
    radius = 6
    name = sample_name[i]

    printf "      <circle cx=\"%.1f\" cy=\"%.1f\" r=\"%.1f\" fill=\"%s\" fill-opacity=\"0.88\" stroke=\"#e5eefb\" stroke-opacity=\"0.7\" stroke-width=\"1\">\n", x, y, radius, status_color(name)
    printf "        <title>%s | %.3f ms/op</title>\n", html_escape(name), latency_ms[i]
    print "      </circle>"
  }

  print "    </svg>"
  print "  </section>"
}

function print_bar_chart(    width, height, left_pad, right_pad, top_pad, bottom_pad, plot_width, row_height, count, i, j, benchmark, value, x, y, bar_width, label) {
  if (benchmark_count == 0) return

  count = 0
  for (i = 1; i <= benchmark_count; i++) {
    benchmark = benchmark_order[i]
    value = avg_latency[benchmark]
    if (count < 12) {
      j = ++count
    } else if (value <= chart_latency[count]) {
      continue
    } else {
      j = count
    }

    while (j > 1 && value > chart_latency[j - 1]) {
      chart_latency[j] = chart_latency[j - 1]
      chart_name[j] = chart_name[j - 1]
      j--
    }
    chart_latency[j] = value
    chart_name[j] = benchmark
  }

  width = 860
  row_height = 28
  height = 82 + count * row_height
  left_pad = 220
  right_pad = 92
  top_pad = 24
  bottom_pad = 38
  plot_width = width - left_pad - right_pad

  print "  <section class=\"panel\">"
  print "    <div class=\"section-head\"><div><span>latency leaderboard</span><h2>Slowest Average Operations</h2></div><p>Top operations by average latency. This is the clearest figure for performance discussion.</p></div>"
  printf "    <svg viewBox=\"0 0 %d %d\" class=\"chart\" role=\"img\" aria-label=\"Slowest average operations\">\n", width, height
  print "      <rect x=\"0\" y=\"0\" width=\"100%\" height=\"100%\" rx=\"8\" fill=\"#0f172a\"></rect>"

  for (i = 0; i <= 4; i++) {
    x = left_pad + (i / 4) * plot_width
    printf "      <line x1=\"%.1f\" y1=\"%d\" x2=\"%.1f\" y2=\"%d\" stroke=\"#1b2537\" stroke-width=\"1\"></line>\n", x, top_pad, x, height - bottom_pad
    printf "      <text x=\"%.1f\" y=\"%d\" fill=\"#9aa8bd\" font-size=\"11\" text-anchor=\"middle\">%.3f ms</text>\n", x, height - 12, max_avg_latency * i / 4
  }

  for (i = 1; i <= count; i++) {
    benchmark = chart_name[i]
    value = chart_latency[i]
    y = top_pad + (i - 1) * row_height + 6
    bar_width = (max_avg_latency > 0) ? (value / max_avg_latency) * plot_width : 0
    label = trim_label(benchmark, 28)
    printf "      <text x=\"%d\" y=\"%.1f\" fill=\"#dbeafe\" font-size=\"12\" text-anchor=\"end\">%s</text>\n", left_pad - 12, y + 12, html_escape(label)
    printf "      <rect x=\"%d\" y=\"%.1f\" width=\"%.1f\" height=\"14\" rx=\"7\" fill=\"#1e293b\"></rect>\n", left_pad, y + 1, plot_width
    printf "      <rect x=\"%d\" y=\"%.1f\" width=\"%.1f\" height=\"14\" rx=\"7\" fill=\"%s\"></rect>\n", left_pad, y + 1, bar_width, status_color(benchmark)
    printf "      <text x=\"%d\" y=\"%.1f\" fill=\"#f8fafc\" font-size=\"12\">%.3f ms</text>\n", width - right_pad + 12, y + 12, value
  }

  print "    </svg>"
  print "  </section>"
}

function print_family_table(    i, family) {
  if (family_count == 0) return

  print "  <section class=\"panel\">"
  print "    <div class=\"section-head\"><div><span>coverage by operation type</span><h2>What This Benchmark Suite Exercises</h2></div><p>Grouped into product-relevant backend operation families.</p></div>"
  print "    <table>"
  print "      <thead><tr><th>Operation family</th><th>Operations</th><th>Samples</th><th>Average latency</th><th>Slowest operation</th><th>Interpretation</th></tr></thead>"
  print "      <tbody>"
  for (i = 1; i <= family_count; i++) {
    family = family_order[i]
    printf "        <tr><td>%s</td><td>%d</td><td>%d</td><td>%.3f ms</td><td><strong>%s</strong><small>%.3f ms avg</small></td><td>%s</td></tr>\n", html_escape(family), family_benchmarks[family], family_samples[family], family_latency_sum[family] / family_benchmarks[family], html_escape(family_slowest_name[family]), family_max_latency[family], html_escape(family_interpretation(family))
  }
  print "      </tbody>"
  print "    </table>"
  print "  </section>"
}

function family_interpretation(family) {
  if (family == "Create workflows") return "Measures write-path setup cost for creating records and workflow objects."
  if (family == "List/search workflows") return "Measures read-path cost for dashboard and directory-style screens."
  if (family == "Detail lookup workflows") return "Measures individual record lookup cost used by detail pages."
  if (family == "Update workflows") return "Measures mutation cost after records already exist."
  if (family == "Delete workflows") return "Measures cleanup/removal paths and related guardrails."
  if (family == "Reuse workflows") return "Measures template reuse paths that support repeatable onboarding setup."
  if (family == "Ordering workflows") return "Measures reorder operations for phase and step sequencing."
  if (family == "Publishing workflows") return "Measures governance path for making templates available."
  if (family == "Completion workflows") return "Measures state-transition cost for completing phases or work."
  if (family == "Assignment workflows") return "Measures owner and responsibility assignment operations."
  return "Measures remaining benchmarked operations."
}

BEGIN {
  sample_count = 0
  benchmark_count = 0
  max_latency_ms = 0
  max_avg_latency = 0
  total_latency_ms = 0
  min_latency_ms = -1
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
  total_latency_ms += latency_ms[sample_count]

  benchmark = sample_name[sample_count]
  if (!(benchmark in benchmark_seen)) {
    benchmark_seen[benchmark] = 1
    benchmark_order[++benchmark_count] = benchmark
    benchmark_runs[benchmark] = 0
    benchmark_latency_sum[benchmark] = 0
    benchmark_min_latency[benchmark] = -1
    benchmark_max_latency[benchmark] = 0
  }

  benchmark_runs[benchmark]++
  benchmark_latency_sum[benchmark] += latency_ms[sample_count]
  if (benchmark_min_latency[benchmark] < 0 || latency_ms[sample_count] < benchmark_min_latency[benchmark]) benchmark_min_latency[benchmark] = latency_ms[sample_count]
  if (latency_ms[sample_count] > benchmark_max_latency[benchmark]) benchmark_max_latency[benchmark] = latency_ms[sample_count]

  if (latency_ms[sample_count] > max_latency_ms) {
    max_latency_ms = latency_ms[sample_count]
    slowest_sample_name = benchmark
  }
  if (min_latency_ms < 0 || latency_ms[sample_count] < min_latency_ms) {
    min_latency_ms = latency_ms[sample_count]
    fastest_sample_name = benchmark
  }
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
  overview = (overall == "PASS") ? "Benchmarks completed and captured latency samples for each measured backend operation." : "The benchmark run did not finish cleanly. Review the important output section."
  avg_sample_latency = (sample_count > 0) ? (total_latency_ms / sample_count) : 0

  for (i = 1; i <= benchmark_count; i++) {
    benchmark = benchmark_order[i]
    avg_latency[benchmark] = benchmark_latency_sum[benchmark] / benchmark_runs[benchmark]
    if (avg_latency[benchmark] > max_avg_latency) max_avg_latency = avg_latency[benchmark]

    family = operation_kind(benchmark)
    if (!(family in family_seen)) {
      family_seen[family] = 1
      family_order[++family_count] = family
      family_benchmarks[family] = 0
      family_samples[family] = 0
      family_latency_sum[family] = 0
      family_max_latency[family] = -1
      family_slowest_name[family] = benchmark
    }
    family_benchmarks[family]++
    family_samples[family] += benchmark_runs[benchmark]
    family_latency_sum[family] += avg_latency[benchmark]
    if (avg_latency[benchmark] > family_max_latency[family]) {
      family_max_latency[family] = avg_latency[benchmark]
      family_slowest_name[family] = benchmark
    }
  }

  print "<!doctype html>"
  print "<html lang=\"en\">"
  print "<head>"
  print "  <meta charset=\"utf-8\">"
  print "  <meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">"
  print "  <title>Performance Report</title>"
  print "  <style>"
  print "    :root { color-scheme: light dark; }"
  print "    body { font-family: Inter, Arial, sans-serif; margin: 0; background: #0f172a; color: #e5eefb; line-height: 1.45; }"
  print "    .page { width: min(1120px, calc(100% - 48px)); margin: 0 auto; padding: 30px 0 48px; }"
  print "    h1, h2 { margin: 0 0 10px; letter-spacing: 0; }"
  print "    h1 { font-size: clamp(1.8rem, 3vw, 2.7rem); line-height: 1.05; }"
  print "    h2 { font-size: clamp(1.1rem, 2vw, 1.45rem); }"
  print "    p { margin: 0 0 12px; color: #c7d2e3; }"
  print "    .lede { max-width: 900px; font-size: 1rem; color: #d8e1ef; }"
  print "    .summary, .evidence { display: grid; grid-template-columns: repeat(auto-fit, minmax(190px, 1fr)); gap: 12px; margin: 20px 0 22px; }"
  print "    .metric, .panel { background: #111827; border: 1px solid #263247; border-radius: 8px; box-shadow: 0 18px 44px rgba(2, 6, 23, 0.22); }"
  print "    .metric { padding: 14px; min-height: 104px; }"
  print "    .metric strong { display: block; font-size: clamp(1.08rem, 2vw, 1.55rem); color: #f8fafc; overflow-wrap: anywhere; }"
  print "    .metric strong.small { font-size: clamp(0.95rem, 1.5vw, 1.1rem); line-height: 1.35; }"
  print "    .metric p { margin: 8px 0 0; font-size: 0.88rem; }"
  print "    .metric span { color: #94a3b8; font-size: 0.92rem; }"
  print "    .metric.pass { border-color: rgba(52,211,153,0.55); }"
  print "    .metric.warn { border-color: rgba(251,191,36,0.65); }"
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
  print "    td small { display: block; color: #9aa8bd; margin-top: 2px; }"
  print "    tr.pass td:first-child, .status.pass { color: #86efac; }"
  print "    tr.fail td:first-child, .status.fail { color: #fca5a5; }"
  print "    pre { background: #0f172a; border: 1px solid #334155; border-radius: 8px; padding: 14px; overflow: auto; white-space: pre-wrap; }"
  print "    .muted { color: #94a3b8; }"
  print "    @media (max-width: 780px) { .section-head { display: block; } .section-head p { text-align: left; max-width: none; } }"
  print "  </style>"
  print "</head>"
  print "<body>"
  print "<main class=\"page\">"
  printf "  <div class=\"badge %s\">%s</div>\n", tolower(overall), overall
  printf "  <h1>%s Backend Benchmark Evidence</h1>\n", html_escape(suite_title)
  printf "  <p class=\"lede\">%s</p>\n", html_escape(overview)
  printf "  <p>Generated %s</p>\n", html_escape(generated_at)

  slowest_name = (benchmark_count > 0) ? benchmark_order[1] : "n/a"
  slowest_avg = -1
  fastest_name = (benchmark_count > 0) ? benchmark_order[1] : "n/a"
  fastest_avg = -1
  for (i = 1; i <= benchmark_count; i++) {
    benchmark = benchmark_order[i]
    if (slowest_avg < avg_latency[benchmark]) {
      slowest_avg = avg_latency[benchmark]
      slowest_name = benchmark
    }
    if (fastest_avg < 0 || avg_latency[benchmark] < fastest_avg) {
      fastest_avg = avg_latency[benchmark]
      fastest_name = benchmark
    }
  }

  print "  <section class=\"summary\">"
  printf "    <div class=\"metric\"><strong>%d</strong><span>Benchmark samples</span></div>\n", sample_count
  printf "    <div class=\"metric\"><strong>%d</strong><span>Operations measured</span></div>\n", benchmark_count
  printf "    <div class=\"metric\"><strong>%.3f ms</strong><span>Average sample latency</span></div>\n", avg_sample_latency
  printf "    <div class=\"metric\"><strong>%.3f ms</strong><span>Slowest sample latency</span></div>\n", max_latency_ms
  printf "    <div class=\"metric\"><strong class=\"small\">%s</strong><span>Slowest average operation</span></div>\n", html_escape(slowest_name)
  printf "    <div class=\"metric\"><strong class=\"small\">%s</strong><span>Fastest average operation</span></div>\n", html_escape(fastest_name)
  print "  </section>"

  print "  <section class=\"evidence\">"
  printf "    <div class=\"metric pass\"><span>What this proves</span><strong>Latency is measured</strong><p>%d backend operation samples were captured across %d API workflow variants.</p></div>\n", sample_count, benchmark_count
  printf "    <div class=\"metric pass\"><span>Latency signal</span><strong>%.3f ms avg</strong><p>The slowest average operation was %s.</p></div>\n", slowest_avg, html_escape(slowest_name)
  printf "    <div class=\"metric warn\"><span>Evidence limit</span><strong>Microbenchmark</strong><p>Use these numbers for regression trends, not production capacity or concurrent-load claims.</p></div>\n"
  print "  </section>"

  print_family_table()

  print "  <section class=\"panel\">"
  print "    <div class=\"section-head\"><div><span>operation-level evidence</span><h2>Benchmark Summary</h2></div><p>Latency-focused view of each measured backend operation.</p></div>"
  print "    <table>"
  print "      <thead><tr><th>Operation</th><th>Runs</th><th>Average latency</th><th>Fastest sample</th><th>Slowest sample</th></tr></thead>"
  print "      <tbody>"
  for (i = 1; i <= benchmark_count; i++) {
    benchmark = benchmark_order[i]
    printf "        <tr class=\"pass\"><td>%s</td><td>%d</td><td>%.3f ms</td><td>%.3f ms</td><td>%.3f ms</td></tr>\n", html_escape(benchmark), benchmark_runs[benchmark], avg_latency[benchmark], benchmark_min_latency[benchmark], benchmark_max_latency[benchmark]
  }
  print "      </tbody>"
  print "    </table>"
  print "  </section>"

  print_bar_chart()
  print_scatter_chart()

  print "  <section class=\"panel\">"
  print "    <div class=\"section-head\"><div><span>raw latency evidence</span><h2>All Latency Samples</h2></div><p>Repeated samples are useful for spotting noisy runs and outliers.</p></div>"
  print "    <table>"
  print "      <thead><tr><th>#</th><th>Operation</th><th>Latency</th></tr></thead>"
  print "      <tbody>"
  for (i = 1; i <= sample_count; i++) {
    printf "        <tr class=\"pass\"><td>%d</td><td>%s</td><td>%.3f ms</td></tr>\n", i, html_escape(sample_name[i]), latency_ms[i]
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
  print "</main>"
  print "</body>"
  print "</html>"
}
' "$input_file" > "$output_html"

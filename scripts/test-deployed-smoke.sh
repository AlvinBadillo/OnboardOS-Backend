#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'EOF'
Run read-only smoke and contract checks against a deployed OnboardOS backend.

Required:
  REMOTE_API_BASE_URL or DEPLOYED_API_BASE_URL or API_BASE_URL

Optional credential overrides:
  REMOTE_ADMIN_EMAIL / REMOTE_ADMIN_PASSWORD
  REMOTE_MANAGER_EMAIL / REMOTE_MANAGER_PASSWORD
  REMOTE_CLIENT_ADMIN_EMAIL / REMOTE_CLIENT_ADMIN_PASSWORD
  REMOTE_CLIENT_MEMBER_EMAIL / REMOTE_CLIENT_MEMBER_PASSWORD
  REMOTE_DEMO_PASSWORD

Optional reporting:
  REMOTE_SMOKE_REPORT_HTML      Output HTML report path
                                default: tmp/test-reports/deployed-smoke-latest.html
  REMOTE_ENDPOINT_BUDGET_MS     Soft timing budget logged by tests, default: 2000

Optional mutation coverage:
  REMOTE_SMOKE_MUTATIONS=1      Also create, verify, authenticate, and soft-delete
                                a disposable remote-smoke client_member user.

Examples:
  REMOTE_API_BASE_URL=https://api.example.com ./scripts/test-deployed-smoke.sh
  DEPLOYED_API_BASE_URL=https://api.example.com REMOTE_DEMO_PASSWORD=... ./scripts/test-deployed-smoke.sh
  REMOTE_API_BASE_URL=https://api.example.com REMOTE_SMOKE_MUTATIONS=1 ./scripts/test-deployed-smoke.sh
EOF
}

if [[ "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
  usage
  exit 0
fi

base_url="${REMOTE_API_BASE_URL:-${DEPLOYED_API_BASE_URL:-${API_BASE_URL:-}}}"
if [[ -z "${base_url// }" ]]; then
  usage >&2
  echo >&2
  echo "missing remote backend URL: set REMOTE_API_BASE_URL, DEPLOYED_API_BASE_URL, or API_BASE_URL" >&2
  exit 2
fi
export REMOTE_API_BASE_URL="$base_url"

report_html="${REMOTE_SMOKE_REPORT_HTML:-tmp/test-reports/deployed-smoke-latest.html}"

./scripts/test-pretty.sh \
  --report-html "$report_html" \
  -v \
  ./testing/remote_smoke \
  -count=1 \
  "$@"

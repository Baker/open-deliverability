#!/usr/bin/env bash
# Join the four cleanup sections into one Actions run summary.
set -euo pipefail

REPORTS="${CLEANUP_REPORTS:-cleanup-reports}"
SUMMARY="${GITHUB_STEP_SUMMARY:-}"

section() {
  local result="$1"
  local file="$2"
  local title="$3"
  if [ -f "${file}" ]; then
    printf '%s\n\n' "$(cat "${file}")"
    return
  fi
  case "${result}" in
    skipped)
      printf '## %s\n\nSkipped.\n\n' "${title}"
      ;;
    failure)
      printf '## %s\n\nThe cleanup job failed before it wrote a report.\n\n' "${title}"
      ;;
    *)
      printf '## %s\n\nNo report (job result: %s).\n\n' "${title}" "${result}"
      ;;
  esac
}

report=$(
  printf '# Cleanup\n\n'
  section "${ARTIFACTS_RESULT:-}" "${REPORTS}/cleanup-summary-artifacts/artifacts.md" "Workflow artifacts"
  section "${CACHES_RESULT:-}" "${REPORTS}/cleanup-summary-caches/caches.md" "Action caches"
  section "${BRANCHES_RESULT:-}" "${REPORTS}/cleanup-summary-branches/branches.md" "Branches"
  section "${DEPLOYMENTS_RESULT:-}" "${REPORTS}/cleanup-summary-deployments/deployments.md" "Deployments"
)

printf '%s\n' "${report}"
if [ -n "${SUMMARY}" ]; then
  printf '%s\n' "${report}" > "${SUMMARY}"
fi

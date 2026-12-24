#!/usr/bin/env bash
# Delete old GitHub deployment records for a repository.
# Keeps the KEEP newest records in each environment.
# Runs from the nightly cleanup-artifacts workflow.
set -euo pipefail

REPO="${REPO:?REPO is required}"
KEEP="${KEEP:-3}"
DRY_RUN="${DRY_RUN:-true}"
ENV_FILTER="${ENV_FILTER:-}"

if ! command -v jq >/dev/null 2>&1; then
  echo "jq is required" >&2
  exit 1
fi

if ! command -v curl >/dev/null 2>&1; then
  echo "curl is required" >&2
  exit 1
fi

# shellcheck source=github-api.sh
source "$(dirname "$0")/github-api.sh"

export GH_TOKEN="${GH_TOKEN:-${GITHUB_TOKEN:-}}"
if [ -z "${GH_TOKEN}" ]; then
  echo "GH_TOKEN or GITHUB_TOKEN is required" >&2
  exit 1
fi

if ! [[ "${KEEP}" =~ ^[0-9]+$ ]]; then
  echo "KEEP must be a non-negative integer (got: ${KEEP})" >&2
  exit 1
fi

case "${DRY_RUN}" in
  true | TRUE | True | 1) dry=1 ;;
  false | FALSE | False | 0) dry=0 ;;
  *)
    echo "DRY_RUN must be true or false (got: ${DRY_RUN})" >&2
    exit 1
    ;;
esac

path="repos/${REPO}/deployments"
if [ -n "${ENV_FILTER}" ]; then
  enc_env=$(jq -nr --arg env "${ENV_FILTER}" '$env | @uri')
  path="${path}?environment=${enc_env}"
fi

deployments=$(github_api_pages "${path}") || exit 1
total=$(jq 'length' <<<"${deployments}")

scope="all environments"
if [ -n "${ENV_FILTER}" ]; then
  scope="environment ${ENV_FILTER}"
fi

if [ "${total}" -eq 0 ]; then
  echo "No deployments found for ${scope}."
  emit_cleanup_summary "Deployments" "No deployment records for ${scope}."
  exit 0
fi

echo "Found ${total} deployment(s) for ${scope}."

# Newest KEEP per environment stay. The rest are candidates.
to_delete=$(
  jq -c --argjson keep "${KEEP}" '
    group_by(.environment)
    | map(sort_by(.created_at) | reverse | .[$keep:])
    | add // []
  ' <<<"${deployments}"
)
del_count=$(jq 'length' <<<"${to_delete}")
kept=$(( total - del_count ))
echo "Keeping up to ${KEEP} newest per environment (${kept} kept); candidate deletions: ${del_count}"

if [ "${del_count}" -eq 0 ]; then
  emit_cleanup_summary "Deployments" "Found ${total} deployment(s) for ${scope}. Kept ${kept}. Nothing to delete."
  exit 0
fi

rows=""
deleted=0
failed=0
while IFS= read -r row; do
  [ -z "${row}" ] && continue
  id=$(jq -r '.id' <<<"${row}")
  env_name=$(jq -r '.environment' <<<"${row}")
  sha=$(jq -r '.sha' <<<"${row}")
  ref=$(jq -r '.ref // ""' <<<"${row}")
  created=$(jq -r '.created_at' <<<"${row}")
  description=$(jq -r '.description // ""' <<<"${row}")
  creator=$(jq -r '.creator.login // ""' <<<"${row}")
  short="${sha:0:7}"
  echo "Target: id=${id} env=${env_name} sha=${short} ref=${ref} created=${created} creator=${creator} description=${description}"

  result="would delete"
  if [ "${dry}" -eq 0 ]; then
    github_api_json POST "repos/${REPO}/deployments/${id}/statuses" '{"state":"inactive"}' >/dev/null \
      || echo "Warning: failed to mark deployment ${id} inactive" >&2
    if github_api DELETE "repos/${REPO}/deployments/${id}" >/dev/null; then
      deleted=$(( deleted + 1 ))
      result="deleted"
    else
      echo "Warning: failed to delete deployment ${id}" >&2
      failed=$(( failed + 1 ))
      result="failed"
    fi
  else
    deleted=$(( deleted + 1 ))
  fi

  rows="${rows}| $(md_cell "${env_name}") | $(md_cell "${short}") | $(md_cell "${ref}") | $(md_cell "${created}") | $(md_cell "${creator}") | $(md_cell "${description}") | ${id} | ${result} |"$'\n'
done < <(jq -c '.[]' <<<"${to_delete}")

if [ "${dry}" -eq 1 ]; then
  intro="Dry run for ${scope}. Found ${total}, kept ${kept}, would delete ${deleted}. Nothing was deleted."
else
  intro="Found ${total} deployment(s) for ${scope}. Kept ${kept}. Deleted ${deleted}. Failed ${failed}."
fi

emit_cleanup_summary "Deployments" "${intro}" \
  "| Environment | SHA | Ref | Created | Creator | Description | ID | Result |"$'\n'"| --- | --- | --- | --- | --- | --- | --- | --- |" \
  "${rows}"

if [ "${failed}" -gt 0 ]; then
  exit 1
fi

#!/usr/bin/env bash
# Delete old GitHub Actions workflow artifacts for a repository.
# Intended for workflow_dispatch / scheduled CI maintenance (see cleanup-artifacts.yml).
set -euo pipefail

REPO="${REPO:?REPO is required}"
KEEP="${KEEP:-2}"
DRY_RUN="${DRY_RUN:-true}"
ARTIFACT_NAME_FILTER="${ARTIFACT_NAME_FILTER:-}"
MAX_AGE_DAYS="${MAX_AGE_DAYS:-12}"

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

if [ -n "${MAX_AGE_DAYS}" ] && ! [[ "${MAX_AGE_DAYS}" =~ ^[0-9]+$ ]]; then
  echo "MAX_AGE_DAYS must be a non-negative integer when set (got: ${MAX_AGE_DAYS})" >&2
  exit 1
fi

cutoff_epoch=""
if [ -n "${MAX_AGE_DAYS}" ] && [ "${MAX_AGE_DAYS}" -gt 0 ]; then
  cutoff_epoch=$(( $(date -u +%s) - MAX_AGE_DAYS * 86400 ))
fi

PER_PAGE=100
PAGE=1
artifacts_json="[]"

while :; do
  resp=$(github_api GET "repos/${REPO}/actions/artifacts?per_page=${PER_PAGE}&page=${PAGE}")
  # List artifacts API returns { total_count, artifacts: [...] }, not a bare array.
  page_artifacts=$(echo "$resp" | jq '.artifacts // []')
  count=$(echo "$page_artifacts" | jq 'length')
  artifacts_json=$(jq -s 'add' <(echo "$artifacts_json") <(echo "$page_artifacts"))
  if [ "$count" -lt "$PER_PAGE" ]; then
    break
  fi
  PAGE=$(( PAGE + 1 ))
done

total=$(echo "$artifacts_json" | jq 'length')
if [ "$total" -eq 0 ]; then
  echo "No artifacts found; nothing to do."
  emit_cleanup_summary "Workflow artifacts" "No workflow artifacts found."
  exit 0
fi

filtered_json="$artifacts_json"
if [ -n "${ARTIFACT_NAME_FILTER}" ]; then
  filtered_json=$(echo "$artifacts_json" | jq --arg pat "$ARTIFACT_NAME_FILTER" '[.[] | select(.name | test($pat))]')
fi

filtered_total=$(echo "$filtered_json" | jq 'length')
echo "Found ${total} artifact(s) total; ${filtered_total} after name filter${ARTIFACT_NAME_FILTER:+ (pattern: ${ARTIFACT_NAME_FILTER})}"

if [ "$filtered_total" -eq 0 ]; then
  echo "No matching artifacts; nothing to do."
  emit_cleanup_summary "Workflow artifacts" "Found ${total} artifact(s). None matched the name filter${ARTIFACT_NAME_FILTER:+ \`${ARTIFACT_NAME_FILTER}\`}."
  exit 0
fi

# Per artifact name: keep the KEEP newest; optionally also drop anything older than MAX_AGE_DAYS.
to_delete=$(
  echo "$filtered_json" | jq -c --argjson keep "$KEEP" --arg cutoff "$cutoff_epoch" '
    def epoch($ts): ($ts | sub("\\.[0-9]+Z$"; "Z") | fromdateiso8601);
    group_by(.name)
    | map(
        sort_by(.created_at) | reverse
        | to_entries
        | map(
            . as $entry
            | ($entry.key >= $keep) as $over_keep
            | (
                if ($cutoff | length) > 0 then
                  (epoch($entry.value.created_at) < ($cutoff | tonumber))
                else
                  false
                end
              ) as $over_age
            | select($over_keep or $over_age) | $entry.value
          )
      )
    | add // []
  '
)

del_count=$(echo "$to_delete" | jq 'length')
kept=$(( filtered_total - del_count ))
echo "Keeping up to ${KEEP} newest per artifact name; candidate deletions: ${del_count}"
if [ "$del_count" -eq 0 ]; then
  echo "Nothing to delete."
  emit_cleanup_summary "Workflow artifacts" "Found ${filtered_total} matching artifact(s). Kept ${kept}. Nothing to delete."
  exit 0
fi

deleted=0
failed=0
freed=0
rows=""
while IFS= read -r row; do
  [ -z "$row" ] && continue
  id=$(echo "$row" | jq -r '.id')
  name=$(echo "$row" | jq -r '.name')
  created=$(echo "$row" | jq -r '.created_at')
  size=$(echo "$row" | jq -r '.size_in_bytes')
  echo "Target: id=${id} name=${name} size=${size}B created=${created}"
  if [[ "${size}" =~ ^[0-9]+$ ]]; then
    freed=$(( freed + size ))
  else
    size=0
  fi

  result="would delete"
  if [ "$DRY_RUN" != "true" ]; then
    if github_api DELETE "repos/${REPO}/actions/artifacts/${id}" >/dev/null; then
      deleted=$(( deleted + 1 ))
      result="deleted"
    else
      echo "Warning: failed to delete artifact ${id}" >&2
      failed=$(( failed + 1 ))
      result="failed"
    fi
  else
    deleted=$(( deleted + 1 ))
  fi
  rows="${rows}| $(md_cell "${name}") | $(format_bytes "${size}") | $(md_cell "${created}") | ${id} | ${result} |"$'\n'
done < <(echo "$to_delete" | jq -c '.[]')

age_note=""
if [ -n "${MAX_AGE_DAYS}" ] && [ "${MAX_AGE_DAYS}" -gt 0 ]; then
  age_note=" Also dropping anything older than ${MAX_AGE_DAYS} day(s)."
fi

if [ "$DRY_RUN" = "true" ]; then
  intro="Dry run. Found ${filtered_total} matching artifact(s), kept ${kept}, would delete ${deleted} ($(format_bytes "${freed}")).${age_note} Nothing was deleted."
else
  intro="Found ${filtered_total} matching artifact(s). Kept ${kept}. Deleted ${deleted} ($(format_bytes "${freed}")). Failed ${failed}.${age_note}"
fi

emit_cleanup_summary "Workflow artifacts" "${intro}" \
  $'| Name | Size | Created | ID | Result |\n| --- | --- | --- | --- | --- |' \
  "${rows}"

if [ "$DRY_RUN" != "true" ] && [ "$failed" -gt 0 ]; then
  exit 1
fi

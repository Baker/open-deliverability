#!/usr/bin/env bash
# Delete stale GitHub Actions dependency caches for a repository.
set -euo pipefail

REPO="${REPO:?REPO is required}"
KEEP="${KEEP:-2}"
DRY_RUN="${DRY_RUN:-true}"
CACHE_KEY_FILTER="${CACHE_KEY_FILTER:-}"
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

if ! [[ "${MAX_AGE_DAYS}" =~ ^[0-9]+$ ]]; then
  echo "MAX_AGE_DAYS must be a non-negative integer (got: ${MAX_AGE_DAYS})" >&2
  exit 1
fi

cutoff_epoch=$(( $(date -u +%s) - MAX_AGE_DAYS * 86400 ))

PER_PAGE=100
PAGE=1
caches_json="[]"

while :; do
  resp=$(github_api GET "repos/${REPO}/actions/caches?per_page=${PER_PAGE}&page=${PAGE}")
  page_caches=$(echo "$resp" | jq '.actions_caches // []')
  count=$(echo "$page_caches" | jq 'length')
  caches_json=$(jq -s 'add' <(echo "$caches_json") <(echo "$page_caches"))
  if [ "$count" -lt "$PER_PAGE" ]; then
    break
  fi
  PAGE=$(( PAGE + 1 ))
done

total=$(echo "$caches_json" | jq 'length')
if [ "$total" -eq 0 ]; then
  echo "No action caches found; nothing to do."
  emit_cleanup_summary "Action caches" "No dependency caches found."
  exit 0
fi

filtered_json="$caches_json"
if [ -n "${CACHE_KEY_FILTER}" ]; then
  filtered_json=$(echo "$caches_json" | jq --arg pat "$CACHE_KEY_FILTER" '[.[] | select(.key | test($pat))]')
fi

filtered_total=$(echo "$filtered_json" | jq 'length')
echo "Found ${total} cache entr(ies) total; ${filtered_total} after key filter${CACHE_KEY_FILTER:+ (pattern: ${CACHE_KEY_FILTER})}"

if [ "$filtered_total" -eq 0 ]; then
  echo "No matching caches; nothing to do."
  emit_cleanup_summary "Action caches" "Found ${total} cache entr(ies). None matched the key filter${CACHE_KEY_FILTER:+ \`${CACHE_KEY_FILTER}\`}."
  exit 0
fi

to_delete=$(
  echo "$filtered_json" | jq -c --argjson keep "$KEEP" --argjson cutoff "$cutoff_epoch" '
    def epoch($ts): ($ts | sub("\\.[0-9]+Z$"; "Z") | fromdateiso8601);
    group_by(.key)
    | map(
        sort_by(.last_accessed_at) | reverse
        | to_entries
        | map(
            . as $entry
            | ($entry.key >= $keep) as $over_keep
            | (epoch($entry.value.last_accessed_at) < $cutoff) as $over_age
            | select($over_keep or $over_age) | $entry.value
          )
      )
    | add // []
  '
)

del_count=$(echo "$to_delete" | jq 'length')
kept=$(( filtered_total - del_count ))
echo "Keeping up to ${KEEP} newest per cache key; also pruning entries idle > ${MAX_AGE_DAYS} day(s); candidate deletions: ${del_count}"
if [ "$del_count" -eq 0 ]; then
  echo "Nothing to delete."
  emit_cleanup_summary "Action caches" "Found ${filtered_total} matching cache entr(ies). Kept ${kept}. Nothing to delete."
  exit 0
fi

deleted=0
failed=0
freed=0
rows=""
while IFS= read -r row; do
  [ -z "$row" ] && continue
  id=$(echo "$row" | jq -r '.id')
  key=$(echo "$row" | jq -r '.key')
  ref=$(echo "$row" | jq -r '.ref')
  last=$(echo "$row" | jq -r '.last_accessed_at')
  size=$(echo "$row" | jq -r '.size_in_bytes')
  echo "Target: id=${id} key=${key} ref=${ref} size=${size}B last_accessed=${last}"
  if [[ "${size}" =~ ^[0-9]+$ ]]; then
    freed=$(( freed + size ))
  else
    size=0
  fi

  result="would delete"
  if [ "$DRY_RUN" != "true" ]; then
    if github_api DELETE "repos/${REPO}/actions/caches/${id}" >/dev/null; then
      deleted=$(( deleted + 1 ))
      result="deleted"
    else
      echo "Warning: failed to delete cache ${id}" >&2
      failed=$(( failed + 1 ))
      result="failed"
    fi
  else
    deleted=$(( deleted + 1 ))
  fi
  rows="${rows}| $(md_cell "${key}") | $(md_cell "${ref}") | $(format_bytes "${size}") | $(md_cell "${last}") | ${id} | ${result} |"$'\n'
done < <(echo "$to_delete" | jq -c '.[]')

if [ "$DRY_RUN" = "true" ]; then
  intro="Dry run. Found ${filtered_total} matching cache entr(ies), kept ${kept}, would delete ${deleted} ($(format_bytes "${freed}")). Idle cutoff is ${MAX_AGE_DAYS} day(s). Nothing was deleted."
else
  intro="Found ${filtered_total} matching cache entr(ies). Kept ${kept}. Deleted ${deleted} ($(format_bytes "${freed}")). Failed ${failed}. Idle cutoff is ${MAX_AGE_DAYS} day(s)."
fi

emit_cleanup_summary "Action caches" "${intro}" \
  $'| Key | Ref | Size | Last accessed | ID | Result |\n| --- | --- | --- | --- | --- | --- |' \
  "${rows}"

if [ "$DRY_RUN" != "true" ] && [ "$failed" -gt 0 ]; then
  exit 1
fi

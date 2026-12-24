#!/usr/bin/env bash
# Delete branches that do not head an open pull request.
# Keeps the default branch, the branch this workflow checked out, pull request
# base branches, and any branch GitHub marks protected.
# Runs from the nightly cleanup-artifacts workflow. DRY_RUN defaults to true
# so a local run does not delete anything.
set -euo pipefail

REPO="${REPO:?REPO is required}"
DRY_RUN="${DRY_RUN:-true}"
CURRENT_REF="${CURRENT_REF:-}"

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

GH_TOKEN="${GH_TOKEN:-${GITHUB_TOKEN:-}}"
export GH_TOKEN
if [ -z "${GH_TOKEN}" ]; then
  echo "GH_TOKEN or GITHUB_TOKEN is required" >&2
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

if [ "${dry}" -eq 1 ]; then
  echo "Dry run: branches will be listed, not deleted."
else
  echo "Deleting branches that have no open pull request."
fi

default_branch=$(
  github_api GET "repos/${REPO}" | jq -r '.default_branch'
) || exit 1
if [ -z "${default_branch}" ] || [ "${default_branch}" = "null" ]; then
  echo "Could not read the default branch for ${REPO}" >&2
  exit 1
fi

branches=$(github_api_pages "repos/${REPO}/branches") || exit 1
pulls=$(github_api_pages "repos/${REPO}/pulls?state=open") || exit 1

keep=$(
  jq -n \
    --arg repo "${REPO}" \
    --arg default "${default_branch}" \
    --arg current "${CURRENT_REF}" \
    --argjson pulls "${pulls}" \
    '
      [ $default, $current ]
      + [ $pulls[] | select(.head.repo.full_name == $repo) | .head.ref ]
      + [ $pulls[] | .base.ref ]
      | map(select(. != null and length > 0))
      | unique
    '
)

# Unprotected names that are not in keep. Protected branches are reported, not deleted.
to_delete=$(
  jq -r \
    --argjson keep "${keep}" \
    '
      [ .[]
        | select(.protected | not)
        | select(.name as $name | $keep | index($name) | not)
        | .name
      ]
      | .[]
    ' <<<"${branches}"
)
protected_skipped=$(
  jq -r \
    --argjson keep "${keep}" \
    '
      [ .[]
        | select(.protected)
        | select(.name as $name | $keep | index($name) | not)
        | .name
      ]
      | .[]
    ' <<<"${branches}"
)

echo "Default branch: ${default_branch}"
echo "Open pull requests: $(jq 'length' <<<"${pulls}")"
echo "Keeping: $(jq -r 'join(", ")' <<<"${keep}")"

while IFS= read -r branch; do
  [ -z "${branch}" ] && continue
  echo "Skipping protected branch ${branch}"
done <<<"${protected_skipped}"

deleted=0
failed=0
skipped=0
rows=""
while IFS= read -r branch; do
  [ -z "${branch}" ] && continue
  if [ "${dry}" -eq 1 ]; then
    echo "Would delete ${branch}"
    deleted=$((deleted + 1))
    rows="${rows}| $(md_cell "${branch}") | would delete |"$'\n'
    continue
  fi

  encoded=$(jq -nr --arg name "${branch}" '$name | @uri')
  if github_api DELETE "repos/${REPO}/git/refs/heads/${encoded}" >/dev/null; then
    echo "Deleted ${branch}"
    deleted=$((deleted + 1))
    rows="${rows}| $(md_cell "${branch}") | deleted |"$'\n'
  elif [ "${GITHUB_API_STATUS}" = "403" ] || [ "${GITHUB_API_STATUS}" = "422" ]; then
    echo "Skipped ${branch} (${GITHUB_API_STATUS})"
    skipped=$((skipped + 1))
    rows="${rows}| $(md_cell "${branch}") | skipped (${GITHUB_API_STATUS}) |"$'\n'
  else
    echo "Failed to delete ${branch} (${GITHUB_API_STATUS})" >&2
    failed=$((failed + 1))
    rows="${rows}| $(md_cell "${branch}") | failed (${GITHUB_API_STATUS}) |"$'\n'
  fi
done <<<"${to_delete}"

while IFS= read -r branch; do
  [ -z "${branch}" ] && continue
  rows="${rows}| $(md_cell "${branch}") | skipped (protected) |"$'\n'
done <<<"${protected_skipped}"

kept_list=$(jq -r 'join(", ")' <<<"${keep}")
open_prs=$(jq 'length' <<<"${pulls}")
if [ "${dry}" -eq 1 ]; then
  intro="Dry run. Default branch \`${default_branch}\`. Open pull requests: ${open_prs}. Keeping: ${kept_list}. Would delete ${deleted}. Nothing was deleted."
else
  intro="Default branch \`${default_branch}\`. Open pull requests: ${open_prs}. Keeping: ${kept_list}. Deleted ${deleted}. Skipped ${skipped}. Failed ${failed}."
fi

header=""
if [ -n "${rows}" ]; then
  header=$'| Branch | Result |\n| --- | --- |'
fi
emit_cleanup_summary "Branches" "${intro}" "${header}" "${rows}"

if [ "${failed}" -gt 0 ]; then
  echo "${failed} branch delete(s) failed." >&2
  exit 1
fi

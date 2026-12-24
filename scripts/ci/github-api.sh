#!/usr/bin/env bash
# GitHub REST helper for CI cleanup scripts. These jobs only need a token and curl.
github_api() {
  local method="$1"
  local path="$2"
  local body code
  body=$(mktemp)
  code=$(
    curl -sS -o "${body}" -w '%{http_code}' -X "${method}" \
      -H "Authorization: Bearer ${GH_TOKEN}" \
      -H "Accept: application/vnd.github+json" \
      -H "X-GitHub-Api-Version: 2022-11-28" \
      "https://api.github.com/${path}"
  )
  export GITHUB_API_STATUS="${code}"
  if [ "${code}" -lt 200 ] || [ "${code}" -ge 300 ]; then
    echo "GitHub API ${method} ${path} failed (${code}): $(jq -r '.message // .' "${body}")" >&2
    rm -f "${body}"
    return 1
  fi
  cat "${body}"
  rm -f "${body}"
}

# POST or PATCH a JSON body. Same success rules as github_api.
github_api_json() {
  local method="$1"
  local path="$2"
  local payload="$3"
  local body code
  body=$(mktemp)
  code=$(
    curl -sS -o "${body}" -w '%{http_code}' -X "${method}" \
      -H "Authorization: Bearer ${GH_TOKEN}" \
      -H "Accept: application/vnd.github+json" \
      -H "Content-Type: application/json" \
      -H "X-GitHub-Api-Version: 2022-11-28" \
      -d "${payload}" \
      "https://api.github.com/${path}"
  )
  export GITHUB_API_STATUS="${code}"
  if [ "${code}" -lt 200 ] || [ "${code}" -ge 300 ]; then
    echo "GitHub API ${method} ${path} failed (${code}): $(jq -r '.message // .' "${body}")" >&2
    rm -f "${body}"
    return 1
  fi
  cat "${body}"
  rm -f "${body}"
}

# One markdown section in the job log. CLEANUP_REPORT saves it for the
# workflow's single summary job.
emit_cleanup_summary() {
  local title="$1"
  local intro="$2"
  local header="${3:-}"
  local rows="${4:-}"
  local block
  block=$(printf '## %s\n\n%s\n' "${title}" "${intro}")
  if [ -n "${header}" ] && [ -n "${rows}" ]; then
    block=$(printf '%s\n\n%s\n%s\n' "${block}" "${header}" "${rows}")
  fi
  printf '\n%s\n' "${block}"
  if [ -n "${CLEANUP_REPORT:-}" ]; then
    printf '%s\n' "${block}" > "${CLEANUP_REPORT}"
  fi
}

md_cell() {
  printf '%s' "$1" | tr '\r\n' '  ' | sed 's/|/\\|/g'
}

format_bytes() {
  local n="${1:-0}"
  if ! [[ "${n}" =~ ^[0-9]+$ ]]; then
    printf '0 B'
    return
  fi
  awk -v n="${n}" 'BEGIN {
    split("B KB MB GB TB", u)
    i = 1
    while (n >= 1024 && i < 5) { n /= 1024; i++ }
    if (i == 1) printf "%d %s", n, u[i]
    else printf "%.1f %s", n, u[i]
  }'
}

# Every page of a list endpoint. path may already include a query string.
github_api_pages() {
  local path="$1"
  local page=1
  local acc="[]"
  local sep="?"
  local resp count
  case "${path}" in
    *\?*) sep="&" ;;
  esac
  while :; do
    resp=$(github_api GET "${path}${sep}per_page=100&page=${page}") || return 1
    if ! jq -e 'type == "array"' <<<"${resp}" >/dev/null; then
      echo "GitHub API GET ${path} did not return a list" >&2
      return 1
    fi
    count=$(jq 'length' <<<"${resp}")
    acc=$(jq -s '.[0] + .[1]' <(printf '%s' "${acc}") <(printf '%s' "${resp}"))
    if [ "${count}" -lt 100 ]; then
      break
    fi
    page=$((page + 1))
  done
  printf '%s' "${acc}"
}

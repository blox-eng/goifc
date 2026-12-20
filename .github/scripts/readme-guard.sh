#!/usr/bin/env bash
# Checks README.md against the rules in AGENTS.md, section "The README":
# under 200 lines, and the required level-2 headings in their fixed order.
set -euo pipefail

file=${1:-README.md}
rule='(AGENTS.md, "The README")'
limit=199

# awk counts a last line that has no newline; wc -l does not.
lines=$(awk 'END { print NR }' "$file")
if (( lines > limit )); then
  echo "$file: $lines lines; the limit is $limit. Move reference to docs/ $rule." >&2
  exit 1
fi

required=(
  "## Choose your setup"
  "## Quickstart"
  "## Why goifc"
  "## What you get"
  "## Used by"
  "## Stability"
  "## Community and contributing"
  "## Security"
  "## License"
)

# A heading's line ending and trailing spaces do not change it. A "## " line
# inside a fenced code block is not a heading.
mapfile -t found < <(sed 's/[[:space:]]*$//' "$file" |
  awk '/^(```|~~~)/ { fence = !fence; next } !fence && /^## /')
i=0
for h in "${found[@]}"; do
  if (( i < ${#required[@]} )) && [[ $h == "${required[i]}" ]]; then
    i=$((i + 1))
  elif printf '%s\n' "${required[@]}" | grep -qxF -- "$h"; then
    i=-1 # a required heading out of its place
    break
  fi
done
if (( i < 0 )); then
  echo "$file: \"$h\" is out of order; the order is fixed $rule:" >&2
  printf '  %s\n' "${required[@]}" >&2
  exit 1
fi
if (( i < ${#required[@]} )); then
  echo "$file: \"${required[i]}\" missing or out of order; the order is fixed $rule:" >&2
  printf '  %s\n' "${required[@]}" >&2
  exit 1
fi

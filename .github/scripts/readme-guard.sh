#!/usr/bin/env bash
# Checks README.md against the rules in AGENTS.md, section "The README":
# under 200 lines, and the required level-2 headings in their fixed order.
set -euo pipefail

file=${1:-README.md}
rule='(AGENTS.md, "The README")'
limit=199

lines=$(wc -l < "$file")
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

# A heading's line ending and trailing spaces do not change it.
mapfile -t found < <(sed 's/[[:space:]]*$//' "$file" | grep -E '^## ' || true)
i=0
for h in "${found[@]}"; do
  if (( i < ${#required[@]} )) && [[ $h == "${required[i]}" ]]; then
    i=$((i + 1))
  fi
done
if (( i < ${#required[@]} )); then
  echo "$file: \"${required[i]}\" missing or out of order; the order is fixed $rule:" >&2
  printf '  %s\n' "${required[@]}" >&2
  exit 1
fi

#!/usr/bin/env bash
# Merge multiple JSON array files into one.
# Usage: bash merge-json.sh output.json input1.json input2.json ...
# Or:    bash merge-json.sh output.json inputs/*.json

set -e
OUTPUT="$1"
shift

echo "[" > "$OUTPUT"
first=true
for f in "$@"; do
  [ ! -f "$f" ] && continue
  # Strip outer [ ] and leading/trailing whitespace, append with comma
  content=$(cat "$f" | sed 's/^\s*\[//;s/\]\s*$//' | sed '/^\s*$/d')
  [ -z "$content" ] && continue
  if ! $first; then
    echo "," >> "$OUTPUT"
  fi
  first=false
  echo "$content" >> "$OUTPUT"
done
echo "]" >> "$OUTPUT"

echo "Merged into $OUTPUT"

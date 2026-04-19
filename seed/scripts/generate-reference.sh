#!/usr/bin/env bash
# =============================================================================
# generate-reference.sh
#
# Extracts product + variant data from fixture files and generates
# PRODUCT-VARIANT-REFERENCE{N}.md files for AI seeder prompts.
#
# Usage: bash seed/scripts/generate-reference.sh
# =============================================================================
set -e

FIXTURES_DIR="${1:-seed/fixtures}"
PRODUCTS_DIR="$FIXTURES_DIR/products"
VARIANTS_DIR="$FIXTURES_DIR/variants"
OUTPUT_DIR="$FIXTURES_DIR"

# Check dirs exist
if [ ! -d "$PRODUCTS_DIR" ] || [ ! -d "$VARIANTS_DIR" ]; then
  echo "Error: products/ or variants/ directory not found in $FIXTURES_DIR"
  exit 1
fi

# Count files
prod_files=$(ls "$PRODUCTS_DIR"/products*.json 2>/dev/null | wc -l)
echo "Found $prod_files product files"

# json_lines: flatten JSON array to one object per line
json_lines() {
  local content
  content=$(cat "$1" | tr -d '\n\r' | tr -s ' ')
  echo "$content" | awk '{gsub(/\}, *\{/, "}\n{"); gsub(/^\[ *\{/, "{"); gsub(/\} *\]$/, "}"); print}'
}

# Process each products{N}.json + variants{N}.json pair
for prod_file in "$PRODUCTS_DIR"/products*.json; do
  [ ! -f "$prod_file" ] && continue

  # Extract number from filename
  num=$(basename "$prod_file" | sed 's/products\([0-9]*\)\.json/\1/')
  variant_file="$VARIANTS_DIR/variants${num}.json"
  output_file="$OUTPUT_DIR/PRODUCT-VARIANT-REFERENCE${num}.md"

  echo "Processing products${num}.json + variants${num}.json..."

  # Build variant map: product_slug → list of variants
  declare -A VARIANT_MAP
  # Clear map
  for key in "${!VARIANT_MAP[@]}"; do unset "VARIANT_MAP[$key]"; done

  if [ -f "$variant_file" ]; then
    while IFS= read -r line; do
      pslug=$(echo "$line" | grep -o '"product_slug": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
      vname=$(echo "$line" | grep -o '"name": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
      padj=$(echo "$line" | grep -o '"price_adjustment": *[0-9]*' | grep -o '[0-9]*$')
      stock=$(echo "$line" | grep -o '"stock_quantity": *[0-9]*' | grep -o '[0-9]*$')
      [ -z "$pslug" ] && continue

      entry="$vname"
      if [ -n "$padj" ] && [ "$padj" != "0" ]; then
        entry="$entry (+Rp $padj)"
      fi

      if [ -n "${VARIANT_MAP[$pslug]}" ]; then
        VARIANT_MAP[$pslug]="${VARIANT_MAP[$pslug]}|$entry"
      else
        VARIANT_MAP[$pslug]="$entry"
      fi
    done < <(json_lines "$variant_file")
  fi

  # Generate markdown
  {
    echo "# Product & Variant Reference - Batch ${num}"
    echo ""
    echo "Gunakan file ini untuk generate \`transactions.json\` dan \`reviews.json\`."
    echo ""
    echo "**Rules:**"
    echo "- \`product_slug\` HARUS persis dari daftar di bawah"
    echo "- \`variant_name\` HARUS persis dari daftar variant"
    echo "- Jika produk \`(tidak ada variant)\`, gunakan \`variant_name: \"\"\`"
    echo ""
    echo "---"
    echo ""

    prod_count=0
    while IFS= read -r line; do
      slug=$(echo "$line" | grep -o '"slug": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
      price=$(echo "$line" | grep -o '"price": *[0-9]*' | grep -o '[0-9]*$')
      name=$(echo "$line" | grep -o '"name": *"[^"]*"' | sed 's/.*"\([^"]*\)"$/\1/')
      [ -z "$slug" ] && continue

      variants="${VARIANT_MAP[$slug]:-}"

      echo "### \`$slug\` — $name (Rp $price)"

      if [ -n "$variants" ]; then
        echo "$variants" | tr '|' '\n' | while read v; do
          echo "- \`$v\`"
        done
      else
        echo "- *(tidak ada variant)* → \`variant_name: \"\"\`"
      fi
      echo ""
      prod_count=$((prod_count + 1))
    done < <(json_lines "$prod_file")

    echo "---"
    echo "Total: $prod_count produk"
  } > "$output_file"

  prod_count=$(grep -c '###' "$output_file")
  variant_count=$(grep -c '^- `' "$output_file" || echo 0)
  echo "  → $output_file ($prod_count products, $variant_count variants)"
done

echo ""
echo "Done! Reference files generated in $OUTPUT_DIR/"

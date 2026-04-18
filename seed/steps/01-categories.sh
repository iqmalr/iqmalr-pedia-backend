# Step 1: Seed categories from L0-L3 JSON files via SQL.

CAT_DIR="$SEED_DIR/fixtures/categories"

existing=$(docker exec iqmalr-pedia-postgres-1 psql -U postgres -d product_db -t -c \
  "SELECT count(*) FROM categories;" 2>/dev/null | tr -d ' ' || echo "0")

if [ "$existing" -gt "10" ]; then
  ok "Categories already seeded ($existing found), skipping"
  return 0
fi

# Helper: insert categories from a JSON file.
insert_level() {
  local file="$1" level="$2"
  [ ! -f "$file" ] && return

  local values=""
  while IFS= read -r line; do
    name=$(echo "$line" | grep -o '"name":"[^"]*"' | cut -d'"' -f4)
    slug=$(echo "$line" | grep -o '"slug":"[^"]*"' | cut -d'"' -f4)
    desc=$(echo "$line" | grep -o '"description":"[^"]*"' | cut -d'"' -f4)
    parent=$(echo "$line" | grep -o '"parent_slug":"[^"]*"' | cut -d'"' -f4)
    sort=$(echo "$line" | grep -o '"sort_order":[0-9]*' | cut -d':' -f2)
    [ -z "$name" ] && continue
    name="${name//\'/\'\'}"
    desc="${desc//\'/\'\'}"
    if [ -z "$values" ]; then
      values="('$name','$slug','$desc','${parent:-}',${sort:-0})"
    else
      values="$values,('$name','$slug','$desc','${parent:-}',${sort:-0})"
    fi
  done < <(cat "$file" | tr -d '\n' | sed 's/},{/}\n{/g' | sed 's/^\[{/{/' | sed 's/}]$/}/')

  [ -z "$values" ] && return

  if [ "$level" -eq 0 ]; then
    docker exec iqmalr-pedia-postgres-1 psql -U postgres -d product_db -c "
      INSERT INTO categories (id, name, slug, description, level, sort_order, is_active, created_at, updated_at)
      SELECT gen_random_uuid(), v.name, v.slug, v.desc, $level, v.sort, true, now(), now()
      FROM (VALUES $values) AS v(name, slug, desc, parent, sort)
      WHERE NOT EXISTS (SELECT 1 FROM categories WHERE slug = v.slug);
    " > /dev/null 2>&1
  else
    docker exec iqmalr-pedia-postgres-1 psql -U postgres -d product_db -c "
      INSERT INTO categories (id, name, slug, description, parent_id, level, sort_order, is_active, created_at, updated_at)
      SELECT gen_random_uuid(), v.name, v.slug, v.desc, p.id, $level, v.sort, true, now(), now()
      FROM (VALUES $values) AS v(name, slug, desc, parent, sort)
      JOIN categories p ON p.slug = v.parent
      WHERE NOT EXISTS (SELECT 1 FROM categories WHERE slug = v.slug);
    " > /dev/null 2>&1
  fi
}

insert_level "$CAT_DIR/categories-l0.json" 0
insert_level "$CAT_DIR/categories-l1.json" 1
insert_level "$CAT_DIR/categories-l2.json" 2
insert_level "$CAT_DIR/categories-l3.json" 3

total=$(docker exec iqmalr-pedia-postgres-1 psql -U postgres -d product_db -t -c \
  "SELECT count(*) FROM categories;" 2>/dev/null | tr -d ' ')
ok "Categories seeded ($total total across 4 levels)"

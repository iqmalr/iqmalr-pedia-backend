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
    local name slug descr parent sort_val
    name=$(echo "$line" | grep -o '"name": *"[^"]*"' | sed 's/.*: *"\([^"]*\)"/\1/')
    slug=$(echo "$line" | grep -o '"slug": *"[^"]*"' | sed 's/.*: *"\([^"]*\)"/\1/')
    descr=$(echo "$line" | grep -o '"description": *"[^"]*"' | sed 's/.*: *"\([^"]*\)"/\1/')
    parent=$(echo "$line" | grep -o '"parent_slug": *"[^"]*"' | sed 's/.*: *"\([^"]*\)"/\1/')
    sort_val=$(echo "$line" | grep -o '"sort_order": *[0-9]*' | grep -o '[0-9]*')
    [ -z "$name" ] && continue
    name=$(echo "$name" | sed "s/'/''/g")
    descr=$(echo "$descr" | sed "s/'/''/g")
    values="${values:+$values,}('$name','$slug','$descr','${parent:-}',${sort_val:-0})"
  done < <(json_lines "$file")

  [ -z "$values" ] && return

  local sql
  if [ "$level" -eq 0 ]; then
    sql="INSERT INTO categories (name, slug, description, level, position, is_active, created_at, updated_at)
      SELECT v.name, v.slug, v.descr, $level, v.pos, true, now(), now()
      FROM (VALUES $values) AS v(name, slug, descr, parent, pos)
      WHERE NOT EXISTS (SELECT 1 FROM categories WHERE slug = v.slug);"
  else
    sql="INSERT INTO categories (name, slug, description, parent_id, level, position, is_active, created_at, updated_at)
      SELECT v.name, v.slug, v.descr, p.id, $level, v.pos, true, now(), now()
      FROM (VALUES $values) AS v(name, slug, descr, parent, pos)
      JOIN categories p ON p.slug = v.parent
      WHERE NOT EXISTS (SELECT 1 FROM categories WHERE slug = v.slug);"
  fi

  # Pipe SQL through stdin to avoid shell variable expansion issues
  echo "$sql" | docker exec -i iqmalr-pedia-postgres-1 psql -U postgres -d product_db > /dev/null 2>&1
}

insert_level "$CAT_DIR/categories-l0.json" 0
insert_level "$CAT_DIR/categories-l1.json" 1
insert_level "$CAT_DIR/categories-l2.json" 2
insert_level "$CAT_DIR/categories-l3.json" 3

total=$(docker exec iqmalr-pedia-postgres-1 psql -U postgres -d product_db -t -c \
  "SELECT count(*) FROM categories;" 2>/dev/null | tr -d ' ')
ok "Categories seeded ($total total across 4 levels)"

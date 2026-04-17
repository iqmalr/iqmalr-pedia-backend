# Step 1: Seed categories via SQL (product_db)
# Categories need to exist before products can reference them.

CATEGORIES_JSON="$SEED_DIR/fixtures/categories.json"

# Check if categories already exist
existing=$(docker exec iqmalr-pedia-postgres-1 psql -U postgres -d product_db -t -c \
  "SELECT count(*) FROM categories;" 2>/dev/null | tr -d ' ' || echo "0")

if [ "$existing" -gt "5" ]; then
  ok "Categories already seeded ($existing found), skipping"
  return 0
fi

# Read JSON and insert categories — parents first, then children
count=0

# Insert parent categories (level 0)
while IFS= read -r row; do
  name=$(echo "$row" | grep -o '"name":"[^"]*"' | cut -d'"' -f4)
  slug=$(echo "$row" | grep -o '"slug":"[^"]*"' | cut -d'"' -f4)
  desc=$(echo "$row" | grep -o '"description":"[^"]*"' | cut -d'"' -f4)
  sort_order=$(echo "$row" | grep -o '"sort_order":[0-9]*' | cut -d':' -f2)

  docker exec iqmalr-pedia-postgres-1 psql -U postgres -d product_db -c \
    "INSERT INTO categories (id, name, slug, description, level, sort_order, is_active, created_at, updated_at)
     VALUES (gen_random_uuid(), '$name', '$slug', '$desc', 0, $sort_order, true, now(), now())
     ON CONFLICT (slug) DO NOTHING;" > /dev/null 2>&1
  count=$((count + 1))
done < <(cat "$CATEGORIES_JSON" | grep -v "parent_slug" | grep '"name"' | while IFS= read -r line; do echo "$line"; done)

# Simpler approach: insert all at once using the JSON file
# Parents first (no parent_slug)
docker exec iqmalr-pedia-postgres-1 psql -U postgres -d product_db -c "
INSERT INTO categories (id, name, slug, description, level, sort_order, is_active, created_at, updated_at)
SELECT gen_random_uuid(), v.name, v.slug, v.description, 0, v.sort_order, true, now(), now()
FROM (VALUES
  ('Electronics', 'electronics', 'Electronic devices and gadgets', 1),
  ('Fashion', 'fashion', 'Clothing, shoes, and accessories', 2),
  ('Home & Living', 'home-living', 'Kitchen, furniture, and home decor', 3),
  ('Food & Beverages', 'food-beverages', 'Snacks, coffee, tea, and specialty food', 4),
  ('Sports & Outdoors', 'sports-outdoors', 'Sportswear, equipment, and outdoor gear', 5),
  ('Health & Beauty', 'health-beauty', 'Skincare, supplements, and personal care', 6)
) AS v(name, slug, description, sort_order)
WHERE NOT EXISTS (SELECT 1 FROM categories WHERE slug = v.slug);
" > /dev/null 2>&1

# Children (with parent_slug)
docker exec iqmalr-pedia-postgres-1 psql -U postgres -d product_db -c "
INSERT INTO categories (id, name, slug, description, parent_id, level, sort_order, is_active, created_at, updated_at)
SELECT gen_random_uuid(), v.name, v.slug, v.description, p.id, 1, v.sort_order, true, now(), now()
FROM (VALUES
  ('Smartphones', 'smartphones', 'Mobile phones and accessories', 'electronics', 1),
  ('Laptops', 'laptops', 'Laptops and notebooks', 'electronics', 2),
  ('Audio & Headphones', 'audio-headphones', 'Speakers, headphones, and audio equipment', 'electronics', 3),
  ('Men''s Clothing', 'mens-clothing', 'Men''s shirts, pants, and outerwear', 'fashion', 1),
  ('Women''s Clothing', 'womens-clothing', 'Women''s dresses, tops, and outerwear', 'fashion', 2),
  ('Shoes', 'shoes', 'Sneakers, sandals, and formal shoes', 'fashion', 3),
  ('Accessories', 'accessories', 'Bags, watches, hats, and jewelry', 'fashion', 4),
  ('Kitchen', 'kitchen', 'Cookware, utensils, and kitchen appliances', 'home-living', 1)
) AS v(name, slug, description, parent_slug, sort_order)
JOIN categories p ON p.slug = v.parent_slug
WHERE NOT EXISTS (SELECT 1 FROM categories WHERE slug = v.slug);
" > /dev/null 2>&1

total=$(docker exec iqmalr-pedia-postgres-1 psql -U postgres -d product_db -t -c \
  "SELECT count(*) FROM categories;" 2>/dev/null | tr -d ' ')
ok "Categories seeded ($total total)"

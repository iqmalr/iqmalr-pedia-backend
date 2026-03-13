DROP TRIGGER IF EXISTS trigger_category_children_count ON categories;
DROP FUNCTION IF EXISTS update_category_children_count();
DROP TRIGGER IF EXISTS trigger_category_hierarchy ON categories;
DROP FUNCTION IF EXISTS update_category_hierarchy();

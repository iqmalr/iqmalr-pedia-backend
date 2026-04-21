-- Trigger: auto-update category path and level on INSERT/UPDATE
CREATE OR REPLACE FUNCTION update_category_hierarchy()
RETURNS TRIGGER AS $$
DECLARE
    parent_path VARCHAR(1000);
    parent_level INTEGER;
BEGIN
    IF NEW.parent_id IS NULL THEN
        NEW.level := 0;
        NEW.path := '/' || NEW.slug;
    ELSE
        SELECT path, level INTO parent_path, parent_level
        FROM categories
        WHERE id = NEW.parent_id AND deleted_at IS NULL;

        IF parent_path IS NULL THEN
            RAISE EXCEPTION 'Parent category not found';
        END IF;

        NEW.level := parent_level + 1;
        NEW.path := parent_path || '/' || NEW.slug;

        IF NEW.level > 4 THEN
            RAISE EXCEPTION 'Maximum category depth (4 levels) exceeded';
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_category_hierarchy
    BEFORE INSERT OR UPDATE OF parent_id, slug ON categories
    FOR EACH ROW
    EXECUTE PROCEDURE update_category_hierarchy();

-- Trigger: update total_children on parent when category inserted/deleted/reparented
CREATE OR REPLACE FUNCTION update_category_children_count()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' AND NEW.parent_id IS NOT NULL THEN
        UPDATE categories
        SET total_children = total_children + 1
        WHERE id = NEW.parent_id AND deleted_at IS NULL;
    ELSIF TG_OP = 'DELETE' AND OLD.parent_id IS NOT NULL THEN
        UPDATE categories
        SET total_children = GREATEST(0, total_children - 1)
        WHERE id = OLD.parent_id AND deleted_at IS NULL;
    ELSIF TG_OP = 'UPDATE' AND NEW.parent_id IS DISTINCT FROM OLD.parent_id THEN
        IF OLD.parent_id IS NOT NULL THEN
            UPDATE categories
            SET total_children = GREATEST(0, total_children - 1)
            WHERE id = OLD.parent_id AND deleted_at IS NULL;
        END IF;
        IF NEW.parent_id IS NOT NULL THEN
            UPDATE categories
            SET total_children = total_children + 1
            WHERE id = NEW.parent_id AND deleted_at IS NULL;
        END IF;
    END IF;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_category_children_count
    AFTER INSERT OR DELETE OR UPDATE OF parent_id ON categories
    FOR EACH ROW
    EXECUTE PROCEDURE update_category_children_count();

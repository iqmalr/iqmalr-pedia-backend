-- product_attributes: key-value specs
CREATE TYPE attribute_data_type AS ENUM ('text', 'number', 'boolean', 'date', 'json', 'url');

CREATE TABLE product_attributes (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,

    attribute_key VARCHAR(100) NOT NULL,
    attribute_value TEXT NOT NULL,

    data_type attribute_data_type NOT NULL DEFAULT 'text',
    is_public BOOLEAN NOT NULL DEFAULT TRUE,
    is_filterable BOOLEAN NOT NULL DEFAULT FALSE,
    is_required BOOLEAN NOT NULL DEFAULT FALSE,

    display_name VARCHAR(100),
    display_group VARCHAR(100),
    sort_order INTEGER NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_product_attributes_product_key UNIQUE (product_id, attribute_key),
    CONSTRAINT chk_product_attributes_key CHECK (attribute_key ~ '^[a-z][a-z0-9_]*$')
);

CREATE INDEX idx_product_attributes_product_id ON product_attributes(product_id);
CREATE INDEX idx_product_attributes_key ON product_attributes(attribute_key);
CREATE INDEX idx_product_attributes_filterable ON product_attributes(attribute_key, attribute_value) WHERE is_filterable = TRUE;

CREATE TRIGGER trigger_product_attributes_updated_at
    BEFORE UPDATE ON product_attributes
    FOR EACH ROW
    EXECUTE PROCEDURE update_updated_at_column();

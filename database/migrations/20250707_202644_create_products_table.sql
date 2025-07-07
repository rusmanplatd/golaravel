-- create_products_table migration
-- Created: 20250707_202644

-- Up migration
CREATE TABLE IF NOT EXISTS products (
    id CHAR(26) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    is_active BOOLEAN DEFAULT TRUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_by CHAR(26) NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_by CHAR(26) NULL,
    deleted_at TIMESTAMP NULL,
    deleted_by CHAR(26) NULL
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_products_is_active ON products(is_active);
CREATE INDEX IF NOT EXISTS idx_products_created_at ON products(created_at);
CREATE INDEX IF NOT EXISTS idx_products_deleted_at ON products(deleted_at);

-- Add comments
COMMENT ON TABLE products IS 'create_products_table table';
COMMENT ON COLUMN products.id IS 'ULID primary key';
COMMENT ON COLUMN products.name IS 'Name of the products record';
COMMENT ON COLUMN products.description IS 'Description of the products record';
COMMENT ON COLUMN products.is_active IS 'Whether the record is active';
COMMENT ON COLUMN products.created_at IS 'When the record was created';
COMMENT ON COLUMN products.created_by IS 'Who created the record (user ID)';
COMMENT ON COLUMN products.updated_at IS 'When the record was last updated';
COMMENT ON COLUMN products.updated_by IS 'Who last updated the record (user ID)';
COMMENT ON COLUMN products.deleted_at IS 'When the record was soft deleted';
COMMENT ON COLUMN products.deleted_by IS 'Who soft deleted the record (user ID)';

-- Down migration
DROP TABLE IF EXISTS products;

-- create_orders_table migration
-- Created: 20250707_202214

-- Up migration
CREATE TABLE IF NOT EXISTS orders (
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
CREATE INDEX IF NOT EXISTS idx_orders_is_active ON orders(is_active);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at);
CREATE INDEX IF NOT EXISTS idx_orders_deleted_at ON orders(deleted_at);

-- Add comments
COMMENT ON TABLE orders IS 'create_orders_table table';
COMMENT ON COLUMN orders.id IS 'ULID primary key';
COMMENT ON COLUMN orders.name IS 'Name of the orders record';
COMMENT ON COLUMN orders.description IS 'Description of the orders record';
COMMENT ON COLUMN orders.is_active IS 'Whether the record is active';
COMMENT ON COLUMN orders.created_at IS 'When the record was created';
COMMENT ON COLUMN orders.created_by IS 'Who created the record (user ID)';
COMMENT ON COLUMN orders.updated_at IS 'When the record was last updated';
COMMENT ON COLUMN orders.updated_by IS 'Who last updated the record (user ID)';
COMMENT ON COLUMN orders.deleted_at IS 'When the record was soft deleted';
COMMENT ON COLUMN orders.deleted_by IS 'Who soft deleted the record (user ID)';

-- Down migration
DROP TABLE IF EXISTS orders;

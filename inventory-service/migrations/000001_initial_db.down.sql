-- Drop migrations for inventories table

-- Drop updated_at trigger
DROP TRIGGER IF EXISTS update_inventories_updated_at ON inventories;

-- Drop updated_at update function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop indexes
DROP INDEX IF EXISTS idx_inventories_product_id;
DROP INDEX IF EXISTS idx_inventories_warehouse_location;

-- Drop inventories table 
DROP TABLE IF EXISTS inventories;

-- Drop uuid extension
DROP EXTENSION IF EXISTS "uuid-ossp";
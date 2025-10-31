-- Drop migations for products table\

-- Drop updated_at trigger
DROP TRIGGER IF EXISTS update_products_updated_at ON products;

-- Drop updated_at update function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop indexes
DROP INDEX IF EXISTS idx_products_name_price;
DROP INDEX IF EXISTS idx_products_updated_at;
DROP INDEX IF EXISTS idx_products_created_at;
DROP INDEX IF EXISTS idx_products_price;
DROP INDEX IF EXISTS idx_products_name;

-- Drop products table 
DROP TABLE IF EXISTS products;

-- Drop uuid extension
DROP EXTENSION IF EXISTS "uuid-ossp";
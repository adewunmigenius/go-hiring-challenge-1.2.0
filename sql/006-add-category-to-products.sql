-- Add category_id foreign key to products table
ALTER TABLE products ADD COLUMN category_id INTEGER REFERENCES categories(id);

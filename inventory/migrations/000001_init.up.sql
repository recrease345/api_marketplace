CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE stocks (
    product_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    available_quantity INTEGER NOT NULL DEFAULT 0 CHECK (available_quantity >= 0)
);
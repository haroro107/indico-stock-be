-- Create products table
CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    stock INTEGER NOT NULL DEFAULT 0,
    price_cents INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create orders table
CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id INTEGER NOT NULL REFERENCES products(id),
    buyer_id VARCHAR(255) NOT NULL,
    quantity INTEGER NOT NULL,
    total_price_cents INTEGER NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create transactions table for settlement processing
CREATE TABLE transactions (
    id SERIAL PRIMARY KEY,
    merchant_id VARCHAR(255) NOT NULL,
    amount_cents INTEGER NOT NULL,
    fee_cents INTEGER NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'COMPLETED',
    paid_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create settlements table
CREATE TABLE settlements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id VARCHAR(255) NOT NULL,
    date DATE NOT NULL,
    gross_cents BIGINT NOT NULL DEFAULT 0,
    fee_cents BIGINT NOT NULL DEFAULT 0,
    net_cents BIGINT NOT NULL DEFAULT 0,
    txn_count INTEGER NOT NULL DEFAULT 0,
    generated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    unique_run_id UUID NOT NULL,
    UNIQUE(merchant_id, date)
);

-- Create jobs table for background processing
CREATE TABLE jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type VARCHAR(100) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'QUEUED',
    progress INTEGER DEFAULT 0,
    processed BIGINT DEFAULT 0,
    total BIGINT DEFAULT 0,
    result_path TEXT,
    error_message TEXT,
    parameters JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    cancelled_at TIMESTAMP WITH TIME ZONE
);

-- Create indexes for better performance
CREATE INDEX idx_orders_product_id ON orders(product_id);
CREATE INDEX idx_orders_buyer_id ON orders(buyer_id);
CREATE INDEX idx_transactions_merchant_id ON transactions(merchant_id);
CREATE INDEX idx_transactions_paid_at ON transactions(paid_at);
CREATE INDEX idx_transactions_status ON transactions(status);
CREATE INDEX idx_settlements_merchant_date ON settlements(merchant_id, date);
CREATE INDEX idx_jobs_status ON jobs(status);
CREATE INDEX idx_jobs_type ON jobs(type);

-- Insert sample product with limited stock
INSERT INTO products (name, stock, price_cents) VALUES 
('Limited Edition Product', 100, 5000);

-- Insert sample transactions for testing (1M records across different merchants and dates)
DO $$
DECLARE
    i INTEGER := 1;
    merchant_ids TEXT[] := ARRAY['merchant_001', 'merchant_002', 'merchant_003', 'merchant_004', 'merchant_005'];
    start_date DATE := '2025-01-01';
    end_date DATE := '2025-01-31';
    current_date DATE;
    merchant_id TEXT;
    amount INTEGER;
    fee INTEGER;
BEGIN
    WHILE i <= 1000000 LOOP
        -- Random merchant
        merchant_id := merchant_ids[1 + (random() * array_length(merchant_ids, 1))::INTEGER];
        
        -- Random date between start_date and end_date
        current_date := start_date + (random() * (end_date - start_date))::INTEGER;
        
        -- Random amount between $1 and $500 (in cents)
        amount := 100 + (random() * 49900)::INTEGER;
        
        -- Fee is 3% of amount
        fee := (amount * 0.03)::INTEGER;
        
        INSERT INTO transactions (merchant_id, amount_cents, fee_cents, status, paid_at)
        VALUES (
            merchant_id,
            amount,
            fee,
            'COMPLETED',
            current_date + (random() * INTERVAL '24 hours')
        );
        
        i := i + 1;
        
        -- Commit every 10000 records to avoid memory issues
        IF i % 10000 = 0 THEN
            COMMIT;
        END IF;
    END LOOP;
END $$;
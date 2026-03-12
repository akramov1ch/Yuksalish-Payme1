CREATE TABLE IF NOT EXISTS click_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(), -- Bizning merchant_prepare_id
    click_trans_id BIGINT NOT NULL UNIQUE,         -- Click ID
    click_service_id BIGINT,                       -- Click Service ID
    merchant_trans_id VARCHAR(50) NOT NULL,        -- Student ID (YM...)
    amount BIGINT NOT NULL,
    state INTEGER NOT NULL,                        -- 1: Prepare, 2: Complete, -1: Cancel
    sign_time VARCHAR(50),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
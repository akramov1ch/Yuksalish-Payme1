CREATE TABLE IF NOT EXISTS branches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    monthly_fee BIGINT NOT NULL,
    mfo_code VARCHAR(10) NOT NULL,
    account_number VARCHAR(30) NOT NULL,
    merchant_id VARCHAR(255),      -- Bu Payme Merchant ID
    click_service_id BIGINT DEFAULT 0, -- YANGI: Click Service ID
    topic_id BIGINT DEFAULT 0,
    mxik_code VARCHAR(255) DEFAULT '',
    vat_percent INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);
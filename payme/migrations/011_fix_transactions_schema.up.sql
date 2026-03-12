-- SAFE migration: mavjud transactions jadvalini o'chirmaydi.
-- Eski bazadagi ma'lumotlarni saqlab qolish uchun faqat kerakli ustunlarni qo'shadi.

CREATE TABLE IF NOT EXISTS transactions (
    id BIGSERIAL PRIMARY KEY,
    payme_tx_id VARCHAR(255) UNIQUE NOT NULL,
    student_id UUID NOT NULL REFERENCES students(id),
    amount BIGINT NOT NULL,
    create_time BIGINT NOT NULL,
    perform_time BIGINT DEFAULT 0,
    cancel_time BIGINT DEFAULT 0,
    state INTEGER NOT NULL,
    reason INTEGER,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE transactions ADD COLUMN IF NOT EXISTS click_trans_id BIGINT;
ALTER TABLE transactions ADD COLUMN IF NOT EXISTS service_id BIGINT;
ALTER TABLE transactions ADD COLUMN IF NOT EXISTS provider VARCHAR(20) DEFAULT 'payme';

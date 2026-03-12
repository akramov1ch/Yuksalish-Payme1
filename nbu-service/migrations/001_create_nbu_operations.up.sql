CREATE TABLE IF NOT EXISTS nbu_operations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    operation_id VARCHAR(64) NOT NULL UNIQUE,
    student_id VARCHAR(64) NOT NULL,
    student_uuid VARCHAR(64) NOT NULL,
    student_name VARCHAR(255) NOT NULL,
    class_name VARCHAR(128) DEFAULT '',
    amount BIGINT NOT NULL,
    branch_id VARCHAR(64) NOT NULL,
    branch_name VARCHAR(255) NOT NULL,
    branch_account VARCHAR(64) NOT NULL,
    branch_mfo VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL,
    payment_date TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_nbu_operations_student_id_status
    ON nbu_operations(student_id, status, created_at DESC);

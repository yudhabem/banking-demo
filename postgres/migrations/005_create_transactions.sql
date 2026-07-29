CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    reference_no VARCHAR(50) UNIQUE NOT NULL,

    from_account_id UUID NOT NULL,

    to_account_id UUID NOT NULL,

    amount NUMERIC(18,2) NOT NULL,

    description TEXT,

    status VARCHAR(20) NOT NULL DEFAULT 'SUCCESS',

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_from_account
        FOREIGN KEY(from_account_id)
        REFERENCES accounts(id),

    CONSTRAINT fk_to_account
        FOREIGN KEY(to_account_id)
        REFERENCES accounts(id)
);

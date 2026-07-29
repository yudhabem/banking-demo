CREATE TABLE accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL,

    account_number VARCHAR(20) UNIQUE NOT NULL,

    account_name VARCHAR(100) NOT NULL,

    account_type VARCHAR(20) NOT NULL,

    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',

    balance NUMERIC(18,2) NOT NULL DEFAULT 0,

    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_accounts_user
        FOREIGN KEY(user_id)
        REFERENCES users(id)
);

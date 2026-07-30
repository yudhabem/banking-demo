ALTER TABLE transactions
    ALTER COLUMN from_account_id DROP NOT NULL;

ALTER TABLE transactions
    ALTER COLUMN to_account_id DROP NOT NULL;

ALTER TABLE transactions
    ADD COLUMN transaction_type VARCHAR(20) NOT NULL DEFAULT 'TRANSFER';

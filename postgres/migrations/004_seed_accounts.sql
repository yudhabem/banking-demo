INSERT INTO accounts
(
    user_id,
    account_number,
    account_name,
    account_type,
    balance
)
SELECT
    id,
    '100000000001',
    fullname,
    'SAVING',
    10000000
FROM users
WHERE username='admin';

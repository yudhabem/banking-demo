INSERT INTO users
(username,password,fullname,email)
VALUES
(
'user1',
'user123',
'User Demo',
'user1@banking-demo.local'
);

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
    '100000000002',
    fullname,
    'SAVING',
    5000000
FROM users
WHERE username='user1';

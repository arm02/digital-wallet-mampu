-- Seed a test user
INSERT INTO users (id, name) VALUES
    ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Adrian Milano')
ON CONFLICT (id) DO NOTHING;

-- Seed a wallet with initial balance of 100,000
INSERT INTO wallets (id, user_id, balance) VALUES
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 100000)
ON CONFLICT (user_id) DO NOTHING;

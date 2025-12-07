-- ZakatChain Database Migration
-- Run these scripts in order in your Supabase SQL Editor

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- =====================================================
-- 1. USERS TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    public_key TEXT UNIQUE NOT NULL,
    encrypted_private_key TEXT NOT NULL,
    wallet_address VARCHAR(64) UNIQUE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for users
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_wallet_address ON users(wallet_address);

-- =====================================================
-- 2. BLOCKS TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS blocks (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    block_number INTEGER UNIQUE NOT NULL,
    previous_hash VARCHAR(64) NOT NULL,
    merkle_root VARCHAR(64) NOT NULL,
    hash VARCHAR(64) UNIQUE NOT NULL,
    nonce BIGINT NOT NULL,
    difficulty INTEGER NOT NULL DEFAULT 5,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    transactions JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for blocks
CREATE INDEX idx_blocks_number ON blocks(block_number DESC);
CREATE INDEX idx_blocks_hash ON blocks(hash);
CREATE INDEX idx_blocks_timestamp ON blocks(timestamp DESC);

-- =====================================================
-- 3. TRANSACTIONS TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    transaction_id VARCHAR(64) UNIQUE NOT NULL,
    sender_id UUID REFERENCES users(id) ON DELETE SET NULL,
    recipient_address VARCHAR(64) NOT NULL,
    amount BIGINT NOT NULL CHECK (amount > 0),
    signature TEXT NOT NULL,
    transaction_type VARCHAR(20) NOT NULL DEFAULT 'regular' CHECK (transaction_type IN ('regular', 'zakat', 'genesis')),
    block_id UUID REFERENCES blocks(id) ON DELETE SET NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for transactions
CREATE INDEX idx_transactions_id ON transactions(transaction_id);
CREATE INDEX idx_transactions_sender ON transactions(sender_id);
CREATE INDEX idx_transactions_recipient ON transactions(recipient_address);
CREATE INDEX idx_transactions_type ON transactions(transaction_type);
CREATE INDEX idx_transactions_block ON transactions(block_id);
CREATE INDEX idx_transactions_created_at ON transactions(created_at DESC);

-- =====================================================
-- 4. UTXOs TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS utxos (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    transaction_id VARCHAR(64) NOT NULL,
    output_index INTEGER NOT NULL,
    owner_address VARCHAR(64) NOT NULL,
    amount BIGINT NOT NULL CHECK (amount > 0),
    is_spent BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(transaction_id, output_index)
);

-- Indexes for utxos
CREATE INDEX idx_utxos_owner ON utxos(owner_address);
CREATE INDEX idx_utxos_spent ON utxos(is_spent);
CREATE INDEX idx_utxos_owner_spent ON utxos(owner_address, is_spent);
CREATE INDEX idx_utxos_transaction ON utxos(transaction_id);

-- =====================================================
-- 5. ZAKAT RECORDS TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS zakat_records (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    amount_deducted BIGINT NOT NULL CHECK (amount_deducted > 0),
    balance_before BIGINT NOT NULL,
    balance_after BIGINT NOT NULL,
    deducted_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for zakat_records
CREATE INDEX idx_zakat_user ON zakat_records(user_id);
CREATE INDEX idx_zakat_date ON zakat_records(deducted_at DESC);

-- =====================================================
-- 6. BENEFICIARIES TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS beneficiaries (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    wallet_address VARCHAR(64) NOT NULL,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, wallet_address)
);

-- Indexes for beneficiaries
CREATE INDEX idx_beneficiaries_user ON beneficiaries(user_id);
CREATE INDEX idx_beneficiaries_wallet ON beneficiaries(wallet_address);

-- =====================================================
-- 7. SYSTEM LOGS TABLE
-- =====================================================
CREATE TABLE IF NOT EXISTS system_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action VARCHAR(50) NOT NULL,
    details TEXT,
    ip_address VARCHAR(45),
    success BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for system_logs
CREATE INDEX idx_logs_user ON system_logs(user_id);
CREATE INDEX idx_logs_action ON system_logs(action);
CREATE INDEX idx_logs_created_at ON system_logs(created_at DESC);
CREATE INDEX idx_logs_success ON system_logs(success);

-- =====================================================
-- TRIGGERS FOR UPDATED_AT
-- =====================================================

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger for users table
CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- =====================================================
-- VIEWS FOR ANALYTICS
-- =====================================================

-- View: User balance with transaction count
CREATE OR REPLACE VIEW user_stats AS
SELECT 
    u.id,
    u.username,
    u.wallet_address,
    COALESCE(SUM(CASE WHEN ut.is_spent = FALSE THEN ut.amount ELSE 0 END), 0) AS current_balance,
    COUNT(DISTINCT t.id) AS total_transactions,
    COALESCE(SUM(CASE WHEN t.transaction_type = 'zakat' THEN t.amount ELSE 0 END), 0) AS total_zakat_paid
FROM users u
LEFT JOIN utxos ut ON ut.owner_address = u.wallet_address
LEFT JOIN transactions t ON t.sender_id = u.id
GROUP BY u.id, u.username, u.wallet_address;

-- View: Recent blockchain activity
CREATE OR REPLACE VIEW recent_activity AS
SELECT 
    b.block_number,
    b.hash AS block_hash,
    b.timestamp AS block_time,
    COUNT(t.id) AS transaction_count,
    COALESCE(SUM(t.amount), 0) AS total_amount
FROM blocks b
LEFT JOIN transactions t ON t.block_id = b.id
GROUP BY b.id, b.block_number, b.hash, b.timestamp
ORDER BY b.block_number DESC
LIMIT 100;

-- =====================================================
-- FUNCTIONS FOR COMMON QUERIES
-- =====================================================

-- Function: Get user balance
CREATE OR REPLACE FUNCTION get_user_balance(user_wallet VARCHAR)
RETURNS BIGINT AS $$
BEGIN
    RETURN COALESCE(
        (SELECT SUM(amount) 
         FROM utxos 
         WHERE owner_address = user_wallet 
         AND is_spent = FALSE),
        0
    );
END;
$$ LANGUAGE plpgsql;

-- Function: Check if user is eligible for Zakat
CREATE OR REPLACE FUNCTION is_zakat_eligible(user_id_param UUID)
RETURNS BOOLEAN AS $$
DECLARE
    user_wallet VARCHAR;
    user_balance BIGINT;
    user_age_days INTEGER;
    min_balance BIGINT := 8500000000; -- 85 ZKC (85g gold equivalent)
BEGIN
    -- Get user wallet and account age
    SELECT 
        wallet_address,
        EXTRACT(DAY FROM CURRENT_TIMESTAMP - created_at)::INTEGER
    INTO user_wallet, user_age_days
    FROM users
    WHERE id = user_id_param;
    
    -- Account must be at least 30 days old
    IF user_age_days < 30 THEN
        RETURN FALSE;
    END IF;
    
    -- Get balance
    user_balance := get_user_balance(user_wallet);
    
    -- Balance must be >= 85 ZKC
    RETURN user_balance >= min_balance;
END;
$$ LANGUAGE plpgsql;

-- =====================================================
-- SAMPLE DATA (OPTIONAL - FOR TESTING)
-- =====================================================

-- Genesis user (system account for initial distribution)
-- Password: "genesis123" (hashed)
-- This is just for testing - replace with proper implementation
/*
INSERT INTO users (username, email, password_hash, public_key, encrypted_private_key, wallet_address)
VALUES (
    'genesis',
    'genesis@zakatchain.com',
    '$2a$10$XYZ...',  -- Replace with actual bcrypt hash
    'genesis_public_key',
    'genesis_encrypted_private_key',
    'genesis_wallet_address'
);
*/

-- =====================================================
-- GRANTS AND PERMISSIONS
-- =====================================================

-- Grant permissions to authenticated users (Supabase auth)
-- Adjust these based on your RLS policies
GRANT SELECT, INSERT, UPDATE ON users TO authenticated;
GRANT SELECT ON blocks TO authenticated;
GRANT SELECT ON transactions TO authenticated;
GRANT SELECT ON utxos TO authenticated;
GRANT SELECT ON zakat_records TO authenticated;
GRANT SELECT, INSERT, DELETE ON beneficiaries TO authenticated;
GRANT SELECT ON system_logs TO authenticated;

-- =====================================================
-- ROW LEVEL SECURITY (RLS) POLICIES
-- =====================================================

-- Enable RLS on sensitive tables
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE beneficiaries ENABLE ROW LEVEL SECURITY;
ALTER TABLE zakat_records ENABLE ROW LEVEL SECURITY;
ALTER TABLE system_logs ENABLE ROW LEVEL SECURITY;

-- Users can only see their own data
CREATE POLICY users_select_own ON users
    FOR SELECT
    USING (auth.uid()::text = id::text);

CREATE POLICY users_update_own ON users
    FOR UPDATE
    USING (auth.uid()::text = id::text);

-- Beneficiaries policies
CREATE POLICY beneficiaries_select_own ON beneficiaries
    FOR SELECT
    USING (auth.uid()::text = user_id::text);

CREATE POLICY beneficiaries_insert_own ON beneficiaries
    FOR INSERT
    WITH CHECK (auth.uid()::text = user_id::text);

CREATE POLICY beneficiaries_delete_own ON beneficiaries
    FOR DELETE
    USING (auth.uid()::text = user_id::text);

-- Zakat records - users can only see their own
CREATE POLICY zakat_select_own ON zakat_records
    FOR SELECT
    USING (auth.uid()::text = user_id::text);

-- System logs - users can only see their own
CREATE POLICY logs_select_own ON system_logs
    FOR SELECT
    USING (auth.uid()::text = user_id::text);

-- Public read for blockchain data (blocks, transactions, utxos)
-- These are public ledger data
ALTER TABLE blocks ENABLE ROW LEVEL SECURITY;
ALTER TABLE transactions ENABLE ROW LEVEL SECURITY;
ALTER TABLE utxos ENABLE ROW LEVEL SECURITY;

CREATE POLICY blocks_select_all ON blocks
    FOR SELECT
    USING (true);

CREATE POLICY transactions_select_all ON transactions
    FOR SELECT
    USING (true);

CREATE POLICY utxos_select_all ON utxos
    FOR SELECT
    USING (true);

-- =====================================================
-- VERIFICATION QUERIES
-- =====================================================

-- Check all tables created
SELECT table_name 
FROM information_schema.tables 
WHERE table_schema = 'public' 
AND table_type = 'BASE TABLE'
ORDER BY table_name;

-- Check all indexes
SELECT 
    schemaname,
    tablename,
    indexname
FROM pg_indexes
WHERE schemaname = 'public'
ORDER BY tablename, indexname;

-- Check all views
SELECT table_name
FROM information_schema.views
WHERE table_schema = 'public'
ORDER BY table_name;

-- =====================================================
-- MIGRATION COMPLETE
-- =====================================================

-- Success message
DO $$
BEGIN
    RAISE NOTICE 'ZakatChain database migration completed successfully!';
    RAISE NOTICE 'Tables created: users, blocks, transactions, utxos, zakat_records, beneficiaries, system_logs';
    RAISE NOTICE 'Views created: user_stats, recent_activity';
    RAISE NOTICE 'Functions created: get_user_balance, is_zakat_eligible';
    RAISE NOTICE 'RLS policies enabled for data security';
END $$;

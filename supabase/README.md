-- ZakatChain Supabase Setup Guide

This folder contains SQL migration scripts for setting up the ZakatChain database in Supabase.

## Setup Instructions

### 1. Create Supabase Project

1. Go to [supabase.com](https://supabase.com)
2. Click "New Project"
3. Enter project details:
   - Name: ZakatChain
   - Database Password: (save this securely)
   - Region: Choose closest to your users
4. Wait for project to be created (2-3 minutes)

### 2. Run Migration Scripts

1. Open your Supabase project dashboard
2. Go to **SQL Editor** (left sidebar)
3. Click **New Query**
4. Copy and paste the contents of `001_initial_schema.sql`
5. Click **Run** (or press Ctrl+Enter)
6. Wait for completion message

### 3. Verify Setup

Run these queries in SQL Editor to verify:

```sql
-- Check tables
SELECT table_name FROM information_schema.tables 
WHERE table_schema = 'public' AND table_type = 'BASE TABLE';

-- Should return: users, blocks, transactions, utxos, zakat_records, beneficiaries, system_logs

-- Check views
SELECT table_name FROM information_schema.views WHERE table_schema = 'public';

-- Should return: user_stats, recent_activity

-- Check functions
SELECT routine_name FROM information_schema.routines 
WHERE routine_schema = 'public' AND routine_type = 'FUNCTION';

-- Should return: get_user_balance, is_zakat_eligible, update_updated_at_column
```

### 4. Get Connection Details

1. Go to **Settings** → **Database** in your Supabase dashboard
2. Copy these values for your backend `.env` file:
   - **Connection String (URI)** → `DATABASE_URL`
   - **Host** → For direct connection
   - **Database Password** → Your password from step 1

Example `.env` configuration:
```
DATABASE_URL=postgresql://postgres:[YOUR-PASSWORD]@db.[YOUR-PROJECT-REF].supabase.co:5432/postgres
```

### 5. Get API Keys (for frontend)

1. Go to **Settings** → **API**
2. Copy these values for your frontend `.env` file:
   - **Project URL** → `VITE_SUPABASE_URL`
   - **anon public** key → `VITE_SUPABASE_ANON_KEY`

Example frontend `.env`:
```
VITE_SUPABASE_URL=https://[YOUR-PROJECT-REF].supabase.co
VITE_SUPABASE_ANON_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

## Database Schema Overview

### Tables

1. **users** - User accounts with wallet credentials
2. **blocks** - Blockchain blocks with PoW hashes
3. **transactions** - All transactions (regular, zakat, genesis)
4. **utxos** - Unspent transaction outputs for balance tracking
5. **zakat_records** - Audit trail for Zakat deductions
6. **beneficiaries** - User-saved recipients
7. **system_logs** - Activity logs for security audit

### Views

1. **user_stats** - Aggregated user balance and transaction stats
2. **recent_activity** - Latest blockchain activity summary

### Functions

1. **get_user_balance(wallet_address)** - Calculate current balance from UTXOs
2. **is_zakat_eligible(user_id)** - Check if user qualifies for Zakat deduction
3. **update_updated_at_column()** - Trigger function for timestamps

## Security Features

### Row Level Security (RLS)

RLS is enabled on all sensitive tables to ensure users can only access their own data:

- **users**: Users can only view/edit their own profile
- **beneficiaries**: Users can only see their own beneficiaries
- **zakat_records**: Users can only see their own Zakat history
- **system_logs**: Users can only see their own activity logs

Public blockchain data (blocks, transactions, utxos) is readable by all authenticated users for transparency.

### Indexes

Performance-optimized indexes created on:
- User lookups (username, email, wallet_address)
- Transaction queries (sender, recipient, type, timestamp)
- Block searches (number, hash, timestamp)
- UTXO queries (owner, spent status)
- Audit trail (user_id, action, timestamp)

## Testing the Setup

After running migrations, you can test with these queries:

```sql
-- Test user balance function
SELECT get_user_balance('test_wallet_address');

-- View user stats
SELECT * FROM user_stats;

-- View recent blockchain activity
SELECT * FROM recent_activity LIMIT 10;

-- Check Zakat eligibility (replace with actual UUID)
SELECT is_zakat_eligible('00000000-0000-0000-0000-000000000000'::UUID);
```

## Backup and Restore

### Automatic Backups

Supabase automatically backs up your database:
- Daily backups retained for 7 days (Free tier)
- Point-in-time recovery available (Pro tier)

### Manual Backup

```sql
-- Export schema
pg_dump -h db.[YOUR-PROJECT].supabase.co -U postgres -d postgres --schema-only > schema_backup.sql

-- Export data
pg_dump -h db.[YOUR-PROJECT].supabase.co -U postgres -d postgres --data-only > data_backup.sql
```

## Troubleshooting

### Issue: "permission denied for schema public"

**Solution:** Run this in SQL Editor:
```sql
GRANT ALL ON SCHEMA public TO postgres;
GRANT ALL ON SCHEMA public TO authenticated;
```

### Issue: "relation already exists"

**Solution:** Tables already created. To reset:
```sql
DROP TABLE IF EXISTS system_logs, beneficiaries, zakat_records, utxos, transactions, blocks, users CASCADE;
DROP VIEW IF EXISTS user_stats, recent_activity CASCADE;
DROP FUNCTION IF EXISTS get_user_balance, is_zakat_eligible, update_updated_at_column CASCADE;
```
Then rerun the migration script.

### Issue: RLS blocking queries

**Solution:** Check your auth context:
```sql
-- Check current role
SELECT current_user;

-- Temporarily disable RLS for testing (NOT in production)
ALTER TABLE users DISABLE ROW LEVEL SECURITY;
```

### Issue: Connection refused from backend

**Solution:** 
1. Check DATABASE_URL format is correct
2. Ensure IP allowlist includes your server IP (Supabase → Settings → Database)
3. Verify SSL is enabled in connection string: `?sslmode=require`

## Migration Files

- **001_initial_schema.sql** - Creates all tables, indexes, views, functions, and RLS policies

Future migrations should be named:
- 002_add_feature.sql
- 003_modify_table.sql
etc.

## Support

For Supabase-specific issues:
- [Supabase Documentation](https://supabase.com/docs)
- [Supabase Discord](https://discord.supabase.com)
- [GitHub Issues](https://github.com/supabase/supabase/issues)

For ZakatChain database issues:
- Check backend logs for GORM errors
- Verify connection string in `.env`
- Ensure migrations completed successfully

---

**Last Updated:** January 2024  
**Database Version:** PostgreSQL 15  
**Supabase Version:** Latest

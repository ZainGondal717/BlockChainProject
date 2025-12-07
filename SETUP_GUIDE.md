# 🚀 ZakatChain - Complete Setup Guide

This guide will walk you through setting up the complete ZakatChain project from scratch.

---

## 📋 Prerequisites Checklist

Before starting, ensure you have:

- [ ] **Go 1.21 or higher** - [Download](https://golang.org/dl/)
- [ ] **Node.js 18 or higher** - [Download](https://nodejs.org/)
- [ ] **Git** - [Download](https://git-scm.com/)
- [ ] **Supabase Account** - [Sign up](https://supabase.com/)
- [ ] **Code Editor** - VS Code recommended
- [ ] **Web Browser** - Chrome, Firefox, or Edge
- [ ] **Terminal** - PowerShell, Command Prompt, or Git Bash

---

## ⚡ Quick Start (5 Minutes)

### Step 1: Verify Prerequisites

```powershell
# Check Go installation
go version
# Should show: go version go1.21.x ...

# Check Node.js installation
node --version
# Should show: v18.x.x or higher

npm --version
# Should show: 9.x.x or higher

# Check Git installation
git --version
# Should show: git version 2.x.x
```

### Step 2: Navigate to Project

```powershell
cd d:\blockchainproject
```

### Step 3: Setup Supabase Database

1. **Create Supabase Account:**
   - Go to https://supabase.com
   - Click "Start your project"
   - Sign in with GitHub (recommended)

2. **Create New Project:**
   - Click "New Project"
   - Organization: Select or create
   - Name: `zakatchain`
   - Database Password: Generate strong password (SAVE THIS!)
   - Region: Choose closest to you
   - Click "Create new project"
   - Wait 2-3 minutes for setup

3. **Run Database Migration:**
   - In Supabase dashboard, go to **SQL Editor** (left sidebar)
   - Click **New query**
   - Open `d:\blockchainproject\supabase\001_initial_schema.sql`
   - Copy entire contents
   - Paste into Supabase SQL Editor
   - Click **RUN** button (or press F5)
   - Wait for "Success" message

4. **Get Connection String:**
   - Go to **Settings** → **Database** (left sidebar)
   - Find "Connection string" section
   - Select **URI** tab
   - Copy the connection string (looks like: `postgresql://postgres:[YOUR-PASSWORD]@db.xxx.supabase.co:5432/postgres`)
   - Replace `[YOUR-PASSWORD]` with your actual password

5. **Get API Keys:**
   - Go to **Settings** → **API**
   - Copy **Project URL** (e.g., `https://xxx.supabase.co`)
   - Copy **anon public** key (long JWT-like string)

### Step 4: Setup Backend

```powershell
# Navigate to backend
cd backend

# Install Go dependencies
go mod download

# Create environment file
Copy-Item .env.example .env

# Edit .env file (open in notepad or VS Code)
notepad .env
```

**Edit `.env` with your values:**
```env
DATABASE_URL=postgresql://postgres:YOUR_PASSWORD@db.xxx.supabase.co:5432/postgres
JWT_SECRET=your-very-secure-random-string-here-min-32-chars
PORT=8080
```

**Generate JWT Secret:**
```powershell
# Option 1: Use PowerShell to generate random string
-join ((48..57) + (65..90) + (97..122) | Get-Random -Count 32 | ForEach-Object {[char]$_})

# Option 2: Use online generator (https://randomkeygen.com/)
# Copy a "Fort Knox Password" and paste as JWT_SECRET
```

**Start Backend:**
```powershell
go run main.go
```

**Expected Output:**
```
2024/01/15 10:30:00 Database connected successfully
2024/01/15 10:30:00 Running migrations...
2024/01/15 10:30:01 Initializing blockchain...
2024/01/15 10:30:01 Genesis block created
2024/01/15 10:30:01 Blockchain loaded: 1 blocks
2024/01/15 10:30:01 Blockchain validation: PASSED
2024/01/15 10:30:01 Zakat scheduler started
2024/01/15 10:30:01 Server running on :8080
```

**Test Backend:**
Open browser and go to: http://localhost:8080/health

Should see: `{"status":"ok","message":"Server is running"}`

### Step 5: Setup Frontend (New Terminal)

```powershell
# Open NEW terminal window (keep backend running)
cd d:\blockchainproject\frontend

# Install dependencies
npm install

# Create environment file
Copy-Item .env.example .env

# Edit .env file
notepad .env
```

**Edit `.env` with your Supabase values:**
```env
VITE_API_URL=http://localhost:8080/api
VITE_SUPABASE_URL=https://xxx.supabase.co
VITE_SUPABASE_ANON_KEY=your-anon-key-here
```

**Start Frontend:**
```powershell
npm run dev
```

**Expected Output:**
```
  VITE v5.0.x  ready in 500 ms

  ➜  Local:   http://localhost:5173/
  ➜  Network: use --host to expose
  ➜  press h + enter to show help
```

**Test Frontend:**
Open browser and go to: http://localhost:5173

Should see: **ZakatChain Login Page**

### Step 6: Test the Application

1. **Register an Account:**
   - Click "Register" button
   - Fill in:
     - Username: testuser
     - Email: test@example.com
     - Password: Test123!
   - Click "Register"
   - Should redirect to Dashboard

2. **Explore Dashboard:**
   - View your balance (should be 0 ZKC initially)
   - See transaction stats
   - Navigate through pages using sidebar

3. **Test Block Explorer:**
   - Click "Blocks" in sidebar
   - Should see Genesis block (Block #0)
   - Click on block to view details

---

## 🐛 Troubleshooting

### Backend Issues

#### Error: "Failed to connect to database"

**Cause:** Invalid DATABASE_URL or Supabase not accessible

**Solution:**
1. Check DATABASE_URL format is correct
2. Ensure password is correct (no special characters need encoding)
3. Check Supabase project is running (not paused)
4. Try adding `?sslmode=require` to end of DATABASE_URL

```env
DATABASE_URL=postgresql://postgres:password@db.xxx.supabase.co:5432/postgres?sslmode=require
```

#### Error: "Port 8080 already in use"

**Cause:** Another application using port 8080

**Solution:**
1. Change PORT in `.env` to 8081 or 3000
2. Update frontend `VITE_API_URL` accordingly
3. Or find and kill process using port:

```powershell
# Find process on port 8080
netstat -ano | findstr :8080

# Kill process (replace PID with actual number)
taskkill /PID <PID> /F
```

#### Error: "go: module not found"

**Cause:** Dependencies not downloaded

**Solution:**
```powershell
# Clear module cache
go clean -modcache

# Redownload
go mod download

# Verify
go mod verify
```

#### Error: "Genesis block already exists"

**Cause:** Database already has data from previous run

**Solution:**
1. Option 1 - Keep existing blockchain (no action needed)
2. Option 2 - Reset database:
   - Go to Supabase SQL Editor
   - Run: `DROP TABLE IF EXISTS blocks, transactions, utxos CASCADE;`
   - Rerun migration script
   - Restart backend

### Frontend Issues

#### Error: "Cannot find module 'react'"

**Cause:** node_modules not installed

**Solution:**
```powershell
# Delete node_modules if exists
Remove-Item -Recurse -Force node_modules

# Delete package-lock.json
Remove-Item package-lock.json

# Reinstall
npm install
```

#### Error: "Port 5173 already in use"

**Cause:** Another Vite dev server running

**Solution:**
```powershell
# Change port
npm run dev -- --port 5174

# Or kill existing process
Get-Process -Name node | Stop-Process -Force
```

#### Error: "Failed to fetch" when calling API

**Cause:** Backend not running or wrong VITE_API_URL

**Solution:**
1. Ensure backend is running on port 8080
2. Check VITE_API_URL in `.env` is `http://localhost:8080/api`
3. Check browser console for CORS errors
4. Restart frontend after changing `.env`

```powershell
# Stop frontend (Ctrl+C)
# Restart
npm run dev
```

#### Error: "Supabase client initialization failed"

**Cause:** Wrong Supabase credentials

**Solution:**
1. Go to Supabase dashboard → Settings → API
2. Copy correct Project URL and anon key
3. Update `.env` file
4. Restart frontend

### Database Issues

#### Error: "relation does not exist"

**Cause:** Migration script not run or failed

**Solution:**
1. Go to Supabase SQL Editor
2. Check if tables exist:
```sql
SELECT table_name FROM information_schema.tables 
WHERE table_schema = 'public';
```
3. If no tables, rerun `001_initial_schema.sql`

#### Error: "permission denied"

**Cause:** RLS policies blocking access

**Solution:**
For testing, temporarily disable RLS:
```sql
ALTER TABLE users DISABLE ROW LEVEL SECURITY;
ALTER TABLE blocks DISABLE ROW LEVEL SECURITY;
ALTER TABLE transactions DISABLE ROW LEVEL SECURITY;
-- Repeat for other tables
```

**Note:** Re-enable for production!

### General Issues

#### Issue: Slow mining times

**Cause:** High PoW difficulty

**Solution:**
Edit `backend/blockchain/pow.go` line ~20:
```go
// Change from difficulty 5 to 4
difficulty := 4  // Faster mining for testing
```

#### Issue: Frontend not updating after changes

**Cause:** Browser cache

**Solution:**
1. Hard refresh: Ctrl + Shift + R (Windows)
2. Clear browser cache
3. Open DevTools → Network → Disable cache

#### Issue: Can't send transactions

**Cause:** Insufficient balance

**Solution:**
For testing, manually add balance:
1. Register a user
2. Note the wallet address
3. In Supabase SQL Editor:
```sql
-- Replace with your wallet address
INSERT INTO utxos (transaction_id, output_index, owner_address, amount, is_spent)
VALUES ('genesis-test', 0, 'YOUR_WALLET_ADDRESS', 100000000000, false);
```
4. Refresh frontend

---

## 📊 Verify Installation

### Backend Health Check

```powershell
# Test health endpoint
Invoke-WebRequest http://localhost:8080/health

# Should return: {"status":"ok","message":"Server is running"}
```

### Database Check

```sql
-- In Supabase SQL Editor
-- Count tables
SELECT COUNT(*) FROM information_schema.tables 
WHERE table_schema = 'public';
-- Should return: 7

-- Check genesis block
SELECT * FROM blocks WHERE block_number = 0;
-- Should return 1 row
```

### Frontend Check

Open http://localhost:5173 and verify:
- [ ] Login page loads
- [ ] Can navigate to Register page
- [ ] No console errors (F12 → Console)
- [ ] Tailwind styles applied

---

## 🎯 Next Steps After Setup

### 1. Create Test Data

```powershell
# Use the API to create test users and transactions
# Or use the frontend to:
# - Register multiple users
# - Send transactions between them
# - View blocks and transactions
```

### 2. Test Zakat System

```sql
-- In Supabase SQL Editor, create a user with eligible balance
-- (Account must be 30+ days old, balance >= 85 ZKC)

-- 1. Create user (via frontend registration)
-- 2. Manually set created_at to 31 days ago
UPDATE users 
SET created_at = created_at - INTERVAL '31 days'
WHERE username = 'testuser';

-- 3. Add 100 ZKC balance
INSERT INTO utxos (transaction_id, output_index, owner_address, amount, is_spent)
VALUES ('test-balance', 0, 'USER_WALLET_ADDRESS', 10000000000, false);

-- 4. Wait for next daily Zakat run (00:00 UTC) or manually trigger
```

### 3. Explore All Features

- **Dashboard:** View balance and stats
- **Send Money:** Create transactions
- **Wallet Profile:** View and export keys
- **Beneficiaries:** Save frequent recipients
- **Transaction History:** View all transactions
- **Block Explorer:** Browse blockchain
- **Reports:** Financial analytics
- **Logs:** System activity

### 4. Test Mining

```powershell
# In backend, watch console for mining logs
# Send multiple transactions to trigger mining
# Should see: "Mining block..." → "Block mined in X seconds"
```

### 5. Deploy to Production

Follow deployment guide in README.md for:
- Backend → Railway/Render
- Frontend → Vercel/Netlify
- Database → Supabase (already done)

---

## 📚 Additional Resources

### Documentation
- Main README: `d:\blockchainproject\README.md`
- Backend README: `d:\blockchainproject\backend\README.md`
- Frontend README: `d:\blockchainproject\frontend\README.md`
- Supabase README: `d:\blockchainproject\supabase\README.md`
- Project Summary: `d:\blockchainproject\PROJECT_COMPLETE.md`

### API Testing
Use Postman or Thunder Client to test API:
1. Import endpoints from README.md
2. Test registration: POST http://localhost:8080/api/auth/register
3. Test login: POST http://localhost:8080/api/auth/login
4. Use returned JWT token for authenticated requests

### Database Management
- Supabase Dashboard: https://app.supabase.com
- SQL Editor: Run queries and view data
- Table Editor: Browse and edit records visually
- Authentication: Manage users (optional)

---

## 🎓 Learning Resources

### Blockchain Concepts
- UTXO Model: See `backend/blockchain/utxo.go`
- Proof of Work: See `backend/blockchain/pow.go`
- Digital Signatures: See `backend/crypto/signature.go`
- Merkle Trees: See `backend/blockchain/merkle.go`

### Go Development
- Tour of Go: https://tour.golang.org/
- Go by Example: https://gobyexample.com/
- Gin Framework: https://gin-gonic.com/docs/

### React Development
- React Docs: https://react.dev/
- TypeScript Handbook: https://www.typescriptlang.org/docs/
- Vite Guide: https://vitejs.dev/guide/
- Tailwind CSS: https://tailwindcss.com/docs

---

## 💡 Tips for Development

### Backend Development

```powershell
# Auto-reload on changes (install air)
go install github.com/cosmtrek/air@latest

# Run with air
cd backend
air
```

### Frontend Development

```powershell
# Frontend already has hot reload built-in
npm run dev

# Build for production
npm run build

# Preview production build
npm run preview
```

### Database Development

```sql
-- Useful queries for development

-- View all users
SELECT username, email, wallet_address FROM users;

-- View all blocks
SELECT block_number, hash, timestamp FROM blocks ORDER BY block_number DESC;

-- View recent transactions
SELECT transaction_id, amount, transaction_type, created_at 
FROM transactions 
ORDER BY created_at DESC 
LIMIT 10;

-- Calculate user balance
SELECT 
    u.username,
    SUM(ut.amount) / 100000000.0 AS balance_zkc
FROM users u
LEFT JOIN utxos ut ON ut.owner_address = u.wallet_address AND ut.is_spent = false
GROUP BY u.id, u.username;
```

---

## ✅ Installation Complete!

If you've followed all steps successfully, you should now have:

- ✅ Backend running on http://localhost:8080
- ✅ Frontend running on http://localhost:5173
- ✅ Database setup in Supabase
- ✅ Genesis block created
- ✅ Zakat scheduler running
- ✅ All pages accessible

**Start using ZakatChain!** Register an account, explore features, and test the blockchain.

---

## 🆘 Need Help?

If you encounter any issues:

1. **Check this guide's Troubleshooting section**
2. **Review console logs** (backend terminal and browser DevTools)
3. **Check environment variables** (`.env` files)
4. **Verify Supabase connection** (SQL Editor queries)
5. **Create GitHub Issue** with error details

---

**Happy Coding! 🚀**

*ZakatChain - Making Zakat Easy, Transparent, and Automated*

# ZakatChain Backend

Go backend server for ZakatChain - A decentralized cryptocurrency wallet with automated Zakat deduction.

## Features

- Custom blockchain implementation with UTXO model
- Proof of Work (PoW) consensus with adjustable difficulty
- Ed25519 digital signatures
- Automated Zakat deduction (2.5% monthly)
- RESTful API with JWT authentication
- PostgreSQL database via Supabase
- Real-time transaction processing
- Block explorer functionality

## Tech Stack

- Go 1.21+
- Gin Web Framework
- GORM (PostgreSQL)
- Supabase (Auth + Database)
- Ed25519 cryptography
- JWT authentication

## Prerequisites

- Go 1.21 or higher
- PostgreSQL database (or Supabase account)
- Environment variables configured

## Installation

```bash
# Install dependencies
go mod download

# Copy environment file
cp .env.example .env

# Edit .env with your configuration
# nano .env

# Run the server
go run main.go
```

## Environment Variables

See `.env.example` for all required environment variables.

## API Endpoints

### Authentication
- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login
- `POST /api/auth/verify` - Verify JWT token

### Wallet
- `GET /api/wallet/info` - Get wallet info
- `GET /api/wallet/balance` - Get balance
- `GET /api/wallet/utxos` - Get UTXOs
- `POST /api/wallet/export-key` - Export private key

### Transactions
- `POST /api/transaction/send` - Send transaction
- `GET /api/transaction/history` - Transaction history
- `GET /api/transaction/:tx_id` - Get transaction by ID

### Blockchain
- `GET /api/blockchain/blocks` - Get all blocks
- `GET /api/blockchain/blocks/:id` - Get specific block
- `POST /api/mining/mine` - Mine pending transactions

### Reports
- `GET /api/reports/dashboard` - Dashboard stats
- `GET /api/reports/monthly` - Monthly report
- `GET /api/reports/zakat` - Zakat history

## Deployment

### Using Docker

```bash
docker build -t zakatchain-backend .
docker run -p 8080:8080 --env-file .env zakatchain-backend
```

### Using Render/Railway

1. Connect your Git repository
2. Set environment variables
3. Deploy

## License

MIT

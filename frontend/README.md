# ZakatChain Frontend

React + TypeScript + Vite frontend for ZakatChain.

## Features

- Modern React 18 with TypeScript
- Vite for fast development
- Tailwind CSS for styling
- Complete wallet management UI
- Real-time transaction tracking
- Block explorer interface
- Reports and analytics
- System logs viewer

## Installation

```bash
npm install
```

## Development

```bash
npm run dev
```

## Build

```bash
npm run build
```

## Environment Variables

Copy `.env.example` to `.env` and configure:

```
VITE_API_URL=http://localhost:8080/api
VITE_SUPABASE_URL=https://your-project.supabase.co
VITE_SUPABASE_ANON_KEY=your-anon-key
```

## Deployment

Deploy to Vercel, Netlify, or any static hosting:

```bash
npm run build
# Upload dist/ folder
```

## Pages

- `/login` - Login page
- `/register` - Registration page
- `/dashboard` - Main dashboard
- `/send` - Send money page
- `/wallet` - Wallet profile and keys
- `/beneficiaries` - Manage beneficiaries
- `/transactions` - Transaction history
- `/blocks` - Block explorer
- `/reports` - Financial reports
- `/logs` - System logs

## Tech Stack

- React 18
- TypeScript
- Vite
- Tailwind CSS
- React Router DOM
- Axios
- Lucide Icons

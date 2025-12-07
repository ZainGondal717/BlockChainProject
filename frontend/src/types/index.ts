export interface User {
  id: number
  email: string
  full_name: string
  cnic?: string
  wallet_id: string
  public_key: string
  zakat_enabled: boolean
  last_zakat_date?: string
  created_at: string
  updated_at: string
}

export interface Transaction {
  id: number
  tx_id: string
  block_hash?: string
  sender_wallet_id: string
  receiver_wallet_id: string
  amount: number
  fee: number
  note: string
  type: 'normal' | 'zakat_deduction' | 'mining_reward' | 'genesis'
  public_key: string
  signature: string
  status: 'pending' | 'confirmed' | 'failed'
  timestamp: string
  created_at: string
}

export interface Block {
  index: number
  timestamp: string
  transactions: Transaction[]
  previous_hash: string
  hash: string
  nonce: number
  merkle_root: string
  difficulty: number
  miner_wallet: string
}

export interface UTXO {
  utxo_id: string
  transaction_id: string
  wallet_id: string
  amount: number
  output_index: number
  spent: boolean
  spent_in_tx?: string
  block_hash: string
  created_at: string
}

export interface Beneficiary {
  id: number
  user_id: number
  name: string
  wallet_id: string
  note?: string
  is_favorite: boolean
  created_at: string
  updated_at: string
}

export interface ZakatRecord {
  id: number
  user_id: number
  wallet_id: string
  amount: number
  balance_before: number
  transaction_id: string
  created_at: string
}

export interface SystemLog {
  id: number
  user_id?: number
  action: string
  details: string
  ip_address: string
  success: boolean
  created_at: string
}

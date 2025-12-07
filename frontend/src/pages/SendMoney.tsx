import { useState, useEffect } from 'react'
import Layout from '../components/Layout'
import LoadingSpinner from '../components/LoadingSpinner'
import Toast, { ToastType } from '../components/Toast'
import { Send, Users } from 'lucide-react'
import api from '../lib/api'
import { Beneficiary } from '../types'

const SendMoney = () => {
  const [receiverWallet, setReceiverWallet] = useState('')
  const [amount, setAmount] = useState('')
  const [note, setNote] = useState('')
  const [password, setPassword] = useState('')
  const [loading, setLoading] = useState(false)
  const [balance, setBalance] = useState(0)
  const [beneficiaries, setBeneficiaries] = useState<Beneficiary[]>([])
  const [toast, setToast] = useState<{ message: string; type: ToastType } | null>(null)

  useEffect(() => {
    fetchData()
  }, [])

  const fetchData = async () => {
    try {
      const [balanceRes, beneficiariesRes] = await Promise.all([
        api.get('/wallet/balance'),
        api.get('/beneficiaries')
      ])
      setBalance(balanceRes.data.balance)
      setBeneficiaries(beneficiariesRes.data.beneficiaries || [])
    } catch (error) {
      console.error('Failed to fetch data:', error)
    }
  }

  const handleSend = async (e: React.FormEvent) => {
    e.preventDefault()
    setLoading(true)

    try {
      const amountSatoshis = Math.floor(parseFloat(amount) * 100000000)
      
      const response = await api.post('/transaction/send', {
        receiver_wallet_id: receiverWallet,
        amount: amountSatoshis,
        note,
        password
      })

      setToast({ message: 'Transaction sent successfully! Mining in progress...', type: 'success' })
      
      // Reset form
      setReceiverWallet('')
      setAmount('')
      setNote('')
      setPassword('')
      
      // Refresh balance
      fetchData()
    } catch (error: any) {
      setToast({
        message: error.response?.data?.error || 'Transaction failed',
        type: 'error'
      })
    } finally {
      setLoading(false)
    }
  }

  const selectBeneficiary = (wallet: string, name: string) => {
    setReceiverWallet(wallet)
    setNote(`Payment to ${name}`)
  }

  const formatBalance = (bal: number) => (bal / 100000000).toFixed(8)

  return (
    <Layout>
      {toast && <Toast message={toast.message} type={toast.type} onClose={() => setToast(null)} />}
      
      <div className="max-w-4xl mx-auto space-y-8">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">Send Money</h1>
          <p className="text-gray-600 mt-2">
            Available Balance: <span className="font-bold text-primary-600">{formatBalance(balance)} ZKC</span>
          </p>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* Send Form */}
          <div className="lg:col-span-2 card">
            <h2 className="text-xl font-bold text-gray-900 mb-6">Transaction Details</h2>
            
            <form onSubmit={handleSend} className="space-y-4">
              <div>
                <label className="label">Receiver Wallet ID</label>
                <input
                  type="text"
                  value={receiverWallet}
                  onChange={(e) => setReceiverWallet(e.target.value)}
                  className="input-field font-mono text-sm"
                  placeholder="Enter wallet ID (SHA-256 hash)"
                  required
                />
              </div>

              <div>
                <label className="label">Amount (ZKC)</label>
                <input
                  type="number"
                  step="0.00000001"
                  value={amount}
                  onChange={(e) => setAmount(e.target.value)}
                  className="input-field"
                  placeholder="0.00000000"
                  required
                />
                <p className="text-sm text-gray-500 mt-1">
                  Transaction Fee: <span className="font-medium text-green-600">FREE (0 ZKC)</span>
                </p>
              </div>

              <div>
                <label className="label">Note (Optional)</label>
                <textarea
                  value={note}
                  onChange={(e) => setNote(e.target.value)}
                  className="input-field"
                  rows={3}
                  placeholder="Add a note for this transaction"
                />
              </div>

              <div>
                <label className="label">Password</label>
                <input
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  className="input-field"
                  placeholder="Enter your password to sign transaction"
                  required
                />
              </div>

              <button
                type="submit"
                disabled={loading || parseFloat(amount) <= 0}
                className="btn-primary w-full flex items-center justify-center gap-2"
              >
                <Send className="h-5 w-5" />
                {loading ? 'Sending...' : 'Send Transaction'}
              </button>
            </form>
          </div>

          {/* Beneficiaries */}
          <div className="card">
            <h2 className="text-xl font-bold text-gray-900 mb-4 flex items-center gap-2">
              <Users className="h-5 w-5" />
              Beneficiaries
            </h2>
            
            {beneficiaries.length === 0 ? (
              <p className="text-gray-500 text-sm">No beneficiaries yet</p>
            ) : (
              <div className="space-y-2">
                {beneficiaries.map((ben) => (
                  <button
                    key={ben.id}
                    onClick={() => selectBeneficiary(ben.wallet_id, ben.name)}
                    className="w-full text-left p-3 bg-gray-50 hover:bg-primary-50 rounded-lg transition-colors"
                  >
                    <p className="font-medium text-gray-900">{ben.name}</p>
                    <p className="text-xs text-gray-500 truncate">{ben.wallet_id}</p>
                  </button>
                ))}
              </div>
            )}
            
            <a
              href="/beneficiaries"
              className="block mt-4 text-center text-primary-600 hover:text-primary-700 text-sm font-medium"
            >
              Manage Beneficiaries →
            </a>
          </div>
        </div>

        {/* Info */}
        <div className="card bg-blue-50 border-l-4 border-blue-500">
          <h3 className="font-bold text-blue-900 mb-2">📘 How it works</h3>
          <ul className="text-sm text-blue-800 space-y-1 list-disc list-inside">
            <li>Your transaction will be digitally signed with your Ed25519 private key</li>
            <li>It will be added to the pending transaction pool</li>
            <li>A miner will include it in the next block (usually within minutes)</li>
            <li>Once mined, the transaction is permanently recorded on the blockchain</li>
            <li>All transactions are zero-fee on ZakatChain!</li>
          </ul>
        </div>
      </div>
    </Layout>
  )
}

export default SendMoney

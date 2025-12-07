import { useState, useEffect } from 'react'
import Layout from '../components/Layout'
import LoadingSpinner from '../components/LoadingSpinner'
import Toast, { ToastType } from '../components/Toast'
import { Wallet, Copy, Key, Eye, EyeOff, Download } from 'lucide-react'
import api from '../lib/api'

const WalletProfile = () => {
  const user = JSON.parse(localStorage.getItem('user') || '{}')
  const [balance, setBalance] = useState(0)
  const [utxoCount, setUtxoCount] = useState(0)
  const [loading, setLoading] = useState(true)
  const [showPrivateKey, setShowPrivateKey] = useState(false)
  const [privateKey, setPrivateKey] = useState('')
  const [password, setPassword] = useState('')
  const [exporting, setExporting] = useState(false)
  const [toast, setToast] = useState<{ message: string; type: ToastType } | null>(null)

  useEffect(() => {
    fetchWalletData()
  }, [])

  const fetchWalletData = async () => {
    try {
      const response = await api.get('/wallet/info')
      setBalance(response.data.balance)
      setUtxoCount(response.data.utxo_count)
    } catch (error) {
      console.error('Failed to fetch wallet data:', error)
    } finally {
      setLoading(false)
    }
  }

  const copyToClipboard = (text: string, label: string) => {
    navigator.clipboard.writeText(text)
    setToast({ message: `${label} copied to clipboard!`, type: 'success' })
  }

  const handleExportKey = async () => {
    if (!password) {
      setToast({ message: 'Please enter your password', type: 'error' })
      return
    }

    setExporting(true)
    try {
      const response = await api.post('/wallet/export-key', { password })
      setPrivateKey(response.data.private_key)
      setShowPrivateKey(true)
      setToast({ message: 'Private key exported successfully', type: 'success' })
    } catch (error: any) {
      setToast({
        message: error.response?.data?.error || 'Failed to export private key',
        type: 'error'
      })
    } finally {
      setExporting(false)
    }
  }

  const downloadKeyAsFile = () => {
    const keyData = {
      wallet_id: user.wallet_id,
      public_key: user.public_key,
      private_key: privateKey,
      exported_at: new Date().toISOString()
    }

    const blob = new Blob([JSON.stringify(keyData, null, 2)], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `zakatchain-wallet-${user.wallet_id.slice(0, 8)}.json`
    a.click()
    
    setToast({ message: 'Wallet backup downloaded!', type: 'success' })
  }

  const formatBalance = (bal: number) => (bal / 100000000).toFixed(8)

  if (loading) return <LoadingSpinner />

  return (
    <Layout>
      {toast && <Toast message={toast.message} type={toast.type} onClose={() => setToast(null)} />}
      
      <div className="max-w-4xl mx-auto space-y-8">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">Wallet Profile</h1>
          <p className="text-gray-600 mt-2">Your cryptographic wallet information and keys</p>
        </div>

        {/* Balance Card */}
        <div className="card bg-gradient-to-br from-primary-500 to-primary-700 text-white">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-primary-100 text-sm">Current Balance</p>
              <p className="text-4xl font-bold mt-2">{formatBalance(balance)} ZKC</p>
              <p className="text-primary-100 text-sm mt-2">{utxoCount} unspent outputs (UTXOs)</p>
            </div>
            <Wallet className="h-16 w-16 text-primary-200" />
          </div>
        </div>

        {/* Wallet ID */}
        <div className="card">
          <h2 className="text-xl font-bold text-gray-900 mb-4">Wallet ID</h2>
          <div className="flex items-center gap-3">
            <div className="flex-1 p-3 bg-gray-50 rounded-lg font-mono text-sm break-all">
              {user.wallet_id}
            </div>
            <button
              onClick={() => copyToClipboard(user.wallet_id, 'Wallet ID')}
              className="btn-secondary"
            >
              <Copy className="h-4 w-4" />
            </button>
          </div>
          <p className="text-sm text-gray-500 mt-2">
            This is your public wallet address. Share this to receive payments.
          </p>
        </div>

        {/* Public Key */}
        <div className="card">
          <h2 className="text-xl font-bold text-gray-900 mb-4">Public Key (Ed25519)</h2>
          <div className="flex items-center gap-3">
            <div className="flex-1 p-3 bg-gray-50 rounded-lg font-mono text-sm break-all">
              {user.public_key}
            </div>
            <button
              onClick={() => copyToClipboard(user.public_key, 'Public Key')}
              className="btn-secondary"
            >
              <Copy className="h-4 w-4" />
            </button>
          </div>
          <p className="text-sm text-gray-500 mt-2">
            Your Ed25519 public key used to verify transaction signatures.
          </p>
        </div>

        {/* Private Key Export */}
        <div className="card border-2 border-red-200">
          <h2 className="text-xl font-bold text-red-900 mb-4 flex items-center gap-2">
            <Key className="h-5 w-5" />
            Private Key (Export)
          </h2>
          
          <div className="bg-red-50 border-l-4 border-red-500 p-4 mb-4">
            <p className="text-red-800 font-medium">⚠️ Warning</p>
            <p className="text-red-700 text-sm mt-1">
              Never share your private key with anyone! Anyone with access to your private key
              can spend your funds. Only export if you need to backup or restore your wallet.
            </p>
          </div>

          {!showPrivateKey ? (
            <div className="space-y-4">
              <div>
                <label className="label">Enter Password to Export</label>
                <input
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  className="input-field"
                  placeholder="Your account password"
                />
              </div>
              <button
                onClick={handleExportKey}
                disabled={exporting || !password}
                className="btn-primary"
              >
                {exporting ? 'Exporting...' : 'Export Private Key'}
              </button>
            </div>
          ) : (
            <div className="space-y-4">
              <div className="flex items-center gap-3">
                <div className="flex-1 p-3 bg-red-50 rounded-lg font-mono text-sm break-all">
                  {privateKey}
                </div>
                <button
                  onClick={() => copyToClipboard(privateKey, 'Private Key')}
                  className="btn-secondary"
                >
                  <Copy className="h-4 w-4" />
                </button>
              </div>
              <div className="flex gap-3">
                <button
                  onClick={downloadKeyAsFile}
                  className="btn-primary flex items-center gap-2"
                >
                  <Download className="h-4 w-4" />
                  Download as JSON
                </button>
                <button
                  onClick={() => {
                    setShowPrivateKey(false)
                    setPrivateKey('')
                    setPassword('')
                  }}
                  className="btn-secondary"
                >
                  Hide
                </button>
              </div>
            </div>
          )}
        </div>

        {/* Account Info */}
        <div className="card">
          <h2 className="text-xl font-bold text-gray-900 mb-4">Account Information</h2>
          <div className="space-y-3">
            <div className="flex justify-between">
              <span className="text-gray-600">Full Name</span>
              <span className="font-medium">{user.full_name}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-gray-600">Email</span>
              <span className="font-medium">{user.email}</span>
            </div>
            {user.cnic && (
              <div className="flex justify-between">
                <span className="text-gray-600">CNIC</span>
                <span className="font-medium">{user.cnic}</span>
              </div>
            )}
            <div className="flex justify-between">
              <span className="text-gray-600">Zakat Auto-Deduction</span>
              <span className={`font-medium ${user.zakat_enabled ? 'text-green-600' : 'text-red-600'}`}>
                {user.zakat_enabled ? '✓ Enabled' : '✗ Disabled'}
              </span>
            </div>
          </div>
        </div>
      </div>
    </Layout>
  )
}

export default WalletProfile

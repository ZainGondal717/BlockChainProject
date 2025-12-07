import { useState, useEffect } from 'react'
import Layout from '../components/Layout'
import LoadingSpinner from '../components/LoadingSpinner'
import { History, Send, ArrowDownLeft, Coins, Filter } from 'lucide-react'
import api from '../lib/api'
import { Transaction } from '../types'

const TransactionHistory = () => {
  const [transactions, setTransactions] = useState<Transaction[]>([])
  const [filteredTxs, setFilteredTxs] = useState<Transaction[]>([])
  const [loading, setLoading] = useState(true)
  const [filter, setFilter] = useState('all')
  const user = JSON.parse(localStorage.getItem('user') || '{}')

  useEffect(() => {
    fetchTransactions()
  }, [])

  useEffect(() => {
    applyFilter()
  }, [transactions, filter])

  const fetchTransactions = async () => {
    try {
      const response = await api.get('/transaction/history')
      setTransactions(response.data.transactions || [])
    } catch (error) {
      console.error('Failed to fetch transactions:', error)
    } finally {
      setLoading(false)
    }
  }

  const applyFilter = () => {
    let filtered = [...transactions]
    
    if (filter === 'sent') {
      filtered = filtered.filter(tx => tx.sender_wallet_id === user.wallet_id)
    } else if (filter === 'received') {
      filtered = filtered.filter(tx => tx.receiver_wallet_id === user.wallet_id)
    } else if (filter === 'zakat') {
      filtered = filtered.filter(tx => tx.type === 'zakat_deduction')
    } else if (filter === 'pending') {
      filtered = filtered.filter(tx => tx.status === 'pending')
    }
    
    setFilteredTxs(filtered)
  }

  const formatAmount = (amount: number) => (amount / 100000000).toFixed(8) + ' ZKC'

  const getTxIcon = (tx: Transaction) => {
    if (tx.type === 'zakat_deduction') return <Coins className="h-5 w-5" />
    if (tx.sender_wallet_id === user.wallet_id) return <Send className="h-5 w-5" />
    return <ArrowDownLeft className="h-5 w-5" />
  }

  const getTxColor = (tx: Transaction) => {
    if (tx.type === 'zakat_deduction') return 'bg-zakat-100 text-zakat-700'
    if (tx.sender_wallet_id === user.wallet_id) return 'bg-red-100 text-red-700'
    return 'bg-green-100 text-green-700'
  }

  if (loading) return <LoadingSpinner />

  return (
    <Layout>
      <div className="space-y-8">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">Transaction History</h1>
          <p className="text-gray-600 mt-2">View all your transactions on the blockchain</p>
        </div>

        {/* Filter */}
        <div className="card">
          <div className="flex items-center gap-4 flex-wrap">
            <Filter className="h-5 w-5 text-gray-600" />
            <div className="flex gap-2 flex-wrap">
              {['all', 'sent', 'received', 'zakat', 'pending'].map((f) => (
                <button
                  key={f}
                  onClick={() => setFilter(f)}
                  className={`px-4 py-2 rounded-lg text-sm font-medium transition-colors ${
                    filter === f
                      ? 'bg-primary-600 text-white'
                      : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
                  }`}
                >
                  {f.charAt(0).toUpperCase() + f.slice(1)}
                </button>
              ))}
            </div>
            <div className="ml-auto text-sm text-gray-600">
              Showing {filteredTxs.length} of {transactions.length} transactions
            </div>
          </div>
        </div>

        {/* Transactions */}
        {filteredTxs.length === 0 ? (
          <div className="card text-center py-12">
            <History className="h-16 w-16 mx-auto text-gray-400 mb-4" />
            <h3 className="text-lg font-medium text-gray-900 mb-2">No transactions found</h3>
            <p className="text-gray-600">Start sending or receiving money to see transactions here</p>
          </div>
        ) : (
          <div className="card overflow-x-auto">
            <table className="w-full">
              <thead className="border-b-2 border-gray-200">
                <tr>
                  <th className="text-left py-3 px-4 text-sm font-medium text-gray-600">Type</th>
                  <th className="text-left py-3 px-4 text-sm font-medium text-gray-600">Date</th>
                  <th className="text-left py-3 px-4 text-sm font-medium text-gray-600">Amount</th>
                  <th className="text-left py-3 px-4 text-sm font-medium text-gray-600">From/To</th>
                  <th className="text-left py-3 px-4 text-sm font-medium text-gray-600">Status</th>
                  <th className="text-left py-3 px-4 text-sm font-medium text-gray-600">TX ID</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-100">
                {filteredTxs.map((tx) => (
                  <tr key={tx.tx_id} className="hover:bg-gray-50">
                    <td className="py-4 px-4">
                      <div className={`inline-flex items-center gap-2 px-3 py-1 rounded-full ${getTxColor(tx)}`}>
                        {getTxIcon(tx)}
                        <span className="text-sm font-medium">
                          {tx.type === 'zakat_deduction' ? 'Zakat' :
                           tx.sender_wallet_id === user.wallet_id ? 'Sent' : 'Received'}
                        </span>
                      </div>
                    </td>
                    <td className="py-4 px-4 text-sm text-gray-600">
                      {new Date(tx.timestamp).toLocaleString()}
                    </td>
                    <td className="py-4 px-4">
                      <span className={`font-bold ${
                        tx.sender_wallet_id === user.wallet_id ? 'text-red-600' : 'text-green-600'
                      }`}>
                        {tx.sender_wallet_id === user.wallet_id ? '-' : '+'}
                        {formatAmount(tx.amount)}
                      </span>
                    </td>
                    <td className="py-4 px-4 text-sm font-mono text-gray-600">
                      {tx.sender_wallet_id === user.wallet_id
                        ? tx.receiver_wallet_id.slice(0, 16) + '...'
                        : tx.sender_wallet_id.slice(0, 16) + '...'}
                    </td>
                    <td className="py-4 px-4">
                      <span className={`px-2 py-1 rounded-full text-xs font-medium ${
                        tx.status === 'confirmed' ? 'bg-green-100 text-green-800' :
                        tx.status === 'pending' ? 'bg-yellow-100 text-yellow-800' :
                        'bg-red-100 text-red-800'
                      }`}>
                        {tx.status}
                      </span>
                    </td>
                    <td className="py-4 px-4 text-sm font-mono text-gray-600">
                      {tx.tx_id.slice(0, 12)}...
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </Layout>
  )
}

export default TransactionHistory

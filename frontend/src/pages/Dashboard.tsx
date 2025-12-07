import { useEffect, useState } from 'react'
import Layout from '../components/Layout'
import StatCard from '../components/StatCard'
import LoadingSpinner from '../components/LoadingSpinner'
import { Wallet, Send, ArrowDownLeft, Coins, TrendingUp, Activity } from 'lucide-react'
import api from '../lib/api'
import { Transaction } from '../types'

const Dashboard = () => {
  const [stats, setStats] = useState<any>(null)
  const [recentTransactions, setRecentTransactions] = useState<Transaction[]>([])
  const [balance, setBalance] = useState<number>(0)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fetchDashboardData()
  }, [])

  const fetchDashboardData = async () => {
    try {
      const [statsRes, balanceRes, txRes] = await Promise.all([
        api.get('/reports/dashboard'),
        api.get('/wallet/balance'),
        api.get('/transaction/history')
      ])

      setStats(statsRes.data)
      setBalance(balanceRes.data.balance)
      setRecentTransactions(txRes.data.transactions.slice(0, 5))
    } catch (error) {
      console.error('Failed to fetch dashboard data:', error)
    } finally {
      setLoading(false)
    }
  }

  const formatAmount = (amount: number) => {
    return (amount / 100000000).toFixed(8) + ' ZKC'
  }

  if (loading) return <LoadingSpinner />

  return (
    <Layout>
      <div className="space-y-8">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">Dashboard</h1>
          <p className="text-gray-600 mt-2">Welcome back! Here's your wallet overview.</p>
        </div>

        {/* Stats Grid */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
          <StatCard
            title="Current Balance"
            value={formatAmount(balance)}
            icon={<Wallet className="h-6 w-6" />}
            color="primary"
          />
          <StatCard
            title="Total Sent"
            value={stats?.sent_count || 0}
            icon={<Send className="h-6 w-6" />}
            color="blue"
            trend={`${formatAmount(stats?.sent_amount || 0)}`}
          />
          <StatCard
            title="Total Received"
            value={stats?.received_count || 0}
            icon={<ArrowDownLeft className="h-6 w-6" />}
            color="green"
            trend={`${formatAmount(stats?.received_amount || 0)}`}
          />
          <StatCard
            title="Total Zakat Paid"
            value={formatAmount(stats?.total_zakat || 0)}
            icon={<Coins className="h-6 w-6" />}
            color="zakat"
            trend={`${stats?.zakat_count || 0} deductions`}
          />
        </div>

        {/* Quick Actions */}
        <div className="card">
          <h2 className="text-xl font-bold text-gray-900 mb-4">Quick Actions</h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <a
              href="/send"
              className="flex items-center justify-center gap-3 p-4 bg-primary-50 hover:bg-primary-100 rounded-lg transition-colors"
            >
              <Send className="h-5 w-5 text-primary-600" />
              <span className="font-medium text-primary-900">Send Money</span>
            </a>
            <a
              href="/wallet"
              className="flex items-center justify-center gap-3 p-4 bg-blue-50 hover:bg-blue-100 rounded-lg transition-colors"
            >
              <Wallet className="h-5 w-5 text-blue-600" />
              <span className="font-medium text-blue-900">View Wallet</span>
            </a>
            <a
              href="/reports"
              className="flex items-center justify-center gap-3 p-4 bg-green-50 hover:bg-green-100 rounded-lg transition-colors"
            >
              <TrendingUp className="h-5 w-5 text-green-600" />
              <span className="font-medium text-green-900">View Reports</span>
            </a>
          </div>
        </div>

        {/* Recent Transactions */}
        <div className="card">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-xl font-bold text-gray-900">Recent Transactions</h2>
            <a href="/transactions" className="text-primary-600 hover:text-primary-700 text-sm font-medium">
              View All →
            </a>
          </div>

          {recentTransactions.length === 0 ? (
            <div className="text-center py-8 text-gray-500">
              <Activity className="h-12 w-12 mx-auto mb-3 opacity-50" />
              <p>No transactions yet</p>
            </div>
          ) : (
            <div className="space-y-3">
              {recentTransactions.map((tx) => (
                <div
                  key={tx.tx_id}
                  className="flex items-center justify-between p-4 bg-gray-50 rounded-lg"
                >
                  <div className="flex items-center gap-3">
                    <div
                      className={`p-2 rounded-full ${
                        tx.type === 'zakat_deduction'
                          ? 'bg-zakat-100 text-zakat-700'
                          : tx.sender_wallet_id === JSON.parse(localStorage.getItem('user') || '{}').wallet_id
                          ? 'bg-red-100 text-red-700'
                          : 'bg-green-100 text-green-700'
                      }`}
                    >
                      {tx.type === 'zakat_deduction' ? (
                        <Coins className="h-4 w-4" />
                      ) : tx.sender_wallet_id === JSON.parse(localStorage.getItem('user') || '{}').wallet_id ? (
                        <Send className="h-4 w-4" />
                      ) : (
                        <ArrowDownLeft className="h-4 w-4" />
                      )}
                    </div>
                    <div>
                      <p className="font-medium text-gray-900">
                        {tx.type === 'zakat_deduction'
                          ? 'Zakat Deduction'
                          : tx.sender_wallet_id === JSON.parse(localStorage.getItem('user') || '{}').wallet_id
                          ? 'Sent'
                          : 'Received'}
                      </p>
                      <p className="text-sm text-gray-500">{new Date(tx.timestamp).toLocaleDateString()}</p>
                    </div>
                  </div>
                  <div className="text-right">
                    <p className={`font-bold ${
                      tx.sender_wallet_id === JSON.parse(localStorage.getItem('user') || '{}').wallet_id
                        ? 'text-red-600'
                        : 'text-green-600'
                    }`}>
                      {tx.sender_wallet_id === JSON.parse(localStorage.getItem('user') || '{}').wallet_id ? '-' : '+'}
                      {formatAmount(tx.amount)}
                    </p>
                    <p className="text-xs text-gray-500">{tx.status}</p>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </Layout>
  )
}

export default Dashboard

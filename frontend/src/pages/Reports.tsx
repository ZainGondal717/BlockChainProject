import { useState, useEffect } from 'react'
import Layout from '../components/Layout'
import LoadingSpinner from '../components/LoadingSpinner'
import { FileText, TrendingUp, Coins, Calendar } from 'lucide-react'
import api from '../lib/api'

const Reports = () => {
  const [dashboardStats, setDashboardStats] = useState<any>(null)
  const [zakatReport, setZakatReport] = useState<any>(null)
  const [monthlyReport, setMonthlyReport] = useState<any>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fetchReports()
  }, [])

  const fetchReports = async () => {
    try {
      const [dashRes, zakatRes, monthlyRes] = await Promise.all([
        api.get('/reports/dashboard'),
        api.get('/reports/zakat'),
        api.get('/reports/monthly')
      ])
      setDashboardStats(dashRes.data)
      setZakatReport(zakatRes.data)
      setMonthlyReport(monthlyRes.data)
    } catch (error) {
      console.error('Failed to fetch reports:', error)
    } finally {
      setLoading(false)
    }
  }

  const formatAmount = (amount: number) => (amount / 100000000).toFixed(8) + ' ZKC'

  if (loading) return <LoadingSpinner />

  return (
    <Layout>
      <div className="space-y-8">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">Financial Reports</h1>
          <p className="text-gray-600 mt-2">Track your transaction history and zakat payments</p>
        </div>

        {/* Overview Stats */}
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div className="card">
            <TrendingUp className="h-8 w-8 text-green-600 mb-3" />
            <p className="text-sm text-gray-600">Total Received</p>
            <p className="text-2xl font-bold text-green-600">{formatAmount(dashboardStats?.received_amount || 0)}</p>
            <p className="text-sm text-gray-500 mt-1">{dashboardStats?.received_count || 0} transactions</p>
          </div>
          <div className="card">
            <TrendingUp className="h-8 w-8 text-red-600 mb-3 rotate-180" />
            <p className="text-sm text-gray-600">Total Sent</p>
            <p className="text-2xl font-bold text-red-600">{formatAmount(dashboardStats?.sent_amount || 0)}</p>
            <p className="text-sm text-gray-500 mt-1">{dashboardStats?.sent_count || 0} transactions</p>
          </div>
          <div className="card bg-zakat-50">
            <Coins className="h-8 w-8 text-zakat-700 mb-3" />
            <p className="text-sm text-zakat-900 font-medium">Total Zakat Paid</p>
            <p className="text-2xl font-bold text-zakat-700">{formatAmount(dashboardStats?.total_zakat || 0)}</p>
            <p className="text-sm text-zakat-600 mt-1">{dashboardStats?.zakat_count || 0} deductions</p>
          </div>
        </div>

        {/* Monthly Report */}
        {monthlyReport && (
          <div className="card">
            <h2 className="text-xl font-bold text-gray-900 mb-4 flex items-center gap-2">
              <Calendar className="h-5 w-5" />
              Monthly Summary - {monthlyReport.month}/{monthlyReport.year}
            </h2>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div>
                <p className="text-sm text-gray-600 mb-2">Sent This Month</p>
                <p className="text-3xl font-bold text-red-600">{formatAmount(monthlyReport.sent_amount)}</p>
                <p className="text-sm text-gray-500">{monthlyReport.sent_count} transactions</p>
              </div>
              <div>
                <p className="text-sm text-gray-600 mb-2">Received This Month</p>
                <p className="text-3xl font-bold text-green-600">{formatAmount(monthlyReport.received_amount)}</p>
                <p className="text-sm text-gray-500">{monthlyReport.received_count} transactions</p>
              </div>
            </div>
            <div className="mt-4 p-4 bg-gray-50 rounded-lg">
              <p className="text-sm text-gray-600">Net Change</p>
              <p className={`text-2xl font-bold ${monthlyReport.net_amount >= 0 ? 'text-green-600' : 'text-red-600'}`}>
                {monthlyReport.net_amount >= 0 ? '+' : ''}{formatAmount(Math.abs(monthlyReport.net_amount))}
              </p>
            </div>
          </div>
        )}

        {/* Zakat Report */}
        {zakatReport && (
          <div className="card bg-zakat-50 border-l-4 border-zakat-500">
            <h2 className="text-xl font-bold text-zakat-900 mb-4 flex items-center gap-2">
              <Coins className="h-5 w-5" />
              Zakat Payment History
            </h2>
            
            {zakatReport.records && zakatReport.records.length > 0 ? (
              <div className="space-y-3">
                {zakatReport.records.map((record: any) => (
                  <div key={record.id} className="bg-white p-4 rounded-lg">
                    <div className="flex items-center justify-between">
                      <div>
                        <p className="font-medium text-gray-900">Zakat Deduction</p>
                        <p className="text-sm text-gray-600">{new Date(record.created_at).toLocaleDateString()}</p>
                      </div>
                      <div className="text-right">
                        <p className="font-bold text-zakat-700">{formatAmount(record.amount)}</p>
                        <p className="text-xs text-gray-500">
                          Balance: {formatAmount(record.balance_before)}
                        </p>
                      </div>
                    </div>
                  </div>
                ))}
                <div className="bg-white p-4 rounded-lg border-2 border-zakat-300">
                  <p className="text-sm text-zakat-900 font-medium">Total Zakat Paid</p>
                  <p className="text-2xl font-bold text-zakat-700">{formatAmount(zakatReport.total_zakat)}</p>
                </div>
              </div>
            ) : (
              <div className="text-center py-8">
                <p className="text-zakat-700">No zakat deductions yet</p>
                <p className="text-sm text-zakat-600 mt-2">
                  Automatic zakat will be deducted monthly when your balance meets the threshold
                </p>
              </div>
            )}
          </div>
        )}

        {/* Download Report Button */}
        <div className="card text-center">
          <FileText className="h-12 w-12 mx-auto text-primary-600 mb-4" />
          <h3 className="text-lg font-bold text-gray-900 mb-2">Export Reports</h3>
          <p className="text-gray-600 mb-4">Download your transaction and zakat reports</p>
          <button className="btn-primary">
            Download PDF Report (Coming Soon)
          </button>
        </div>
      </div>
    </Layout>
  )
}

export default Reports

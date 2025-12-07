import { useState, useEffect } from 'react'
import Layout from '../components/Layout'
import LoadingSpinner from '../components/LoadingSpinner'
import { FileCheck, Filter } from 'lucide-react'
import api from '../lib/api'
import { SystemLog } from '../types'

const Logs = () => {
  const [logs, setLogs] = useState<SystemLog[]>([])
  const [filteredLogs, setFilteredLogs] = useState<SystemLog[]>([])
  const [loading, setLoading] = useState(true)
  const [filter, setFilter] = useState('all')
  const [actions, setActions] = useState<string[]>([])

  useEffect(() => {
    fetchLogs()
    fetchActions()
  }, [])

  useEffect(() => {
    applyFilter()
  }, [logs, filter])

  const fetchLogs = async () => {
    try {
      const response = await api.get('/logs')
      setLogs(response.data.logs || [])
    } catch (error) {
      console.error('Failed to fetch logs:', error)
    } finally {
      setLoading(false)
    }
  }

  const fetchActions = async () => {
    try {
      const response = await api.get('/logs/actions')
      setActions(response.data.actions || [])
    } catch (error) {
      console.error('Failed to fetch actions:', error)
    }
  }

  const applyFilter = () => {
    let filtered = [...logs]
    
    if (filter !== 'all') {
      filtered = filtered.filter(log => log.action === filter)
    }
    
    setFilteredLogs(filtered)
  }

  const getActionColor = (action: string) => {
    if (action.includes('FAILED') || action.includes('ERROR')) return 'text-red-700 bg-red-100'
    if (action.includes('SUCCESS') || action === 'LOGIN') return 'text-green-700 bg-green-100'
    if (action.includes('ZAKAT')) return 'text-zakat-700 bg-zakat-100'
    if (action.includes('TRANSACTION')) return 'text-blue-700 bg-blue-100'
    return 'text-gray-700 bg-gray-100'
  }

  if (loading) return <LoadingSpinner />

  return (
    <Layout>
      <div className="space-y-8">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">System Logs</h1>
          <p className="text-gray-600 mt-2">View your account activity and system events</p>
        </div>

        {/* Filter */}
        <div className="card">
          <div className="flex items-center gap-4 flex-wrap">
            <Filter className="h-5 w-5 text-gray-600" />
            <div className="flex gap-2 flex-wrap">
              <button
                onClick={() => setFilter('all')}
                className={`px-4 py-2 rounded-lg text-sm font-medium transition-colors ${
                  filter === 'all' ? 'bg-primary-600 text-white' : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
                }`}
              >
                All
              </button>
              {actions.slice(0, 8).map((action) => (
                <button
                  key={action}
                  onClick={() => setFilter(action)}
                  className={`px-4 py-2 rounded-lg text-sm font-medium transition-colors ${
                    filter === action ? 'bg-primary-600 text-white' : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
                  }`}
                >
                  {action}
                </button>
              ))}
            </div>
            <div className="ml-auto text-sm text-gray-600">
              {filteredLogs.length} log entries
            </div>
          </div>
        </div>

        {/* Logs */}
        {filteredLogs.length === 0 ? (
          <div className="card text-center py-12">
            <FileCheck className="h-16 w-16 mx-auto text-gray-400 mb-4" />
            <h3 className="text-lg font-medium text-gray-900 mb-2">No logs found</h3>
            <p className="text-gray-600">Your activity will be logged here</p>
          </div>
        ) : (
          <div className="card">
            <div className="space-y-3">
              {filteredLogs.map((log) => (
                <div
                  key={log.id}
                  className={`p-4 rounded-lg border-l-4 ${
                    log.success ? 'border-green-500 bg-green-50' : 'border-red-500 bg-red-50'
                  }`}
                >
                  <div className="flex items-start justify-between">
                    <div className="flex-1">
                      <div className="flex items-center gap-3 mb-2">
                        <span className={`px-3 py-1 rounded-full text-xs font-medium ${getActionColor(log.action)}`}>
                          {log.action}
                        </span>
                        <span className="text-xs text-gray-500">
                          {new Date(log.created_at).toLocaleString()}
                        </span>
                        <span className="text-xs text-gray-500">
                          IP: {log.ip_address}
                        </span>
                      </div>
                      <p className="text-sm text-gray-700">{log.details}</p>
                    </div>
                    <div className={`ml-4 text-xs font-medium ${log.success ? 'text-green-600' : 'text-red-600'}`}>
                      {log.success ? '✓ Success' : '✗ Failed'}
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </Layout>
  )
}

export default Logs

import { useState, useEffect } from 'react'
import Layout from '../components/Layout'
import LoadingSpinner from '../components/LoadingSpinner'
import { Box, ChevronRight, Hash, Clock, Hammer } from 'lucide-react'
import api from '../lib/api'
import { Block } from '../types'

const BlockExplorer = () => {
  const [blocks, setBlocks] = useState<Block[]>([])
  const [selectedBlock, setSelectedBlock] = useState<Block | null>(null)
  const [loading, setLoading] = useState(true)
  const [stats, setStats] = useState<any>(null)

  useEffect(() => {
    fetchBlocks()
    fetchStats()
  }, [])

  const fetchBlocks = async () => {
    try {
      const response = await api.get('/blockchain/blocks?limit=20')
      setBlocks(response.data.blocks || [])
    } catch (error) {
      console.error('Failed to fetch blocks:', error)
    } finally {
      setLoading(false)
    }
  }

  const fetchStats = async () => {
    try {
      const response = await api.get('/blockchain/stats')
      setStats(response.data)
    } catch (error) {
      console.error('Failed to fetch stats:', error)
    }
  }

  if (loading) return <LoadingSpinner />

  return (
    <Layout>
      <div className="space-y-8">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">Block Explorer</h1>
          <p className="text-gray-600 mt-2">Browse the ZakatChain blockchain</p>
        </div>

        {/* Stats */}
        {stats && (
          <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
            <div className="card">
              <p className="text-sm text-gray-600">Total Blocks</p>
              <p className="text-2xl font-bold text-gray-900">{stats.total_blocks}</p>
            </div>
            <div className="card">
              <p className="text-sm text-gray-600">Total Transactions</p>
              <p className="text-2xl font-bold text-gray-900">{stats.total_transactions}</p>
            </div>
            <div className="card">
              <p className="text-sm text-gray-600">Pending TXs</p>
              <p className="text-2xl font-bold text-gray-900">{stats.pending_transactions}</p>
            </div>
            <div className="card">
              <p className="text-sm text-gray-600">Difficulty</p>
              <p className="text-2xl font-bold text-gray-900">{stats.current_difficulty}</p>
            </div>
          </div>
        )}

        {/* Blocks List */}
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
          <div className="space-y-4">
            <h2 className="text-xl font-bold text-gray-900">Latest Blocks</h2>
            {blocks.map((block) => (
              <div
                key={block.hash}
                onClick={() => setSelectedBlock(block)}
                className="card hover:shadow-lg cursor-pointer transition-shadow"
              >
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-3">
                    <Box className="h-8 w-8 text-primary-600" />
                    <div>
                      <p className="font-bold text-gray-900">Block #{block.index}</p>
                      <p className="text-sm text-gray-600">{block.transactions.length} transactions</p>
                    </div>
                  </div>
                  <ChevronRight className="h-5 w-5 text-gray-400" />
                </div>
                <div className="mt-3 space-y-1">
                  <p className="text-xs text-gray-600">
                    <Hash className="inline h-3 w-3" /> {block.hash.slice(0, 32)}...
                  </p>
                  <p className="text-xs text-gray-600">
                    <Clock className="inline h-3 w-3" /> {new Date(block.timestamp).toLocaleString()}
                  </p>
                  <p className="text-xs text-gray-600">
                    <Hammer className="inline h-3 w-3" /> Nonce: {block.nonce}
                  </p>
                </div>
              </div>
            ))}
          </div>

          {/* Block Details */}
          <div className="sticky top-8">
            {selectedBlock ? (
              <div className="card">
                <h2 className="text-xl font-bold text-gray-900 mb-4">Block Details</h2>
                <div className="space-y-3 text-sm">
                  <div>
                    <p className="text-gray-600">Block Index</p>
                    <p className="font-mono font-bold text-gray-900">{selectedBlock.index}</p>
                  </div>
                  <div>
                    <p className="text-gray-600">Hash</p>
                    <p className="font-mono text-xs text-gray-900 break-all">{selectedBlock.hash}</p>
                  </div>
                  <div>
                    <p className="text-gray-600">Previous Hash</p>
                    <p className="font-mono text-xs text-gray-900 break-all">{selectedBlock.previous_hash}</p>
                  </div>
                  <div>
                    <p className="text-gray-600">Merkle Root</p>
                    <p className="font-mono text-xs text-gray-900 break-all">{selectedBlock.merkle_root}</p>
                  </div>
                  <div>
                    <p className="text-gray-600">Timestamp</p>
                    <p className="font-medium text-gray-900">{new Date(selectedBlock.timestamp).toLocaleString()}</p>
                  </div>
                  <div className="grid grid-cols-2 gap-4">
                    <div>
                      <p className="text-gray-600">Nonce</p>
                      <p className="font-bold text-gray-900">{selectedBlock.nonce}</p>
                    </div>
                    <div>
                      <p className="text-gray-600">Difficulty</p>
                      <p className="font-bold text-gray-900">{selectedBlock.difficulty}</p>
                    </div>
                  </div>
                  <div>
                    <p className="text-gray-600">Miner</p>
                    <p className="font-mono text-xs text-gray-900 break-all">{selectedBlock.miner_wallet}</p>
                  </div>
                </div>

                <div className="mt-6">
                  <h3 className="font-bold text-gray-900 mb-3">Transactions ({selectedBlock.transactions.length})</h3>
                  <div className="space-y-2 max-h-96 overflow-y-auto">
                    {selectedBlock.transactions.map((tx, idx) => (
                      <div key={idx} className="p-3 bg-gray-50 rounded-lg">
                        <p className="font-mono text-xs text-gray-900 mb-1">{tx.tx_id}</p>
                        <p className="text-xs text-gray-600">Type: {tx.type}</p>
                        <p className="text-xs text-gray-600">Amount: {(tx.amount / 100000000).toFixed(8)} ZKC</p>
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            ) : (
              <div className="card text-center py-12">
                <Box className="h-16 w-16 mx-auto text-gray-400 mb-4" />
                <p className="text-gray-600">Select a block to view details</p>
              </div>
            )}
          </div>
        </div>
      </div>
    </Layout>
  )
}

export default BlockExplorer

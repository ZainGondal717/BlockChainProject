import { useState, useEffect } from 'react'
import Layout from '../components/Layout'
import LoadingSpinner from '../components/LoadingSpinner'
import Toast, { ToastType } from '../components/Toast'
import { Users, Plus, Star, Trash2, Edit } from 'lucide-react'
import api from '../lib/api'
import { Beneficiary } from '../types'

const Beneficiaries = () => {
  const [beneficiaries, setBeneficiaries] = useState<Beneficiary[]>([])
  const [loading, setLoading] = useState(true)
  const [showAddModal, setShowAddModal] = useState(false)
  const [formData, setFormData] = useState({ name: '', wallet_id: '', note: '', is_favorite: false })
  const [toast, setToast] = useState<{ message: string; type: ToastType } | null>(null)

  useEffect(() => {
    fetchBeneficiaries()
  }, [])

  const fetchBeneficiaries = async () => {
    try {
      const response = await api.get('/beneficiaries')
      setBeneficiaries(response.data.beneficiaries || [])
    } catch (error) {
      console.error('Failed to fetch beneficiaries:', error)
    } finally {
      setLoading(false)
    }
  }

  const handleAdd = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      await api.post('/beneficiaries', formData)
      setToast({ message: 'Beneficiary added successfully!', type: 'success' })
      setShowAddModal(false)
      setFormData({ name: '', wallet_id: '', note: '', is_favorite: false })
      fetchBeneficiaries()
    } catch (error: any) {
      setToast({ message: error.response?.data?.error || 'Failed to add beneficiary', type: 'error' })
    }
  }

  const handleDelete = async (id: number) => {
    if (!confirm('Are you sure you want to delete this beneficiary?')) return
    
    try {
      await api.delete(`/beneficiaries/${id}`)
      setToast({ message: 'Beneficiary deleted successfully!', type: 'success' })
      fetchBeneficiaries()
    } catch (error: any) {
      setToast({ message: error.response?.data?.error || 'Failed to delete beneficiary', type: 'error' })
    }
  }

  const handleToggleFavorite = async (ben: Beneficiary) => {
    try {
      await api.put(`/beneficiaries/${ben.id}`, { is_favorite: !ben.is_favorite })
      fetchBeneficiaries()
    } catch (error) {
      console.error('Failed to toggle favorite:', error)
    }
  }

  if (loading) return <LoadingSpinner />

  return (
    <Layout>
      {toast && <Toast message={toast.message} type={toast.type} onClose={() => setToast(null)} />}
      
      <div className="space-y-8">
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold text-gray-900">Beneficiaries</h1>
            <p className="text-gray-600 mt-2">Manage your frequent recipients</p>
          </div>
          <button onClick={() => setShowAddModal(true)} className="btn-primary flex items-center gap-2">
            <Plus className="h-5 w-5" />
            Add Beneficiary
          </button>
        </div>

        {beneficiaries.length === 0 ? (
          <div className="card text-center py-12">
            <Users className="h-16 w-16 mx-auto text-gray-400 mb-4" />
            <h3 className="text-lg font-medium text-gray-900 mb-2">No beneficiaries yet</h3>
            <p className="text-gray-600 mb-4">Add your frequent recipients for quick access</p>
            <button onClick={() => setShowAddModal(true)} className="btn-primary">
              Add Your First Beneficiary
            </button>
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {beneficiaries.map((ben) => (
              <div key={ben.id} className="card relative">
                <button
                  onClick={() => handleToggleFavorite(ben)}
                  className={`absolute top-4 right-4 ${ben.is_favorite ? 'text-yellow-500' : 'text-gray-300'}`}
                >
                  <Star className="h-5 w-5" fill={ben.is_favorite ? 'currentColor' : 'none'} />
                </button>
                
                <h3 className="text-lg font-bold text-gray-900 mb-2">{ben.name}</h3>
                <p className="text-xs font-mono text-gray-600 break-all mb-3">{ben.wallet_id}</p>
                {ben.note && <p className="text-sm text-gray-500 mb-4">{ben.note}</p>}
                
                <div className="flex gap-2 mt-4">
                  <a
                    href={`/send?wallet=${ben.wallet_id}&name=${ben.name}`}
                    className="flex-1 btn-primary text-center text-sm py-2"
                  >
                    Send Money
                  </a>
                  <button
                    onClick={() => handleDelete(ben.id)}
                    className="btn-secondary text-red-600 hover:bg-red-50"
                  >
                    <Trash2 className="h-4 w-4" />
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}

        {/* Add Modal */}
        {showAddModal && (
          <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
            <div className="card max-w-md w-full">
              <h2 className="text-2xl font-bold mb-4">Add Beneficiary</h2>
              <form onSubmit={handleAdd} className="space-y-4">
                <div>
                  <label className="label">Name</label>
                  <input
                    type="text"
                    value={formData.name}
                    onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                    className="input-field"
                    required
                  />
                </div>
                <div>
                  <label className="label">Wallet ID</label>
                  <input
                    type="text"
                    value={formData.wallet_id}
                    onChange={(e) => setFormData({ ...formData, wallet_id: e.target.value })}
                    className="input-field font-mono text-sm"
                    required
                  />
                </div>
                <div>
                  <label className="label">Note (Optional)</label>
                  <input
                    type="text"
                    value={formData.note}
                    onChange={(e) => setFormData({ ...formData, note: e.target.value })}
                    className="input-field"
                  />
                </div>
                <label className="flex items-center gap-2">
                  <input
                    type="checkbox"
                    checked={formData.is_favorite}
                    onChange={(e) => setFormData({ ...formData, is_favorite: e.target.checked })}
                    className="rounded"
                  />
                  <span className="text-sm">Mark as favorite</span>
                </label>
                <div className="flex gap-3">
                  <button type="submit" className="btn-primary flex-1">Add</button>
                  <button
                    type="button"
                    onClick={() => setShowAddModal(false)}
                    className="btn-secondary"
                  >
                    Cancel
                  </button>
                </div>
              </form>
            </div>
          </div>
        )}
      </div>
    </Layout>
  )
}

export default Beneficiaries

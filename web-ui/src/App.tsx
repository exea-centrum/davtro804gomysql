import { useState, useEffect } from 'react'
import axios from 'axios'

const API = '/api/v1'

export default function App() {
  const [orders, setOrders] = useState<any[]>([])
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    loadOrders()
  }, [])

  const loadOrders = async () => {
    setLoading(true)
    try {
      const { data } = await axios.get(`${API}/orders?limit=20`)
      setOrders(data)
    } catch (e) {
      console.error('Failed to load orders', e)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div style={{ fontFamily: 'system-ui, sans-serif', padding: '24px', background: '#f5f7fa', minHeight: '100vh' }}>
      <header style={{ marginBottom: '24px' }}>
        <h1 style={{ margin: 0, color: '#1f2937' }}>Davtro 8.0.4 — Go + TypeScript</h1>
        <p style={{ color: '#6b7280' }}>System stolarki ERP — zamówienia, klienci, artykuły, optymalizacja cięcia</p>
      </header>

      <div style={{ background: '#fff', border: '1px solid #e5e7eb', borderRadius: '8px', padding: '16px', boxShadow: '0 1px 3px rgba(0,0,0,0.08)' }}>
        <h2>Zamówienia (davtrogomysql)</h2>
        <button onClick={loadOrders} disabled={loading} style={{ marginBottom: '12px', padding: '8px 16px', background: loading ? '#e5e7eb' : '#2563eb', color: '#fff', border: 'none', borderRadius: '6px', cursor: loading ? 'not-allowed' : 'pointer' }}>
          {loading ? 'Ładowanie...' : 'Odśwież'}
        </button>
        <table style={{ width: '100%', borderCollapse: 'collapse' }}>
          <thead>
            <tr>
              <th style={{ textAlign: 'left', padding: '8px', borderBottom: '2px solid #e5e7eb', color: '#6b7280' }}>Numer</th>
              <th style={{ textAlign: 'left', padding: '8px', borderBottom: '2px solid #e5e7eb', color: '#6b7280' }}>Klient</th>
              <th style={{ textAlign: 'left', padding: '8px', borderBottom: '2px solid #e5e7eb', color: '#6b7280' }}>Referencja</th>
              <th style={{ textAlign: 'left', padding: '8px', borderBottom: '2px solid #e5e7eb', color: '#6b7280' }}>Stan</th>
              <th style={{ textAlign: 'left', padding: '8px', borderBottom: '2px solid #e5e7eb', color: '#6b7280' }}>Wartość</th>
            </tr>
          </thead>
          <tbody>
            {orders.map((row, i) => (
              <tr key={i} style={{ borderBottom: '1px solid #f3f4f6' }}>
                <td style={{ padding: '8px' }}>{row.numero}</td>
                <td style={{ padding: '8px' }}>{row.client}</td>
                <td style={{ padding: '8px' }}>{row.reference}</td>
                <td style={{ padding: '8px' }}>{row.etat}</td>
                <td style={{ padding: '8px' }}>{row.totconf != null ? row.totconf.toFixed(2) + ' zł' : '-'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div style={{ marginTop: '24px', background: '#fff', border: '1px solid #e5e7eb', borderRadius: '8px', padding: '16px', boxShadow: '0 1px 3px rgba(0,0,0,0.08)' }}>
        <h2>Optymalizacja cięcia profili</h2>
        <p>Moduł portowany z WinPro: BaseDlgOptimisation, dlgoptim, lancopti, PREPOPTI.</p>
      </div>

      <footer style={{ marginTop: '48px', color: '#9ca3af', fontSize: '12px' }}>
        Davtro Go/MySQL · Kubernetes · ArgoCD · GitHub Actions · ghcr.io/exea-centrum/davtro804gomysql
      </footer>
    </div>
  )
}
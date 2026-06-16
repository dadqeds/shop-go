import { useEffect, useState } from 'react'
import { ordersAPI, productsAPI } from '../api'

const STATUS_LABEL = { pending: 'В обработке', paid: 'Оплачен', shipped: 'Отправлен', cancelled: 'Отменён' }
const STATUS_COLOR = { pending: 'var(--text-muted)', paid: '#7F77DD', shipped: '#1D9E75', cancelled: '#E24B4A' }
const STATUS_BG    = { pending: 'transparent', paid: '#EEEDFE', shipped: '#E1F5EE', cancelled: '#FCEBEB' }

const TABS = [
  { label: 'Все', value: '' },
  { label: 'В обработке', value: 'pending' },
  { label: 'Оплачен', value: 'paid' },
  { label: 'Отправлен', value: 'shipped' },
  { label: 'Отменён', value: 'cancelled' },
]

export default function Orders() {
  const [orders, setOrders] = useState([])
  const [productMap, setProductMap] = useState({})
  const [loading, setLoading] = useState(true)
  const [cancelling, setCancelling] = useState(null)
  const [statusFilter, setStatusFilter] = useState('')

  useEffect(() => {
    setLoading(true)
    const params = statusFilter ? { status: statusFilter } : {}
    Promise.all([
      ordersAPI.getAll(params).then(r => setOrders(r.data || [])),
      productMap && Object.keys(productMap).length
        ? Promise.resolve()
        : productsAPI.getAll({ limit: 100 }).then(r => {
            const map = {}
            ;(r.data || []).forEach(p => { map[p.id] = p.name })
            setProductMap(map)
          }),
    ]).catch(() => {}).finally(() => setLoading(false))
  }, [statusFilter])

  const cancel = async (id) => {
    if (!confirm('Отменить заказ? Средства вернутся на баланс.')) return
    setCancelling(id)
    try {
      await ordersAPI.cancel(id)
      setOrders(prev => prev.map(o => o.id === id ? { ...o, status: 'cancelled' } : o))
      const user = JSON.parse(localStorage.getItem('user') || '{}')
      const order = orders.find(o => o.id === id)
      if (order) {
        user.balance = (user.balance || 0) + order.total_amount
        localStorage.setItem('user', JSON.stringify(user))
      }
    } catch (e) {
      alert(e.response?.data?.error || 'Ошибка при отмене')
    } finally {
      setCancelling(null)
    }
  }

  if (loading) return (
    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', minHeight: '60vh' }}>
      <span style={{ fontSize: 11, letterSpacing: '.14em', textTransform: 'uppercase', color: 'var(--text-muted)' }}>Загрузка...</span>
    </div>
  )

  return (
    <div style={{ padding: '3rem 2.5rem 4rem', maxWidth: 720, margin: '0 auto' }}>
      <div style={{ fontSize: 11, letterSpacing: '.14em', textTransform: 'uppercase', color: 'var(--text-muted)', marginBottom: '1.5rem' }}>
        Мои заказы
      </div>

      {/* Status tabs */}
      <div style={{ display: 'flex', gap: '1.5rem', marginBottom: '2rem', borderBottom: '0.5px solid var(--border)', paddingBottom: '0' }}>
        {TABS.map(tab => (
          <button key={tab.value} onClick={() => setStatusFilter(tab.value)} style={{
            background: 'none', border: 'none', padding: '0 0 10px',
            fontSize: 10, letterSpacing: '.1em', textTransform: 'uppercase', cursor: 'pointer',
            color: statusFilter === tab.value ? 'var(--text)' : 'var(--text-muted)',
            fontWeight: statusFilter === tab.value ? 500 : 400,
            borderBottom: statusFilter === tab.value ? '1px solid var(--text)' : '1px solid transparent',
            marginBottom: -1,
          }}>{tab.label}</button>
        ))}
      </div>

      {orders.length === 0 ? (
        <div style={{ textAlign: 'center', padding: '6rem 0', color: 'var(--text-muted)' }}>
          <div style={{ fontSize: 11, letterSpacing: '.14em', textTransform: 'uppercase' }}>Заказов пока нет</div>
        </div>
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column' }}>
          {orders.map((o, i) => (
            <div key={o.id} style={{ padding: '18px 0', borderBottom: i < orders.length - 1 ? '0.5px solid var(--border)' : 'none' }}>
              <div style={{ display: 'grid', gridTemplateColumns: '40px 1fr auto auto', alignItems: 'center', gap: '1.5rem' }}>
                <div style={{ fontSize: 20, fontWeight: 500, color: 'var(--text-faint)', letterSpacing: '-.02em' }}>{o.id}</div>

                <div>
                  <div style={{ fontSize: 11, fontWeight: 500, letterSpacing: '.1em', textTransform: 'uppercase', color: 'var(--text)', marginBottom: 4 }}>
                    Заказ #{o.id}
                  </div>
                  <div style={{ fontSize: 10, letterSpacing: '.06em', textTransform: 'uppercase', color: 'var(--text-muted)' }}>
                    {new Date(o.created_at || Date.now()).toLocaleDateString('ru-RU', { day: 'numeric', month: 'long', year: 'numeric' })}
                  </div>
                </div>

                <span style={{
                  fontSize: 9, letterSpacing: '.1em', textTransform: 'uppercase', padding: '4px 10px',
                  border: `0.5px solid ${STATUS_COLOR[o.status] || 'var(--border)'}`,
                  color: STATUS_COLOR[o.status] || 'var(--text-muted)',
                  background: STATUS_BG[o.status] || 'transparent', whiteSpace: 'nowrap',
                }}>
                  {STATUS_LABEL[o.status] || o.status}
                </span>

                <div style={{ fontSize: 13, fontWeight: 500, color: 'var(--text)', letterSpacing: '.04em', whiteSpace: 'nowrap' }}>
                  {Number(o.total_amount).toLocaleString('ru-RU')} ₽
                </div>
              </div>

              {o.items && o.items.length > 0 && (
                <div style={{ marginTop: 10, marginLeft: 56, display: 'flex', flexDirection: 'column', gap: 4 }}>
                  {o.items.map(item => (
                    <div key={item.id} style={{ display: 'flex', alignItems: 'baseline', gap: 8 }}>
                      <span style={{ fontSize: 10, letterSpacing: '.08em', textTransform: 'uppercase', color: 'var(--text)' }}>
                        {productMap[item.product_id] || `Товар #${item.product_id}`}
                      </span>
                      <span style={{ fontSize: 10, color: 'var(--text-muted)' }}>× {item.quantity}</span>
                      <span style={{ fontSize: 10, color: 'var(--text-faint)', letterSpacing: '.04em' }}>
                        {Number(item.price_at_purchase).toLocaleString('ru-RU')} ₽/шт
                      </span>
                    </div>
                  ))}
                </div>
              )}

              {o.status === 'pending' && (
                <div style={{ marginTop: 12, marginLeft: 56 }}>
                  <button
                    onClick={() => cancel(o.id)}
                    disabled={cancelling === o.id}
                    style={{
                      background: 'none', border: '0.5px solid #E24B4A',
                      padding: '5px 14px', fontSize: 9, letterSpacing: '.1em',
                      textTransform: 'uppercase', color: '#E24B4A', cursor: 'pointer',
                      opacity: cancelling === o.id ? 0.5 : 1,
                    }}
                  >
                    {cancelling === o.id ? '...' : 'Отменить'}
                  </button>
                </div>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

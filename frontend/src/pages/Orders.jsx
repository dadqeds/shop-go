import { useEffect, useState } from 'react'
import { ordersAPI } from '../api'

const STATUS_LABEL = {
  pending: 'В обработке',
  paid: 'Оплачен',
  shipped: 'Отправлен',
  cancelled: 'Отменён',
}

const STATUS_COLOR = {
  pending: 'var(--text-muted)',
  paid: '#7F77DD',
  shipped: '#1D9E75',
  cancelled: '#E24B4A',
}

const STATUS_BG = {
  pending: 'transparent',
  paid: '#EEEDFE',
  shipped: '#E1F5EE',
  cancelled: '#FCEBEB',
}

export default function Orders() {
  const [orders, setOrders] = useState([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    ordersAPI.getAll()
      .then(r => setOrders(r.data || []))
      .catch(() => setOrders([]))
      .finally(() => setLoading(false))
  }, [])

  if (loading) return (
    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', minHeight: '60vh' }}>
      <span style={{ fontSize: 11, letterSpacing: '.14em', textTransform: 'uppercase', color: 'var(--text-muted)' }}>
        Загрузка...
      </span>
    </div>
  )

  return (
    <div style={{ padding: '3rem 2.5rem 4rem', maxWidth: 720, margin: '0 auto' }}>
      <div style={{
        fontSize: 11, letterSpacing: '.14em', textTransform: 'uppercase',
        color: 'var(--text-muted)', marginBottom: '2.5rem',
      }}>
        Мои заказы
      </div>

      {orders.length === 0 ? (
        <div style={{ textAlign: 'center', padding: '6rem 0', color: 'var(--text-muted)' }}>
          <div style={{ fontSize: 11, letterSpacing: '.14em', textTransform: 'uppercase', marginBottom: 16 }}>
            Заказов пока нет
          </div>
        </div>
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column' }}>
          {orders.map((o, i) => (
            <div key={o.id} style={{
              display: 'grid',
              gridTemplateColumns: '40px 1fr auto auto',
              alignItems: 'center',
              gap: '1.5rem',
              padding: '18px 0',
              borderBottom: i < orders.length - 1 ? '0.5px solid var(--border)' : 'none',
            }}>
              <div style={{
                fontSize: 20, fontWeight: 500,
                color: 'var(--text-faint)', letterSpacing: '-.02em',
              }}>{o.id}</div>

              <div>
                <div style={{
                  fontSize: 11, fontWeight: 500, letterSpacing: '.1em',
                  textTransform: 'uppercase', color: 'var(--text)', marginBottom: 4,
                }}>
                  Заказ #{o.id}
                </div>
                <div style={{ fontSize: 10, letterSpacing: '.06em', textTransform: 'uppercase', color: 'var(--text-muted)' }}>
                  {new Date(o.created_at || Date.now()).toLocaleDateString('ru-RU', {
                    day: 'numeric', month: 'long', year: 'numeric'
                  })}
                </div>
              </div>

              <span style={{
                fontSize: 9, letterSpacing: '.1em', textTransform: 'uppercase',
                padding: '4px 10px',
                border: `0.5px solid ${STATUS_COLOR[o.status] || 'var(--border)'}`,
                color: STATUS_COLOR[o.status] || 'var(--text-muted)',
                background: STATUS_BG[o.status] || 'transparent',
                whiteSpace: 'nowrap',
              }}>
                {STATUS_LABEL[o.status] || o.status}
              </span>

              <div style={{
                fontSize: 13, fontWeight: 500,
                color: 'var(--text)', letterSpacing: '.04em',
                whiteSpace: 'nowrap',
              }}>
                {Number(o.total_amount).toLocaleString('ru-RU')} ₽
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

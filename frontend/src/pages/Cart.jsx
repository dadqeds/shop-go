import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { cartAPI } from '../api'

export default function Cart() {
  const [items, setItems] = useState([])
  const [loading, setLoading] = useState(true)
  const [checkingOut, setCheckingOut] = useState(false)
  const [error, setError] = useState('')
  const navigate = useNavigate()

  const load = () =>
    cartAPI.get()
      .then(r => { setItems(r.data || []); syncCount(r.data || []) })
      .catch(() => setItems([]))
      .finally(() => setLoading(false))

  useEffect(() => { load() }, [])

  const syncCount = (list) => {
    localStorage.setItem('cartCount', list.length)
    window.dispatchEvent(new Event('cartChanged'))
  }

  const update = async (id, qty) => {
    await cartAPI.update(id, qty)
    const updated = items.map(i => i.id === id ? { ...i, quantity: qty } : i)
    setItems(updated)
    syncCount(updated)
  }

  const remove = async (id) => {
    await cartAPI.remove(id)
    const updated = items.filter(i => i.id !== id)
    setItems(updated)
    syncCount(updated)
  }

  const checkout = async () => {
    setError('')
    setCheckingOut(true)
    try {
      await cartAPI.checkout()
      localStorage.setItem('cartCount', '0')
      window.dispatchEvent(new Event('cartChanged'))
      navigate('/orders')
    } catch (e) {
      setError(e.response?.data?.error || 'Ошибка при оформлении')
    } finally {
      setCheckingOut(false)
    }
  }

  const total = items.reduce((sum, i) => sum + i.product_price * i.quantity, 0)

  if (loading) return (
    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', minHeight: '60vh' }}>
      <span style={{ fontSize: 11, letterSpacing: '.14em', textTransform: 'uppercase', color: 'var(--text-muted)' }}>Загрузка...</span>
    </div>
  )

  return (
    <div style={{ maxWidth: 640, margin: '0 auto', padding: '3rem 2.5rem 4rem' }}>
      <div style={{ fontSize: 11, letterSpacing: '.14em', textTransform: 'uppercase', color: 'var(--text-muted)', marginBottom: '2.5rem' }}>
        Корзина
      </div>

      {items.length === 0 ? (
        <div style={{ textAlign: 'center', padding: '6rem 0' }}>
          <div style={{ fontSize: 11, letterSpacing: '.14em', textTransform: 'uppercase', color: 'var(--text-muted)', marginBottom: '1.5rem' }}>
            Корзина пуста
          </div>
          <button onClick={() => navigate('/')} style={{
            background: 'none', border: '0.5px solid var(--border)',
            padding: '10px 24px', fontSize: 10, letterSpacing: '.12em',
            textTransform: 'uppercase', color: 'var(--text)', cursor: 'pointer',
          }}>
            В каталог
          </button>
        </div>
      ) : (
        <>
          <div style={{ borderTop: '0.5px solid var(--border)' }}>
            {items.map(item => (
              <div key={item.id} style={{
                display: 'grid',
                gridTemplateColumns: '60px 1fr auto',
                gap: '1rem', alignItems: 'center',
                padding: '16px 0', borderBottom: '0.5px solid var(--border)',
              }}>
                {/* Image */}
                <div style={{ width: 60, height: 72, background: 'var(--bg-secondary)', overflow: 'hidden', flexShrink: 0 }}>
                  {item.product_image
                    ? <img src={item.product_image} alt={item.product_name} style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
                    : <div style={{ width: '100%', height: '100%', display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'var(--border)', fontSize: 20 }}>◻</div>
                  }
                </div>

                {/* Info */}
                <div>
                  <div style={{ fontSize: 10, fontWeight: 500, letterSpacing: '.12em', textTransform: 'uppercase', color: 'var(--text)', marginBottom: 4 }}>
                    {item.product_name}
                  </div>
                  {item.size && (
                    <div style={{ fontSize: 9, letterSpacing: '.1em', textTransform: 'uppercase', color: 'var(--text-muted)', marginBottom: 8 }}>
                      Размер: {item.size}
                    </div>
                  )}
                  <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                    <button
                      onClick={() => item.quantity > 1 ? update(item.id, item.quantity - 1) : remove(item.id)}
                      style={{ background: 'none', border: '0.5px solid var(--border)', width: 26, height: 26, fontSize: 14, color: 'var(--text)', cursor: 'pointer' }}
                    >−</button>
                    <span style={{ fontSize: 12, color: 'var(--text)', minWidth: 16, textAlign: 'center' }}>{item.quantity}</span>
                    <button
                      onClick={() => item.quantity < item.product_stock && update(item.id, item.quantity + 1)}
                      disabled={item.quantity >= item.product_stock}
                      style={{ background: 'none', border: '0.5px solid var(--border)', width: 26, height: 26, fontSize: 14, color: item.quantity >= item.product_stock ? 'var(--text-muted)' : 'var(--text)', cursor: item.quantity >= item.product_stock ? 'default' : 'pointer' }}
                    >+</button>
                  </div>
                </div>

                {/* Price + remove */}
                <div style={{ textAlign: 'right' }}>
                  <div style={{ fontSize: 12, fontWeight: 500, color: 'var(--text)', marginBottom: 8 }}>
                    {Number(item.product_price * item.quantity).toLocaleString('ru-RU')} ₽
                  </div>
                  <button onClick={() => remove(item.id)} style={{
                    background: 'none', border: 'none', fontSize: 9,
                    letterSpacing: '.1em', textTransform: 'uppercase',
                    color: 'var(--text-muted)', cursor: 'pointer',
                  }}>
                    Удалить
                  </button>
                </div>
              </div>
            ))}
          </div>

          {/* Footer */}
          <div style={{ marginTop: '2rem', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <div>
              <div style={{ fontSize: 9, letterSpacing: '.12em', textTransform: 'uppercase', color: 'var(--text-muted)', marginBottom: 4 }}>Итого</div>
              <div style={{ fontSize: 20, fontWeight: 500, color: 'var(--text)' }}>
                {Number(total).toLocaleString('ru-RU')} ₽
              </div>
            </div>
            <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'flex-end', gap: 8 }}>
              {error && <div style={{ fontSize: 10, color: '#E24B4A', letterSpacing: '.06em' }}>{error}</div>}
              <button onClick={checkout} disabled={checkingOut} style={{
                background: 'var(--text)', color: 'var(--bg)', border: 'none',
                padding: '13px 32px', fontSize: 10, fontWeight: 500,
                letterSpacing: '.14em', textTransform: 'uppercase',
                cursor: checkingOut ? 'default' : 'pointer', opacity: checkingOut ? 0.6 : 1,
              }}>
                {checkingOut ? '...' : 'Оформить заказ'}
              </button>
            </div>
          </div>
        </>
      )}
    </div>
  )
}

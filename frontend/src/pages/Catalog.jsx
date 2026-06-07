import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { productsAPI } from '../api'

export default function Catalog() {
  const [products, setProducts] = useState([])
  const [loading, setLoading] = useState(true)
  const navigate = useNavigate()

  useEffect(() => {
    productsAPI.getAll()
      .then(r => setProducts(r.data || []))
      .catch(() => setProducts([]))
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
    <div style={{ padding: '3rem 2.5rem 4rem' }}>
      <div style={{
        display: 'flex', alignItems: 'baseline',
        justifyContent: 'space-between', marginBottom: '2.5rem',
      }}>
        <span style={{ fontSize: 11, letterSpacing: '.14em', textTransform: 'uppercase', color: 'var(--text-muted)' }}>
          Все товары
        </span>
        <span style={{ fontSize: 11, letterSpacing: '.06em', color: 'var(--text-faint)' }}>
          {products.length} позиций
        </span>
      </div>

      {products.length === 0 ? (
        <div style={{ textAlign: 'center', padding: '6rem 0', color: 'var(--text-muted)' }}>
          <div style={{ fontSize: 11, letterSpacing: '.14em', textTransform: 'uppercase' }}>
            Товары не найдены
          </div>
        </div>
      ) : (
        <div style={{
          display: 'grid',
          gridTemplateColumns: 'repeat(auto-fill, minmax(220px, 1fr))',
          gap: '2rem 1.5rem',
        }}>
          {products.map(p => (
            <div key={p.id} onClick={() => navigate(`/product/${p.id}`)}
              style={{ cursor: 'pointer', textAlign: 'center' }}
            >
              <div style={{
                background: 'var(--bg-secondary)',
                height: 280,
                display: 'flex', alignItems: 'center', justifyContent: 'center',
                marginBottom: 16, position: 'relative', overflow: 'hidden',
                transition: 'background .2s',
              }}
                onMouseEnter={e => e.currentTarget.style.background = 'var(--border)'}
                onMouseLeave={e => e.currentTarget.style.background = 'var(--bg-secondary)'}
              >
                {p.image_url ? (
                  <img src={p.image_url} alt={p.name}
                    style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
                ) : (
                  <span style={{ fontSize: 48, color: 'var(--border)', userSelect: 'none' }}>◻</span>
                )}
                {p.stock === 0 && (
                  <div style={{
                    position: 'absolute', inset: 0,
                    background: 'rgba(0,0,0,.35)',
                    display: 'flex', alignItems: 'center', justifyContent: 'center',
                  }}>
                    <span style={{ fontSize: 10, letterSpacing: '.14em', textTransform: 'uppercase', color: '#fff' }}>
                      Нет в наличии
                    </span>
                  </div>
                )}
              </div>
              <div style={{
                fontSize: 10, fontWeight: 500, letterSpacing: '.14em',
                textTransform: 'uppercase', color: 'var(--text)', marginBottom: 5,
              }}>{p.name}</div>
              <div style={{ fontSize: 11, letterSpacing: '.06em', color: 'var(--text-muted)' }}>
                {Number(p.price).toLocaleString('ru-RU')} ₽
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

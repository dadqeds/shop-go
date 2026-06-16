import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { productsAPI } from '../api'
import { CATEGORIES } from '../constants'

export default function Catalog() {
  const [products, setProducts] = useState([])
  const [loading, setLoading] = useState(true)
  const [search, setSearch] = useState('')
  const [category, setCategory] = useState('')
  const [minPrice, setMinPrice] = useState('')
  const [maxPrice, setMaxPrice] = useState('')
  const [sort, setSort] = useState('newest')
  const navigate = useNavigate()

  useEffect(() => {
    setLoading(true)
    const timer = setTimeout(() => {
      const params = { limit: 100, sort }
      if (search) params.search = search
      if (category) params.category = category
      if (minPrice) params.min_price = minPrice
      if (maxPrice) params.max_price = maxPrice
      productsAPI.getAll(params)
        .then(r => setProducts(r.data || []))
        .catch(() => setProducts([]))
        .finally(() => setLoading(false))
    }, 300)
    return () => clearTimeout(timer)
  }, [search, category, minPrice, maxPrice, sort])

  const reset = () => { setSearch(''); setCategory(''); setMinPrice(''); setMaxPrice(''); setSort('newest') }
  const hasFilters = search || category || minPrice || maxPrice || sort !== 'newest'

  const labelStyle = {
    fontSize: 9, letterSpacing: '.12em', textTransform: 'uppercase',
    color: 'var(--text-muted)', display: 'block', marginBottom: 5,
  }
  const inputStyle = {
    padding: '7px 10px', background: 'var(--bg)',
    border: '0.5px solid var(--border)', color: 'var(--text)',
    fontSize: 11, outline: 'none', width: '100%',
  }

  return (
    <div style={{ padding: '3rem 2.5rem 4rem' }}>
      {/* Filter bar */}
      <div style={{
        display: 'flex', gap: '1rem', alignItems: 'flex-end', flexWrap: 'wrap',
        marginBottom: '2.5rem', paddingBottom: '1.5rem',
        borderBottom: '0.5px solid var(--border)',
      }}>
        <div style={{ flex: '1 1 180px' }}>
          <label style={labelStyle}>Поиск</label>
          <input value={search} onChange={e => setSearch(e.target.value)} placeholder="Название..." style={inputStyle} />
        </div>

        <div style={{ flex: '1 1 140px' }}>
          <label style={labelStyle}>Категория</label>
          <select value={category} onChange={e => setCategory(e.target.value)} style={{ ...inputStyle, cursor: 'pointer' }}>
            <option value="">Все</option>
            {CATEGORIES.map(c => <option key={c} value={c}>{c}</option>)}
          </select>
        </div>

        <div style={{ width: 88 }}>
          <label style={labelStyle}>Цена от</label>
          <input type="number" min="0" value={minPrice} onChange={e => setMinPrice(e.target.value)} placeholder="0" style={inputStyle} />
        </div>

        <div style={{ width: 88 }}>
          <label style={labelStyle}>до</label>
          <input type="number" min="0" value={maxPrice} onChange={e => setMaxPrice(e.target.value)} placeholder="∞" style={inputStyle} />
        </div>

        <div style={{ width: 140 }}>
          <label style={labelStyle}>Сортировка</label>
          <select value={sort} onChange={e => setSort(e.target.value)} style={{ ...inputStyle, cursor: 'pointer' }}>
            <option value="newest">Новинки</option>
            <option value="price_asc">Цена ↑</option>
            <option value="price_desc">Цена ↓</option>
          </select>
        </div>

        <div style={{ display: 'flex', alignItems: 'flex-end', gap: '1rem', marginLeft: 'auto' }}>
          {hasFilters && (
            <button onClick={reset} style={{
              background: 'none', border: 'none', fontSize: 9,
              letterSpacing: '.12em', textTransform: 'uppercase',
              color: 'var(--text-muted)', cursor: 'pointer', paddingBottom: 8,
            }}>
              × Сбросить
            </button>
          )}
          <span style={{ fontSize: 11, letterSpacing: '.06em', color: 'var(--text-faint)', paddingBottom: 8 }}>
            {!loading && `${products.length} позиций`}
          </span>
        </div>
      </div>

      {/* Grid */}
      {loading ? (
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', minHeight: '40vh' }}>
          <span style={{ fontSize: 11, letterSpacing: '.14em', textTransform: 'uppercase', color: 'var(--text-muted)' }}>
            Загрузка...
          </span>
        </div>
      ) : products.length === 0 ? (
        <div style={{ textAlign: 'center', padding: '6rem 0', color: 'var(--text-muted)' }}>
          <div style={{ fontSize: 11, letterSpacing: '.14em', textTransform: 'uppercase' }}>Товары не найдены</div>
        </div>
      ) : (
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(220px, 1fr))', gap: '2rem 1.5rem' }}>
          {products.map(p => (
            <div key={p.id} onClick={() => navigate(`/product/${p.id}`)} style={{ cursor: 'pointer', textAlign: 'center' }}>
              <div style={{
                background: 'var(--bg-secondary)', height: 280,
                display: 'flex', alignItems: 'center', justifyContent: 'center',
                marginBottom: 16, position: 'relative', overflow: 'hidden', transition: 'background .2s',
              }}
                onMouseEnter={e => e.currentTarget.style.background = 'var(--border)'}
                onMouseLeave={e => e.currentTarget.style.background = 'var(--bg-secondary)'}
              >
                {p.image_url
                  ? <img src={p.image_url} alt={p.name} style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
                  : <span style={{ fontSize: 48, color: 'var(--border)', userSelect: 'none' }}>◻</span>
                }
                {p.stock === 0 && (
                  <div style={{ position: 'absolute', inset: 0, background: 'rgba(0,0,0,.35)', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                    <span style={{ fontSize: 10, letterSpacing: '.14em', textTransform: 'uppercase', color: '#fff' }}>Нет в наличии</span>
                  </div>
                )}
                {p.category && (
                  <span style={{
                    position: 'absolute', top: 10, left: 10,
                    fontSize: 8, letterSpacing: '.1em', textTransform: 'uppercase',
                    background: 'var(--bg)', color: 'var(--text-muted)',
                    padding: '3px 7px', border: '0.5px solid var(--border)',
                  }}>
                    {p.category}
                  </span>
                )}
              </div>
              <div style={{ fontSize: 10, fontWeight: 500, letterSpacing: '.14em', textTransform: 'uppercase', color: 'var(--text)', marginBottom: 5 }}>
                {p.name}
              </div>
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

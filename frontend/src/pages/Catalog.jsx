import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { productsAPI } from '../api'
import { CATEGORIES } from '../constants'
import ProductPhoto from '../components/ProductPhoto'

const formatPrice = new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB', maximumFractionDigits: 2, minimumFractionDigits: 0 })
const quickCategories = ['Футболки', 'Худи', 'Аксессуары']

export default function Catalog() {
  const [products, setProducts] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)
  const [search, setSearch] = useState('')
  const [category, setCategory] = useState('')
  const [minPrice, setMinPrice] = useState('')
  const [maxPrice, setMaxPrice] = useState('')
  const [sort, setSort] = useState('newest')
  const [retry, setRetry] = useState(0)

  useEffect(() => {
    let current = true
    const timer = setTimeout(async () => {
      setLoading(true)
      setError(false)
      const params = { limit: 100, sort }
      if (search.trim()) params.search = search.trim()
      if (category) params.category = category
      if (minPrice) params.min_price = minPrice
      if (maxPrice) params.max_price = maxPrice
      try {
        const response = await productsAPI.getAll(params)
        if (current) setProducts(response.data || [])
      } catch {
        if (current) setError(true)
      } finally {
        if (current) setLoading(false)
      }
    }, 250)
    return () => { current = false; clearTimeout(timer) }
  }, [search, category, minPrice, maxPrice, sort, retry])

  const hasFilters = search || category || minPrice || maxPrice || sort !== 'newest'
  const reset = () => { setSearch(''); setCategory(''); setMinPrice(''); setMaxPrice(''); setSort('newest') }

  return (
    <main className="store-shell catalog">
      <header className="catalog-banner">
        <div className="shop-photo catalog-banner__photo" aria-hidden="true"><div className="shop-photo__tile shop-photo__tile--hero" /></div>
        <h1>Каталог</h1>
      </header>
      <section className="catalog-tools" aria-label="Поиск и фильтры">
        <div className="catalog-categories" role="group" aria-label="Быстрый выбор категории">
          {['', ...quickCategories].map(value => (
            <button type="button" key={value} aria-pressed={category === value} onClick={() => setCategory(value)}>
              {value || 'Все товары'}
            </button>
          ))}
        </div>
        <div className="catalog-search">
          <input type="search" value={search} onChange={e => setSearch(e.target.value)} placeholder="Поиск по каталогу" aria-label="Поиск по каталогу" />
          <details className="catalog-filters">
            <summary>Фильтры и сортировка</summary>
            <div className="catalog-filters__panel">
              <label>Категория<select value={category} onChange={e => setCategory(e.target.value)}>
                <option value="">Все категории</option>
                {CATEGORIES.map(value => <option key={value}>{value}</option>)}
              </select></label>
              <label>Сортировка<select value={sort} onChange={e => setSort(e.target.value)}>
                <option value="newest">Новинки</option><option value="price_asc">Сначала дешевле</option><option value="price_desc">Сначала дороже</option>
              </select></label>
              <label>Цена от<input type="number" min="0" value={minPrice} onChange={e => setMinPrice(e.target.value)} /></label>
              <label>Цена до<input type="number" min="0" value={maxPrice} onChange={e => setMaxPrice(e.target.value)} /></label>
              {hasFilters && <button className="store-link" type="button" onClick={reset}>Сбросить фильтры</button>}
            </div>
          </details>
        </div>
      </section>
      {error ? (
        <div className="catalog-message" role="alert">Каталог не загрузился. <button className="store-link" onClick={() => setRetry(value => value + 1)}>Попробовать снова</button></div>
      ) : loading && !products.length ? (
        <p className="catalog-message" role="status">Загрузка товаров…</p>
      ) : !products.length ? (
        <div className="catalog-message" role="status">Товары не найдены.{hasFilters && <> <button className="store-link" onClick={reset}>Сбросить фильтры</button></>}</div>
      ) : (
        <div className="catalog-grid" aria-busy={loading}>
          {products.map(product => (
            <article key={product.id} className="catalog-card">
              <Link to={`/product/${product.id}`} className="catalog-card__image" aria-label={product.name}>
                <ProductPhoto name={product.name} src={product.image_url} />
                {product.stock === 0 && <span className="catalog-card__stock">Нет в наличии</span>}
              </Link>
              <div className="catalog-card__info">
                <div><h2>{product.name}</h2><p>{formatPrice.format(product.price)}</p></div>
                <Link to={`/product/${product.id}`} className="store-button" aria-label={`Подробнее: ${product.name}`}>Подробнее</Link>
              </div>
            </article>
          ))}
        </div>
      )}
    </main>
  )
}

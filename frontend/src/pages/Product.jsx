import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { productsAPI, cartAPI } from '../api'
import { SIZES } from '../constants'
import ProductPhoto from '../components/ProductPhoto'

const currency = new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB', maximumFractionDigits: 2, minimumFractionDigits: 0 })

export default function Product() {
  const { id } = useParams()
  return <ProductDetails key={id} id={id} />
}

function ProductDetails({ id }) {
  const [product, setProduct] = useState(null)
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState('')
  const [selectedSize, setSelectedSize] = useState(null)
  const [qty, setQty] = useState(1)
  const [adding, setAdding] = useState(false)
  const [added, setAdded] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    let current = true
    productsAPI.getByID(id)
      .then(({ data }) => { if (current) setProduct(data) })
      .catch(error => { if (current) setLoadError(error.response?.status === 404 ? 'Товар не найден' : 'Не удалось загрузить товар') })
      .finally(() => { if (current) setLoading(false) })
    return () => { current = false }
  }, [id])

  const addToCart = async () => {
    if (!selectedSize) { setError('Выберите размер'); return }
    setError('')
    setAdding(true)
    try {
      await cartAPI.add({ product_id: Number(id), quantity: qty, size: selectedSize })
      setAdded(true)
      cartAPI.get().then(({ data }) => {
        localStorage.setItem('cartCount', (data || []).length)
        window.dispatchEvent(new Event('cartChanged'))
      }).catch(() => {})
    } catch (error) {
      setError(error.response?.data?.error || 'Не удалось добавить товар в корзину')
    } finally {
      setAdding(false)
    }
  }

  return (
    <main className="store-shell store-product">
      <Link to="/" className="store-link">← Каталог</Link>
      {loading ? <p className="catalog-message" role="status">Загрузка товара…</p> : !product ? (
        <p className="catalog-message" role="alert">{loadError || 'Товар не найден'}</p>
      ) : (
        <div className="store-product__layout">
          <div className="store-product__photo"><ProductPhoto name={product.name} src={product.image_url} /></div>
          <div>
            <h1>{product.name}</h1>
            <p className="store-product__price">{currency.format(product.price)}</p>
            {product.description && <p className="store-product__description">{product.description}</p>}
            {product.stock > 0 ? (
              <>
                <fieldset className="store-product__size">
                  <legend>Размер</legend>
                  <div>{(product.size ? product.size.split(',').map(size => size.trim()).filter(Boolean) : SIZES).map(size => (
                    <button type="button" key={size} aria-pressed={selectedSize === size} onClick={() => { setSelectedSize(size); setError('') }}>{size}</button>
                  ))}</div>
                </fieldset>
                <div className="store-product__qty" role="group" aria-label="Количество">
                  <button type="button" aria-label="Уменьшить количество" disabled={qty <= 1} onClick={() => setQty(value => value - 1)}>−</button>
                  <span>{qty}</span>
                  <button type="button" aria-label="Увеличить количество" disabled={qty >= product.stock} onClick={() => setQty(value => value + 1)}>+</button>
                </div>
                {error && <p className="store-product__message" role="alert">{error}</p>}
                {added ? (
                  <><p className="store-product__message" role="status">Товар в корзине</p><div className="store-product__controls">
                    <Link to="/cart" className="store-button">Перейти в корзину</Link>
                    <button type="button" className="store-link" onClick={() => { setAdded(false); setQty(1) }}>Продолжить выбор</button>
                  </div></>
                ) : <button type="button" className="store-button" disabled={adding} onClick={addToCart}>{adding ? 'Добавляем…' : `В корзину · ${currency.format(product.price * qty)}`}</button>}
              </>
            ) : <p>Нет в наличии</p>}
          </div>
        </div>
      )}
    </main>
  )
}

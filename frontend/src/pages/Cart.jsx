import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { cartAPI } from '../api'
import ProductPhoto from '../components/ProductPhoto'

const currency = new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB', minimumFractionDigits: 0 })

function syncCount(items) {
  localStorage.setItem('cartCount', items.length)
  window.dispatchEvent(new Event('cartChanged'))
}

export default function Cart() {
  const [items, setItems] = useState([])
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState(false)
  const [busy, setBusy] = useState('')
  const [error, setError] = useState('')
  const navigate = useNavigate()

  const load = useCallback(async () => {
    try {
      const { data } = await cartAPI.get()
      const next = data || []
      setItems(next)
      syncCount(next)
      setLoadError(false)
    } catch {
      setLoadError(true)
    } finally { setLoading(false) }
  }, [])

  useEffect(() => { load() }, [load])

  const change = async (item, quantity) => {
    setError('')
    setBusy('cart')
    try {
      if (quantity > 0) await cartAPI.update(item.id, quantity)
      else await cartAPI.remove(item.id)
      await load()
    } catch (error) {
      setError(error.response?.data?.error || 'Не удалось изменить корзину')
    } finally { setBusy('') }
  }

  const checkout = async () => {
    setError('')
    setBusy('checkout')
    try {
      await cartAPI.checkout()
      syncCount([])
      navigate('/orders')
    } catch (error) {
      const message = error.response?.data?.error || 'Не удалось оформить заказ'
      const requestId = error.response?.headers?.['x-request-id']
      setError(requestId ? `${message}. Номер запроса: ${requestId}` : message)
    } finally { setBusy('') }
  }

  const total = items.reduce((sum, item) => sum + item.product_price * item.quantity, 0)

  return (
    <main className="store-shell shop-account shop-cart">
      <h1 className="shop-account__title">Корзина</h1>
      {loading ? <p className="catalog-message" role="status">Загрузка корзины…</p> : loadError ? (
        <div className="shop-panel shop-account__empty" role="alert"><p>Не удалось загрузить корзину</p><button className="store-button" type="button" onClick={() => { setLoading(true); load() }}>Попробовать снова</button></div>
      ) : items.length === 0 ? (
        <div className="shop-panel shop-account__empty"><p>Корзина пока пуста</p><Link className="store-button" to="/">Вернуться в каталог</Link></div>
      ) : (
        <div className="shop-cart__layout">
          <ul className="shop-panel shop-cart__items">
            {items.map(item => (
              <li className="shop-cart__item" key={item.id}>
                <Link to={`/product/${item.product_id}`} className="shop-cart__photo" aria-label={item.product_name}>
                  <ProductPhoto name={item.product_name} src={item.product_image} />
                </Link>
                <div>
                  <h2><Link to={`/product/${item.product_id}`}>{item.product_name}</Link></h2>
                  {item.size && <p className="shop-cart__size">Размер {item.size}</p>}
                  <div className="store-product__qty" role="group" aria-label={`Количество: ${item.product_name}`}>
                    <button type="button" aria-label={item.quantity > 1 ? 'Уменьшить количество' : 'Удалить товар'} disabled={!!busy} onClick={() => change(item, item.quantity - 1)}>−</button>
                    <span>{item.quantity}</span>
                    <button type="button" aria-label="Увеличить количество" disabled={!!busy || item.quantity >= item.product_stock} onClick={() => change(item, item.quantity + 1)}>+</button>
                  </div>
                </div>
                <div className="shop-cart__price">
                  <p>{currency.format(item.product_price * item.quantity)}</p>
                  <button type="button" className="store-link" aria-label={`Удалить: ${item.product_name}`} disabled={!!busy} onClick={() => change(item, 0)}>Удалить</button>
                </div>
              </li>
            ))}
          </ul>
          <aside className="shop-panel shop-cart__summary" aria-labelledby="cart-total">
            <h2 id="cart-total">Ваш заказ</h2>
            <dl><div><dt>Итого</dt><dd>{currency.format(total)}</dd></div></dl>
            <button type="button" className="store-button" onClick={checkout} disabled={!!busy}>{busy === 'checkout' ? 'Оформляем…' : 'Оформить заказ'}</button>
            <p className="shop-cart__payment">Демооплата</p>
            <Link to="/" className="store-link">Продолжить покупки</Link>
            {error && <p className="shop-feedback" role="alert">{error}</p>}
          </aside>
        </div>
      )}
    </main>
  )
}

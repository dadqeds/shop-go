import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { ordersAPI, productsAPI } from '../api'

const STATUS = { paid: 'Оплачен', shipped: 'Отправлен', cancelled: 'Отменён' }
const currency = new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB', minimumFractionDigits: 0 })
const orderDate = new Intl.DateTimeFormat('ru-RU', { dateStyle: 'long' })

export default function Orders() {
  const [orders, setOrders] = useState([])
  const [products, setProducts] = useState({})
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState('')
  const [cancelling, setCancelling] = useState(null)
  const [cancelError, setCancelError] = useState(null)
  const [statusFilter, setStatusFilter] = useState('')
  const [revision, setRevision] = useState(0)

  useEffect(() => {
    let current = true
    productsAPI.getAll({ limit: 100 }).then(({ data }) => {
      if (current) setProducts(Object.fromEntries((data || []).map(product => [product.id, product])))
    }).catch(() => {})
    return () => { current = false }
  }, [])

  useEffect(() => {
    let current = true
    setLoading(true)
    setLoadError('')
    ordersAPI.getAll(statusFilter ? { status: statusFilter } : {}).then(({ data }) => {
      if (current) setOrders(data || [])
    }).catch(() => {
      if (current) setLoadError('Не удалось загрузить заказы')
    }).finally(() => {
      if (current) setLoading(false)
    })
    return () => { current = false }
  }, [statusFilter, revision])

  const cancel = async id => {
    if (!window.confirm('Отменить заказ?')) return
    setCancelling(id)
    setCancelError(null)
    try {
      await ordersAPI.cancel(id)
      setRevision(value => value + 1)
    } catch (error) {
      setCancelError({ id, text: error.response?.data?.error || 'Не удалось отменить заказ' })
    } finally {
      setCancelling(null)
    }
  }

  return (
    <main className="store-shell shop-account shop-orders">
      <h1 className="shop-account__title">Мои заказы</h1>
      <div className="catalog-categories shop-orders__filters" role="group" aria-label="Статус заказа">
        {[['', 'Все заказы'], ...Object.entries(STATUS)].map(([value, name]) => (
          <button type="button" key={value} aria-pressed={statusFilter === value} onClick={() => setStatusFilter(value)}>{name}</button>
        ))}
      </div>
      {loading ? <p className="catalog-message" role="status">Загрузка заказов…</p> : loadError ? (
        <div className="shop-panel shop-account__empty" role="alert">
          <p>{loadError}</p><button className="store-button" type="button" onClick={() => setRevision(value => value + 1)}>Попробовать снова</button>
        </div>
      ) : orders.length === 0 ? (
        <div className="shop-panel shop-account__empty" role="status">
          <p>{statusFilter ? 'Заказов в этом статусе нет' : 'У вас пока нет заказов'}</p>
          {statusFilter ? <button className="store-button" type="button" onClick={() => setStatusFilter('')}>Все заказы</button> : <Link to="/" className="store-button">Перейти в каталог</Link>}
        </div>
      ) : (
        <div className="shop-orders__list">
          {orders.map(order => (
            <article key={order.id} className="shop-panel shop-order" aria-labelledby={`order-title-${order.id}`}>
              <header className="shop-order__header">
                <div>
                  <h2 id={`order-title-${order.id}`}>Заказ № {order.id}</h2>
                  {order.created_at && <time dateTime={order.created_at}>{orderDate.format(new Date(order.created_at))}</time>}
                </div>
                <span className="shop-order__status" data-status={order.status}>{STATUS[order.status] || order.status}</span>
              </header>
              {!!order.items?.length && <ul className="shop-order__items">
                {order.items.map(item => (
                  <li key={item.id}>
                    {products[item.product_id] ? <Link to={`/product/${item.product_id}`}>{products[item.product_id].name}</Link> : <span>Товар № {item.product_id}</span>}
                    <span>{item.quantity} шт. × {currency.format(item.price_at_purchase)}</span>
                  </li>
                ))}
              </ul>}
              <footer className="shop-order__footer">
                <div><p>{order.payment_method === 'demo' ? 'Демооплата' : 'Сумма заказа'}</p><strong>{currency.format(order.total_amount)}</strong></div>
                {order.status === 'paid' && <button className="store-button store-button--outline" type="button" onClick={() => cancel(order.id)} disabled={cancelling !== null}>
                  {cancelling === order.id ? 'Отменяем…' : 'Отменить заказ'}
                </button>}
              </footer>
              {cancelError?.id === order.id && <p className="shop-feedback" role="alert">{cancelError.text}</p>}
            </article>
          ))}
        </div>
      )}
    </main>
  )
}

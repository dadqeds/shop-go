import { useEffect, useState } from "react";
import { adminAPI, productsAPI } from "../api";
import { CATEGORIES, SIZES } from "../constants";

const tabs = ["Пользователи", "Товары", "Заказы"];

const STATUS_LABEL = {
  paid: "Оплачен",
  shipped: "Отправлен",
  cancelled: "Отменён",
};
const currency = new Intl.NumberFormat("ru-RU", { style: "currency", currency: "RUB", minimumFractionDigits: 0 });

export default function Admin() {
  const [tab, setTab] = useState(0);
  const [users, setUsers] = useState([]);
  const [products, setProducts] = useState([]);
  const [orders, setOrders] = useState([]);
  const [loading, setLoading] = useState(true);
  const [ordersError, setOrdersError] = useState("");
  const [reload, setReload] = useState(0);
  const [changingOrder, setChangingOrder] = useState(null);
  const [productForm, setProductForm] = useState({
    name: "",
    description: "",
    price: "",
    image_url: "",
    category: "",
    size: "",
    stock: "",
  });
  const [editingProduct, setEditingProduct] = useState(null);
  const [showProductForm, setShowProductForm] = useState(false);
  const [msg, setMsg] = useState("");
  const [msgError, setMsgError] = useState(false);

  const selectedSizes = productForm.size ? productForm.size.split(',').filter(Boolean) : []
  const toggleSize = (s) => {
    const updated = selectedSizes.includes(s)
      ? selectedSizes.filter(x => x !== s)
      : [...selectedSizes, s]
    setProductForm(f => ({ ...f, size: updated.join(',') }))
  }

  const flash = (m, isError = false) => {
    setMsg(m);
    setMsgError(isError);
    setTimeout(() => setMsg(""), 3000);
  };

  useEffect(() => {
    let current = true;
    setLoading(true);
    setOrdersError("");
    Promise.allSettled([adminAPI.getUsers(), productsAPI.getAll(), adminAPI.getOrders()])
      .then(([userResult, productResult, orderResult]) => {
        if (!current) return;
        if (userResult.status === "fulfilled") setUsers(userResult.value.data || []);
        if (productResult.status === "fulfilled") setProducts(productResult.value.data || []);
        if (orderResult.status === "fulfilled") setOrders(orderResult.value.data || []);
        else setOrdersError(orderResult.reason.response?.status === 403
          ? "Для просмотра заказов нужны права администратора."
          : "Не удалось загрузить заказы.");
        setLoading(false);
      });
    return () => { current = false; };
  }, [reload]);

  const shipOrder = async (id) => {
    setChangingOrder(id);
    try {
      await adminAPI.updateOrderStatus(id, "shipped");
      setOrders((previous) => previous.map((order) => order.id === id ? { ...order, status: "shipped" } : order));
      flash("Заказ отмечен как отправленный");
    } catch (error) {
      flash(error.response?.data?.error || "Не удалось обновить статус", true);
    } finally {
      setChangingOrder(null);
    }
  };

  const saveProduct = async () => {
    const data = {
      ...productForm,
      price: parseFloat(productForm.price),
      stock: parseInt(productForm.stock),
    };
    try {
      if (editingProduct) {
        await adminAPI.updateProduct(editingProduct.id, data);
        setProducts((p) =>
          p.map((x) => (x.id === editingProduct.id ? { ...x, ...data } : x)),
        );
        flash("Товар обновлён");
      } else {
        await adminAPI.createProduct(data);
        productsAPI.getAll().then((r) => setProducts(r.data || []));
        flash("Товар добавлен");
      }
      setShowProductForm(false);
      setEditingProduct(null);
      setProductForm({
        name: "",
        description: "",
        price: "",
        image_url: "",
        category: "",
        size: "",
        stock: "",
      });
    } catch (e) {
      flash(e.response?.data?.error || "Ошибка при сохранении", true);
    }
  };

  const deleteProduct = async (id) => {
    if (!confirm("Удалить товар?")) return;
    try {
      await adminAPI.deleteProduct(id);
      setProducts((p) => p.filter((x) => x.id !== id));
      flash("Товар удалён");
    } catch (e) {
      flash(e.response?.data?.error || "Ошибка при удалении", true);
    }
  };

  const thStyle = {
    fontSize: 9,
    letterSpacing: ".12em",
    textTransform: "uppercase",
    color: "var(--text-muted)",
    padding: "8px 12px",
    borderBottom: "0.5px solid var(--border)",
    fontWeight: 400,
    textAlign: "left",
  };
  const tdStyle = {
    padding: "12px",
    borderBottom: "0.5px solid var(--border)",
    fontSize: 12,
    color: "var(--text)",
  };
  const inputStyle = {
    width: "100%",
    padding: "8px 10px",
    background: "var(--bg-secondary)",
    color: "var(--text)",
    border: "0.5px solid var(--border)",
    fontSize: 12,
    outline: "none",
  };

  return (
    <div
      style={{
        display: "grid",
        gridTemplateColumns: "200px 1fr",
        minHeight: "calc(100vh - 54px)",
      }}
    >
      <div
        style={{
          borderRight: "0.5px solid var(--border)",
          paddingTop: "1.5rem",
          background: "var(--bg)",
        }}
      >
        <div
          style={{
            padding: "0 1.5rem 1.5rem",
            fontSize: 10,
            letterSpacing: ".14em",
            textTransform: "uppercase",
            color: "var(--text-muted)",
            borderBottom: "0.5px solid var(--border)",
            marginBottom: "0.5rem",
          }}
        >
          Управление
        </div>
        {tabs.map((t, i) => (
          <button
            key={t}
            onClick={() => setTab(i)}
            style={{
              display: "block",
              width: "100%",
              textAlign: "left",
              padding: "10px 1.5rem",
              background: "none",
              border: "none",
              borderLeft:
                tab === i ? "2px solid var(--accent)" : "2px solid transparent",
              fontSize: 11,
              letterSpacing: ".1em",
              textTransform: "uppercase",
              color: tab === i ? "var(--accent)" : "var(--text-muted)",
              fontWeight: tab === i ? 500 : 400,
            }}
          >
            {t}
          </button>
        ))}
      </div>

      <div style={{ padding: "2rem", background: "var(--bg-secondary)" }}>
        {msg && (
          <div
            style={{
              fontSize: 10,
              letterSpacing: ".1em",
              textTransform: "uppercase",
              color: msgError ? "#E24B4A" : "var(--accent)",
              marginBottom: "1rem",
            }}
          >
            {msg}
          </div>
        )}

        {loading ? (
          <div
            style={{
              fontSize: 11,
              letterSpacing: ".14em",
              textTransform: "uppercase",
              color: "var(--text-muted)",
            }}
          >
            Загрузка...
          </div>
        ) : (
          <>
            {tab === 0 && (
              <div>
                <div
                  style={{
                    display: "grid",
                    gridTemplateColumns: "repeat(3, 1fr)",
                    gap: 12,
                    marginBottom: "1.5rem",
                  }}
                >
                  {[
                    { label: "Пользователей", value: users.length },
                    { label: "Заказов", value: orders.length },
                    { label: "Товаров", value: products.length },
                  ].map(({ label, value }) => (
                    <div
                      key={label}
                      style={{
                        background: "var(--bg)",
                        border: "0.5px solid var(--border)",
                        padding: "1rem 1.25rem",
                      }}
                    >
                      <div
                        style={{
                          fontSize: 9,
                          letterSpacing: ".12em",
                          textTransform: "uppercase",
                          color: "var(--text-muted)",
                          marginBottom: 8,
                        }}
                      >
                        {label}
                      </div>
                      <div
                        style={{
                          fontSize: 28,
                          fontWeight: 500,
                          color: "var(--accent)",
                        }}
                      >
                        {value}
                      </div>
                    </div>
                  ))}
                </div>

                <div
                  style={{
                    background: "var(--bg)",
                    border: "0.5px solid var(--border)",
                  }}
                >
                  <table style={{ width: "100%", borderCollapse: "collapse" }}>
                    <thead>
                      <tr>
                        <th style={thStyle}>Имя</th>
                        <th style={thStyle}>Email</th>
                      </tr>
                    </thead>
                    <tbody>
                      {users.map((u) => (
                        <tr key={u.id}>
                          <td style={tdStyle}>{u.name}</td>
                          <td
                            style={{ ...tdStyle, color: "var(--text-muted)" }}
                          >
                            {u.email}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            )}

            {tab === 1 && (
              <div>
                <div
                  style={{
                    display: "flex",
                    justifyContent: "flex-end",
                    marginBottom: "1rem",
                  }}
                >
                  <button
                    onClick={() => {
                      setShowProductForm(true);
                      setEditingProduct(null);
                    }}
                    style={{
                      background: "var(--text)",
                      color: "var(--bg)",
                      border: "none",
                      padding: "10px 20px",
                      fontSize: 10,
                      letterSpacing: ".12em",
                      textTransform: "uppercase",
                    }}
                  >
                    + Добавить товар
                  </button>
                </div>

                {showProductForm && (
                  <div
                    style={{
                      background: "var(--bg)",
                      border: "0.5px solid var(--border)",
                      padding: "1.5rem",
                      marginBottom: "1.5rem",
                    }}
                  >
                    <div
                      style={{
                        display: "grid",
                        gridTemplateColumns: "1fr 1fr",
                        gap: 12,
                        marginBottom: 12,
                      }}
                    >
                      {[
                        ["name", "Название"],
                        ["description", "Описание"],
                        ["price", "Цена"],
                        ["image_url", "URL фото"],
                        ["stock", "Количество"],
                      ].map(([key, label]) => (
                        <div key={key}>
                          <div
                            style={{
                              fontSize: 9,
                              letterSpacing: ".12em",
                              textTransform: "uppercase",
                              color: "var(--text-muted)",
                              marginBottom: 4,
                            }}
                          >
                            {label}
                          </div>
                          <input
                            value={productForm[key]}
                            onChange={(e) =>
                              setProductForm((f) => ({
                                ...f,
                                [key]: e.target.value,
                              }))
                            }
                            style={inputStyle}
                          />
                        </div>
                      ))}

                      <div>
                        <div style={{ fontSize: 9, letterSpacing: ".12em", textTransform: "uppercase", color: "var(--text-muted)", marginBottom: 4 }}>
                          Категория
                        </div>
                        <select
                          value={productForm.category}
                          onChange={e => setProductForm(f => ({ ...f, category: e.target.value }))}
                          style={{ ...inputStyle, cursor: 'pointer' }}
                        >
                          <option value="">— не выбрано —</option>
                          {CATEGORIES.map(c => <option key={c} value={c}>{c}</option>)}
                        </select>
                      </div>

                      <div>
                        <div style={{ fontSize: 9, letterSpacing: ".12em", textTransform: "uppercase", color: "var(--text-muted)", marginBottom: 8 }}>
                          Размеры
                        </div>
                        <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                          {SIZES.map(s => (
                            <button
                              key={s}
                              type="button"
                              onClick={() => toggleSize(s)}
                              style={{
                                width: 36, height: 36,
                                border: selectedSizes.includes(s) ? '1px solid var(--text)' : '0.5px solid var(--border)',
                                background: selectedSizes.includes(s) ? 'var(--text)' : 'transparent',
                                color: selectedSizes.includes(s) ? 'var(--bg)' : 'var(--text)',
                                fontSize: 9, letterSpacing: '.06em', textTransform: 'uppercase',
                                cursor: 'pointer',
                              }}
                            >
                              {s}
                            </button>
                          ))}
                        </div>
                      </div>
                    </div>
                    <div style={{ display: "flex", gap: 8 }}>
                      <button
                        onClick={saveProduct}
                        style={{
                          background: "var(--text)",
                          color: "var(--bg)",
                          border: "none",
                          padding: "10px 20px",
                          fontSize: 10,
                          letterSpacing: ".12em",
                          textTransform: "uppercase",
                        }}
                      >
                        Сохранить
                      </button>
                      <button
                        onClick={() => {
                          setShowProductForm(false);
                          setEditingProduct(null);
                        }}
                        style={{
                          background: "none",
                          border: "0.5px solid var(--border)",
                          padding: "10px 20px",
                          fontSize: 10,
                          letterSpacing: ".12em",
                          textTransform: "uppercase",
                          color: "var(--text-muted)",
                        }}
                      >
                        Отмена
                      </button>
                    </div>
                  </div>
                )}

                <div
                  style={{
                    background: "var(--bg)",
                    border: "0.5px solid var(--border)",
                  }}
                >
                  <table style={{ width: "100%", borderCollapse: "collapse" }}>
                    <thead>
                      <tr>
                        <th style={thStyle}>Название</th>
                        <th style={thStyle}>Цена</th>
                        <th style={thStyle}>Остаток</th>
                        <th style={thStyle}></th>
                      </tr>
                    </thead>
                    <tbody>
                      {products.map((p) => (
                        <tr key={p.id}>
                          <td style={tdStyle}>{p.name}</td>
                          <td style={tdStyle}>
                            {Number(p.price).toLocaleString("ru-RU")} ₽
                          </td>
                          <td
                            style={{
                              ...tdStyle,
                              color: p.stock === 0 ? "#E24B4A" : "var(--text)",
                            }}
                          >
                            {p.stock}
                          </td>
                          <td style={tdStyle}>
                            <div style={{ display: "flex", gap: 6 }}>
                              <button
                                onClick={() => {
                                  setEditingProduct(p);
                                  setProductForm({
                                    name: p.name,
                                    description: p.description || "",
                                    price: p.price,
                                    image_url: p.image_url || "",
                                    category: p.category || "",
                                    size: p.size || "",
                                    stock: p.stock,
                                  });
                                  setShowProductForm(true);
                                }}
                                style={{
                                  background: "none",
                                  border: "0.5px solid var(--border)",
                                  padding: "5px 12px",
                                  fontSize: 10,
                                  letterSpacing: ".1em",
                                  textTransform: "uppercase",
                                  color: "var(--text)",
                                }}
                              >
                                Ред.
                              </button>
                              <button
                                onClick={() => deleteProduct(p.id)}
                                style={{
                                  background: "none",
                                  border: "0.5px solid #E24B4A",
                                  padding: "5px 12px",
                                  fontSize: 10,
                                  letterSpacing: ".1em",
                                  textTransform: "uppercase",
                                  color: "#E24B4A",
                                }}
                              >
                                Удал.
                              </button>
                            </div>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            )}

            {tab === 2 && (
              ordersError ? (
                <div className="shop-panel shop-account__empty" role="alert">
                  <p>{ordersError}</p>
                  <button className="store-button" type="button" onClick={() => setReload(value => value + 1)}>Попробовать снова</button>
                </div>
              ) : orders.length === 0 ? (
                <p className="shop-panel shop-account__empty">Заказов пока нет</p>
              ) : (
                <div className="admin-orders" aria-label="Все заказы магазина">
                  <table>
                    <thead>
                      <tr><th scope="col">Заказ</th><th scope="col">Профиль</th><th scope="col">Сумма</th><th scope="col">Статус</th><th scope="col">Действие</th></tr>
                    </thead>
                    <tbody>
                      {orders.map(order => (
                        <tr key={order.id}>
                          <th scope="row">№ {order.id}</th>
                          <td>{users.find(user => user.id === order.user_id)?.name || `№ ${order.user_id}`}</td>
                          <td>{currency.format(order.total_amount)}</td>
                          <td><span className="shop-order__status" data-status={order.status}>{STATUS_LABEL[order.status] || order.status}</span></td>
                          <td>{order.status === "paid" && <button className="store-button" type="button" disabled={changingOrder !== null} onClick={() => shipOrder(order.id)}>
                            {changingOrder === order.id ? "Сохраняем…" : "Отметить отправленным"}
                          </button>}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )
            )}
          </>
        )}
      </div>
    </div>
  );
}

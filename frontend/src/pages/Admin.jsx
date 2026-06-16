import { useEffect, useState } from "react";
import { adminAPI, productsAPI } from "../api";

const tabs = ["Пользователи", "Товары", "Заказы"];

import { CATEGORIES, SIZES } from '../constants'

const STATUS_LABEL = {
  pending: "В обработке",
  paid: "Оплачен",
  shipped: "Отправлен",
  cancelled: "Отменён",
};
const STATUSES = ["pending", "paid", "shipped", "cancelled"];

export default function Admin() {
  const [tab, setTab] = useState(0);
  const [users, setUsers] = useState([]);
  const [products, setProducts] = useState([]);
  const [orders, setOrders] = useState([]);
  const [loading, setLoading] = useState(false);
  const [balanceInput, setBalanceInput] = useState({});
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
    setLoading(true);
    Promise.all([
      adminAPI.getUsers().then((r) => setUsers(r.data || [])),
      adminAPI.getOrders().then((r) => setOrders(r.data || [])),
      productsAPI.getAll().then((r) => setProducts(r.data || [])),
    ]).finally(() => setLoading(false));
  }, []);

  const addBalance = async (userId) => {
    const amount = parseFloat(balanceInput[userId]);
    if (!amount || amount <= 0) return;
    try {
      await adminAPI.addBalance(userId, amount);
      setUsers((u) =>
        u.map((x) =>
          x.id === userId ? { ...x, balance: x.balance + amount } : x,
        ),
      );
      setBalanceInput((b) => ({ ...b, [userId]: "" }));
      flash("Баланс пополнен");
    } catch (e) {
      flash(e.response?.data?.error || "Ошибка при пополнении", true);
    }
  };

  const updateStatus = async (orderId, status) => {
    try {
      await adminAPI.updateOrderStatus(orderId, status);
      setOrders((o) => o.map((x) => (x.id === orderId ? { ...x, status } : x)));
      flash("Статус обновлён");
    } catch (e) {
      flash(e.response?.data?.error || "Ошибка при обновлении статуса", true);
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
                        <th style={thStyle}>Баланс</th>
                        <th style={thStyle}>Пополнить</th>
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
                          <td
                            style={{
                              ...tdStyle,
                              color: "var(--accent)",
                              fontWeight: 500,
                            }}
                          >
                            {Number(u.balance).toLocaleString("ru-RU")} ₽
                          </td>
                          <td style={tdStyle}>
                            <div style={{ display: "flex", gap: 6 }}>
                              <input
                                type="number"
                                placeholder="Сумма"
                                value={balanceInput[u.id] || ""}
                                onChange={(e) =>
                                  setBalanceInput((b) => ({
                                    ...b,
                                    [u.id]: e.target.value,
                                  }))
                                }
                                style={{ ...inputStyle, width: 100 }}
                              />
                              <button
                                onClick={() => addBalance(u.id)}
                                style={{
                                  background: "var(--text)",
                                  color: "var(--bg)",
                                  border: "none",
                                  padding: "8px 14px",
                                  fontSize: 10,
                                  letterSpacing: ".1em",
                                  textTransform: "uppercase",
                                }}
                              >
                                + Добавить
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
              <div
                style={{
                  background: "var(--bg)",
                  border: "0.5px solid var(--border)",
                }}
              >
                <table style={{ width: "100%", borderCollapse: "collapse" }}>
                  <thead>
                    <tr>
                      <th style={thStyle}>#</th>
                      <th style={thStyle}>Пользователь</th>
                      <th style={thStyle}>Сумма</th>
                      <th style={thStyle}>Статус</th>
                    </tr>
                  </thead>
                  <tbody>
                    {orders.map((o) => (
                      <tr key={o.id}>
                        <td style={{ ...tdStyle, color: "var(--text-muted)" }}>
                          {o.id}
                        </td>
                        <td style={tdStyle}>{o.user_id}</td>
                        <td style={{ ...tdStyle, fontWeight: 500 }}>
                          {Number(o.total_amount).toLocaleString("ru-RU")} ₽
                        </td>
                        <td style={tdStyle}>
                          <select
                            value={o.status}
                            onChange={(e) => updateStatus(o.id, e.target.value)}
                            style={{
                              background: "var(--bg-secondary)",
                              color: "var(--text)",
                              border: "0.5px solid var(--border)",
                              padding: "5px 8px",
                              fontSize: 11,
                              outline: "none",
                              cursor: "pointer",
                            }}
                          >
                            {STATUSES.map((s) => (
                              <option key={s} value={s}>
                                {STATUS_LABEL[s]}
                              </option>
                            ))}
                          </select>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </>
        )}
      </div>
    </div>
  );
}

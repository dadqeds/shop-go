import { useEffect, useState } from "react";
import { useParams, useNavigate } from "react-router-dom";
import { productsAPI, cartAPI } from "../api";

const ALL_SIZES = ["XS", "S", "M", "L", "XL", "XXL"];

export default function Product() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [product, setProduct] = useState(null);
  const [loading, setLoading] = useState(true);
  const [selectedSize, setSelectedSize] = useState(null);
  const [qty, setQty] = useState(1);
  const [adding, setAdding] = useState(false);
  const [added, setAdded] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    productsAPI
      .getByID(id)
      .then((r) => setProduct(r.data))
      .finally(() => setLoading(false));
  }, [id]);

  const addToCart = async () => {
    if (!selectedSize) {
      setError("Выберите размер");
      return;
    }
    setError("");
    setAdding(true);
    try {
      await cartAPI.add({ product_id: Number(id), quantity: qty, size: selectedSize });
      const prev = parseInt(localStorage.getItem("cartCount") || "0");
      localStorage.setItem("cartCount", prev + qty);
      window.dispatchEvent(new Event("cartChanged"));
      setAdded(true);
    } catch (e) {
      setError(e.response?.data?.error || "Ошибка");
    } finally {
      setAdding(false);
    }
  };

  if (loading)
    return (
      <div style={{ display: "flex", alignItems: "center", justifyContent: "center", minHeight: "60vh" }}>
        <span style={{ fontSize: 11, letterSpacing: ".14em", textTransform: "uppercase", color: "var(--text-muted)" }}>
          Загрузка...
        </span>
      </div>
    );

  if (!product)
    return (
      <div style={{ textAlign: "center", padding: "6rem", color: "var(--text-muted)" }}>
        <div style={{ fontSize: 11, letterSpacing: ".14em", textTransform: "uppercase" }}>
          Товар не найден
        </div>
      </div>
    );

  const availableSizes = product.size
    ? product.size.split(",").filter(Boolean)
    : ALL_SIZES;

  return (
    <div style={{ padding: "2.5rem", display: "flex", flexDirection: "column", alignItems: "center" }}>
      <button
        onClick={() => navigate(-1)}
        style={{
          background: "none", border: "none", alignSelf: "flex-start",
          fontSize: 11, letterSpacing: ".1em", textTransform: "uppercase",
          color: "var(--text-muted)", marginBottom: "2.5rem",
          display: "flex", alignItems: "center", gap: 8,
        }}
      >
        ← Назад
      </button>

      <div style={{ position: "relative", marginBottom: "2rem" }}>
        <div style={{
          position: "absolute", left: -60, top: "40%",
          width: 100, height: 100, borderRadius: "50%",
          background: "var(--accent)", opacity: 0.08, filter: "blur(28px)", pointerEvents: "none",
        }} />
        <div style={{
          position: "absolute", right: -60, top: "40%",
          width: 100, height: 100, borderRadius: "50%",
          background: "var(--accent)", opacity: 0.08, filter: "blur(28px)", pointerEvents: "none",
        }} />
        <div style={{
          width: 320, height: 360, background: "var(--bg-secondary)",
          display: "flex", alignItems: "center", justifyContent: "center", overflow: "hidden",
        }}>
          {product.image_url ? (
            <img src={product.image_url} alt={product.name}
              style={{ width: "100%", height: "100%", objectFit: "cover" }} />
          ) : (
            <span style={{ fontSize: 80, color: "var(--border)" }}>◻</span>
          )}
        </div>
      </div>

      <div style={{
        fontSize: 14, fontWeight: 500, letterSpacing: ".16em",
        textTransform: "uppercase", color: "var(--text)",
        marginBottom: 14, textAlign: "center",
      }}>
        {product.name}
      </div>

      {product.description && (
        <div style={{
          fontSize: 10, letterSpacing: ".1em", textTransform: "uppercase",
          color: "var(--text-muted)", textAlign: "center",
          lineHeight: 2.2, marginBottom: "1.5rem", maxWidth: 320,
        }}>
          {product.description.split("\n").map((line, i) => (
            <div key={i}>— {line}</div>
          ))}
        </div>
      )}

      {product.stock > 0 ? (
        <>
          <div style={{
            fontSize: 10, letterSpacing: ".1em", textTransform: "uppercase",
            color: "var(--text-muted)", marginBottom: 10,
          }}>
            Выберите размер
          </div>
          {/* Quantity */}
          <div style={{ display: "flex", alignItems: "center", gap: 16, marginBottom: "1.25rem" }}>
            <button
              onClick={() => setQty(q => Math.max(1, q - 1))}
              style={{ background: "none", border: "0.5px solid var(--border)", width: 32, height: 32, fontSize: 16, color: "var(--text)", cursor: "pointer" }}
            >−</button>
            <span style={{ fontSize: 13, fontWeight: 500, letterSpacing: ".04em", color: "var(--text)", minWidth: 20, textAlign: "center" }}>{qty}</span>
            <button
              onClick={() => setQty(q => Math.min(product.stock, q + 1))}
              style={{ background: "none", border: "0.5px solid var(--border)", width: 32, height: 32, fontSize: 16, color: "var(--text)", cursor: "pointer" }}
            >+</button>
          </div>

          <div style={{
            display: "flex", gap: 6, marginBottom: "1.5rem",
            flexWrap: "wrap", justifyContent: "center",
          }}>
            {availableSizes.map((sz) => (
              <button
                key={sz}
                onClick={() => setSelectedSize(sz)}
                style={{
                  width: 40, height: 40,
                  border: selectedSize === sz ? "1px solid var(--text)" : "0.5px solid var(--border)",
                  background: selectedSize === sz ? "var(--text)" : "transparent",
                  color: selectedSize === sz ? "var(--bg)" : "var(--text)",
                  fontSize: 10, letterSpacing: ".06em", textTransform: "uppercase",
                  transition: "all .15s", cursor: "pointer",
                }}
              >
                {sz}
              </button>
            ))}
          </div>

          {error && (
            <div style={{ fontSize: 11, color: "var(--accent)", letterSpacing: ".06em", marginBottom: "1rem" }}>
              {error}
            </div>
          )}

          {added ? (
            <div style={{ textAlign: "center" }}>
              <div style={{ fontSize: 11, letterSpacing: ".1em", textTransform: "uppercase", color: "var(--text)", marginBottom: "1rem" }}>
                Добавлено в корзину
              </div>
              <div style={{ display: "flex", gap: 10, justifyContent: "center" }}>
                <button onClick={() => navigate("/cart")} style={{
                  background: "var(--text)", color: "var(--bg)", border: "none",
                  padding: "10px 20px", fontSize: 10, letterSpacing: ".12em",
                  textTransform: "uppercase", cursor: "pointer",
                }}>
                  Корзина
                </button>
                <button onClick={() => { setAdded(false); setQty(1); }} style={{
                  background: "none", border: "0.5px solid var(--border)",
                  padding: "10px 20px", fontSize: 10, letterSpacing: ".12em",
                  textTransform: "uppercase", color: "var(--text)", cursor: "pointer",
                }}>
                  Продолжить
                </button>
              </div>
            </div>
          ) : (
            <button
              onClick={addToCart}
              disabled={adding}
              style={{
                background: "var(--text)", color: "var(--bg)", border: "none",
                padding: "14px 0", fontSize: 10, fontWeight: 500,
                letterSpacing: ".16em", textTransform: "uppercase",
                width: 320, opacity: adding ? 0.6 : 1,
                transition: "background .15s", cursor: "pointer",
              }}
              onMouseEnter={(e) => (e.currentTarget.style.background = "var(--accent)")}
              onMouseLeave={(e) => (e.currentTarget.style.background = "var(--text)")}
            >
              {adding ? "..." : `В корзину — ${Number(product.price * qty).toLocaleString("ru-RU")} ₽`}
            </button>
          )}
        </>
      ) : (
        <div style={{
          fontSize: 11, letterSpacing: ".1em",
          textTransform: "uppercase", color: "var(--text-muted)",
        }}>
          Нет в наличии
        </div>
      )}

      <button
        onClick={() => navigate(-1)}
        style={{
          marginTop: "2rem", background: "none", border: "none",
          fontSize: 18, color: "var(--text-muted)", lineHeight: 1, cursor: "pointer",
        }}
      >
        ×
      </button>
    </div>
  );
}

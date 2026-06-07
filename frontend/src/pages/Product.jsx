import { useEffect, useState } from "react";
import { useParams, useNavigate } from "react-router-dom";
import { productsAPI, ordersAPI } from "../api";

const SIZES = ["XS", "S", "M", "L", "XL", "XXL"];

export default function Product() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [product, setProduct] = useState(null);
  const [loading, setLoading] = useState(true);
  const [selectedSize, setSelectedSize] = useState(null);
  const [ordering, setOrdering] = useState(false);
  const [done, setDone] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    productsAPI
      .getByID(id)
      .then((r) => setProduct(r.data))
      .finally(() => setLoading(false));
  }, [id]);

  const order = async () => {
    if (!selectedSize) {
      setError("Выберите размер");
      return;
    }

    const user = JSON.parse(localStorage.getItem("user") || "{}");
    if ((user.balance || 0) < product.price) {
      setError(
        `Недостаточно средств. Баланс: ${Number(user.balance || 0).toLocaleString("ru-RU")} ₽`,
      );
      return;
    }

    setError("");
    setOrdering(true);
    try {
      await ordersAPI.create([{ product_id: Number(id), quantity: 1 }]);
      setDone(true);
      user.balance = (user.balance || 0) - product.price;
      localStorage.setItem("user", JSON.stringify(user));
    } catch (e) {
      setError(e.response?.data?.error || "Ошибка при заказе");
    } finally {
      setOrdering(false);
    }
  };

  if (loading)
    return (
      <div
        style={{
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          minHeight: "60vh",
        }}
      >
        <span
          style={{
            fontSize: 11,
            letterSpacing: ".14em",
            textTransform: "uppercase",
            color: "var(--text-muted)",
          }}
        >
          Загрузка...
        </span>
      </div>
    );

  if (!product)
    return (
      <div
        style={{
          textAlign: "center",
          padding: "6rem",
          color: "var(--text-muted)",
        }}
      >
        <div
          style={{
            fontSize: 11,
            letterSpacing: ".14em",
            textTransform: "uppercase",
          }}
        >
          Товар не найден
        </div>
      </div>
    );

  return (
    <div
      style={{
        padding: "2.5rem",
        display: "flex",
        flexDirection: "column",
        alignItems: "center",
      }}
    >
      <button
        onClick={() => navigate(-1)}
        style={{
          background: "none",
          border: "none",
          alignSelf: "flex-start",
          fontSize: 11,
          letterSpacing: ".1em",
          textTransform: "uppercase",
          color: "var(--text-muted)",
          marginBottom: "2.5rem",
          display: "flex",
          alignItems: "center",
          gap: 8,
        }}
      >
        ← Назад
      </button>

      <div style={{ position: "relative", marginBottom: "2rem" }}>
        <div
          style={{
            position: "absolute",
            left: -60,
            top: "40%",
            width: 100,
            height: 100,
            borderRadius: "50%",
            background: "var(--accent)",
            opacity: 0.08,
            filter: "blur(28px)",
            pointerEvents: "none",
          }}
        />
        <div
          style={{
            position: "absolute",
            right: -60,
            top: "40%",
            width: 100,
            height: 100,
            borderRadius: "50%",
            background: "var(--accent)",
            opacity: 0.08,
            filter: "blur(28px)",
            pointerEvents: "none",
          }}
        />
        <div
          style={{
            width: 320,
            height: 360,
            background: "var(--bg-secondary)",
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            overflow: "hidden",
          }}
        >
          {product.image_url ? (
            <img
              src={product.image_url}
              alt={product.name}
              style={{ width: "100%", height: "100%", objectFit: "cover" }}
            />
          ) : (
            <span style={{ fontSize: 80, color: "var(--border)" }}>◻</span>
          )}
        </div>
      </div>

      <div
        style={{
          fontSize: 14,
          fontWeight: 500,
          letterSpacing: ".16em",
          textTransform: "uppercase",
          color: "var(--text)",
          marginBottom: 14,
          textAlign: "center",
        }}
      >
        {product.name}
      </div>

      {product.description && (
        <div
          style={{
            fontSize: 10,
            letterSpacing: ".1em",
            textTransform: "uppercase",
            color: "var(--text-muted)",
            textAlign: "center",
            lineHeight: 2.2,
            marginBottom: "1.5rem",
            maxWidth: 320,
          }}
        >
          {product.description.split("\n").map((line, i) => (
            <div key={i}>— {line}</div>
          ))}
        </div>
      )}

      {product.stock > 0 ? (
        <>
          <div
            style={{
              fontSize: 10,
              letterSpacing: ".1em",
              textTransform: "uppercase",
              color: "var(--text-muted)",
              marginBottom: 10,
            }}
          >
            Выберите размер
          </div>
          <div
            style={{
              display: "flex",
              gap: 6,
              marginBottom: "1.5rem",
              flexWrap: "wrap",
              justifyContent: "center",
            }}
          >
            {SIZES.map((sz) => (
              <button
                key={sz}
                onClick={() => setSelectedSize(sz)}
                style={{
                  width: 40,
                  height: 40,
                  border:
                    selectedSize === sz
                      ? "1px solid var(--text)"
                      : "0.5px solid var(--border)",
                  background:
                    selectedSize === sz ? "var(--text)" : "transparent",
                  color: selectedSize === sz ? "var(--bg)" : "var(--text)",
                  fontSize: 10,
                  letterSpacing: ".06em",
                  textTransform: "uppercase",
                  transition: "all .15s",
                }}
              >
                {sz}
              </button>
            ))}
          </div>

          {error && (
            <div
              style={{
                fontSize: 11,
                color: "var(--accent)",
                letterSpacing: ".06em",
                marginBottom: "1rem",
              }}
            >
              {error}
            </div>
          )}

          {done ? (
            <div style={{ textAlign: "center" }}>
              <div
                style={{
                  fontSize: 11,
                  letterSpacing: ".1em",
                  textTransform: "uppercase",
                  color: "var(--text)",
                  marginBottom: "1rem",
                }}
              >
                Заказ оформлен
              </div>
              <button
                onClick={() => navigate("/orders")}
                style={{
                  background: "none",
                  border: "0.5px solid var(--border)",
                  padding: "10px 24px",
                  fontSize: 10,
                  letterSpacing: ".12em",
                  textTransform: "uppercase",
                  color: "var(--text)",
                }}
              >
                Мои заказы
              </button>
            </div>
          ) : (
            <button
              onClick={order}
              disabled={ordering}
              style={{
                background: "var(--text)",
                color: "var(--bg)",
                border: "none",
                padding: "14px 0",
                fontSize: 10,
                fontWeight: 500,
                letterSpacing: ".16em",
                textTransform: "uppercase",
                width: 320,
                opacity: ordering ? 0.6 : 1,
                transition: "background .15s",
              }}
              onMouseEnter={(e) =>
                (e.currentTarget.style.background = "var(--accent)")
              }
              onMouseLeave={(e) =>
                (e.currentTarget.style.background = "var(--text)")
              }
            >
              {ordering
                ? "..."
                : `Заказать — ${Number(product.price).toLocaleString("ru-RU")} ₽`}
            </button>
          )}
        </>
      ) : (
        <div
          style={{
            fontSize: 11,
            letterSpacing: ".1em",
            textTransform: "uppercase",
            color: "var(--text-muted)",
          }}
        >
          Нет в наличии
        </div>
      )}

      <button
        onClick={() => navigate(-1)}
        style={{
          marginTop: "2rem",
          background: "none",
          border: "none",
          fontSize: 18,
          color: "var(--text-muted)",
          lineHeight: 1,
        }}
      >
        ×
      </button>
    </div>
  );
}

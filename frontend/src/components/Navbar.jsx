import { useEffect, useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { cartAPI } from "../api";

export default function Navbar({ theme, toggleTheme }) {
  const location = useLocation();
  const navigate = useNavigate();
  const [user, setUser] = useState(() =>
    JSON.parse(localStorage.getItem("user") || "null"),
  );
  const [cartCount, setCartCount] = useState(
    parseInt(localStorage.getItem("cartCount") || "0"),
  );

  useEffect(() => {
    const token = localStorage.getItem("token");
    if (!token) return;
    fetch("/api/me", { headers: { Authorization: `Bearer ${token}` } })
      .then((r) => (r.ok ? r.json() : null))
      .then((data) => {
        if (data) {
          localStorage.setItem("user", JSON.stringify(data));
          setUser(data);
        }
      })
      .catch(() => {});
    cartAPI.get()
      .then((r) => {
        const count = (r.data || []).length;
        localStorage.setItem("cartCount", count);
        setCartCount(count);
      })
      .catch(() => {});
  }, [location.pathname]);

  useEffect(() => {
    const update = () =>
      setCartCount(parseInt(localStorage.getItem("cartCount") || "0"));
    window.addEventListener("cartChanged", update);
    return () => window.removeEventListener("cartChanged", update);
  }, []);

  const logout = () => {
    localStorage.removeItem("token");
    localStorage.removeItem("user");
    navigate("/login");
  };

  const active = (path) => location.pathname === path;
  const isAdmin = user?.role === "admin";

  return (
    <nav
      style={{
        background: "var(--bg)",
        borderBottom: "0.5px solid var(--border)",
        padding: "0 2.5rem",
        height: 54,
        display: "flex",
        alignItems: "center",
        justifyContent: "space-between",
        position: "sticky",
        top: 0,
        zIndex: 100,
      }}
    >
      <Link
        to="/"
        style={{
          fontSize: 13,
          fontWeight: 500,
          letterSpacing: ".14em",
          textTransform: "uppercase",
          color: "var(--text)",
        }}
      >
        dadqeds<span style={{ color: "var(--accent)" }}>Shop</span>
      </Link>

      <div style={{ display: "flex", gap: "2.5rem" }}>
        <Link
          to="/"
          style={{
            fontSize: 11,
            letterSpacing: ".1em",
            textTransform: "uppercase",
            color: active("/") ? "var(--text)" : "var(--text-muted)",
            fontWeight: active("/") ? 500 : 400,
          }}
        >
          Каталог
        </Link>
        <Link
          to="/orders"
          style={{
            fontSize: 11,
            letterSpacing: ".1em",
            textTransform: "uppercase",
            color: active("/orders") ? "var(--text)" : "var(--text-muted)",
            fontWeight: active("/orders") ? 500 : 400,
          }}
        >
          Заказы
        </Link>
        <Link
          to="/profile"
          style={{
            fontSize: 11, letterSpacing: ".1em", textTransform: "uppercase",
            color: active("/profile") ? "var(--text)" : "var(--text-muted)",
            fontWeight: active("/profile") ? 500 : 400,
          }}
        >
          Профиль
        </Link>
        <Link
          to="/cart"
          style={{
            fontSize: 11, letterSpacing: ".1em", textTransform: "uppercase",
            color: active("/cart") ? "var(--text)" : "var(--text-muted)",
            fontWeight: active("/cart") ? 500 : 400,
            position: "relative",
          }}
        >
          Корзина
          {cartCount > 0 && (
            <span style={{
              position: "absolute", top: -6, right: -10,
              background: "var(--accent)", color: "var(--bg)",
              fontSize: 8, fontWeight: 600, letterSpacing: 0,
              width: 14, height: 14, borderRadius: "50%",
              display: "flex", alignItems: "center", justifyContent: "center",
            }}>{cartCount}</span>
          )}
        </Link>
        {isAdmin && (
          <Link
            to="/admin"
            style={{
              fontSize: 11,
              letterSpacing: ".1em",
              textTransform: "uppercase",
              color: active("/admin") ? "var(--accent)" : "var(--text-muted)",
              fontWeight: active("/admin") ? 500 : 400,
            }}
          >
            Админка
          </Link>
        )}
      </div>

      <div style={{ display: "flex", gap: "1.25rem", alignItems: "center" }}>
        {user && (
          <span
            style={{
              fontSize: 11,
              letterSpacing: ".06em",
              color: "var(--text-muted)",
              textTransform: "uppercase",
            }}
          >
            Баланс:{" "}
            <span style={{ color: "var(--accent)", fontWeight: 500 }}>
              {Number(user.balance || 0).toLocaleString("ru-RU")} ₽
            </span>
          </span>
        )}
        <button
          onClick={toggleTheme}
          style={{
            background: "none",
            border: "none",
            fontSize: 16,
            color: "var(--text-muted)",
            padding: "4px",
          }}
        >
          {theme === "dark" ? "☀" : "☽"}
        </button>
        {user ? (
          <button
            onClick={logout}
            style={{
              background: "none",
              border: "none",
              fontSize: 11,
              letterSpacing: ".1em",
              textTransform: "uppercase",
              color: "var(--text-muted)",
            }}
          >
            Выйти
          </button>
        ) : (
          <Link
            to="/login"
            style={{
              fontSize: 11,
              letterSpacing: ".1em",
              textTransform: "uppercase",
              color: "var(--text-muted)",
            }}
          >
            Войти
          </Link>
        )}
      </div>
    </nav>
  );
}

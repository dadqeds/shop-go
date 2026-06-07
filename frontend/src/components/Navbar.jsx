import { useEffect, useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";

export default function Navbar({ theme, toggleTheme }) {
  const location = useLocation();
  const navigate = useNavigate();
  const [user, setUser] = useState(() =>
    JSON.parse(localStorage.getItem("user") || "null"),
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
  }, [location.pathname]);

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

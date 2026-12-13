import { useEffect, useState } from "react";
import { Link, NavLink, useLocation, useNavigate } from "react-router-dom";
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

  const links = [
    ['/', 'Каталог'], ['/orders', 'Заказы'], ['/profile', 'Профиль'], ['/cart', 'Корзина'],
  ];
  if (user?.role === 'admin') links.push(['/admin', 'Админка']);

  return (
    <header className="store-header">
      <div className="store-shell store-header__inner">
        <Link to="/" className="store-brand">dadqedsShop</Link>
        <nav className="store-nav" aria-label="Навигация по магазину">
          {links.map(([path, label]) => (
            <NavLink key={path} to={path} end>
              {label}
              {path === '/cart' && cartCount > 0 && <span className="store-nav__count">{cartCount}</span>}
            </NavLink>
          ))}
        </nav>
        <div className="store-header__actions">
          <button type="button" className="store-header__mode" onClick={toggleTheme} aria-label={theme === 'dark' ? 'Светлая тема' : 'Тёмная тема'}>
            {theme === 'dark' ? '☀' : '◐'}
          </button>
          {user ? <button type="button" onClick={logout}>Выйти</button> : <Link to="/login">Войти</Link>}
        </div>
      </div>
    </header>
  );
}

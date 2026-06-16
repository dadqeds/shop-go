import { useState, useEffect } from 'react'
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import Navbar from './components/Navbar'
import Login from './pages/Login'
import Catalog from './pages/Catalog'
import Product from './pages/Product'
import Orders from './pages/Orders'
import Admin from './pages/Admin'
import Profile from './pages/Profile'
import Cart from './pages/Cart'

function PrivateRoute({ children, adminOnly }) {
  const token = localStorage.getItem('token')
  const user = JSON.parse(localStorage.getItem('user') || 'null')
  if (!token) return <Navigate to="/login" />
  if (adminOnly && user?.role !== 'admin') return <Navigate to="/" />
  return children
}

export default function App() {
  const [theme, setTheme] = useState(() => localStorage.getItem('theme') || 'light')

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme)
    localStorage.setItem('theme', theme)
  }, [theme])

  const toggleTheme = () => setTheme(t => t === 'light' ? 'dark' : 'light')
  const token = localStorage.getItem('token')

  return (
    <BrowserRouter>
      {token && <Navbar theme={theme} toggleTheme={toggleTheme} />}
      <Routes>
        <Route path="/login" element={token ? <Navigate to="/" /> : <Login />} />
        <Route path="/" element={<PrivateRoute><Catalog /></PrivateRoute>} />
        <Route path="/product/:id" element={<PrivateRoute><Product /></PrivateRoute>} />
        <Route path="/orders" element={<PrivateRoute><Orders /></PrivateRoute>} />
        <Route path="/admin" element={<PrivateRoute adminOnly><Admin /></PrivateRoute>} />
        <Route path="/profile" element={<PrivateRoute><Profile /></PrivateRoute>} />
        <Route path="/cart" element={<PrivateRoute><Cart /></PrivateRoute>} />
        <Route path="*" element={<Navigate to="/" />} />
      </Routes>
    </BrowserRouter>
  )
}

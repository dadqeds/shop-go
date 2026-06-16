import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { authAPI } from '../api'

export default function Login() {
  const [mode, setMode] = useState('login')
  const [form, setForm] = useState({ email: '', password: '', name: '' })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const navigate = useNavigate()

  const handle = (e) => setForm({ ...form, [e.target.name]: e.target.value })

  const submit = async () => {
    setError('')
    setLoading(true)
    try {
      if (mode === 'login') {
        const res = await authAPI.login({ email: form.email, password: form.password })
        localStorage.setItem('token', res.data.access_token)
        localStorage.setItem('refresh_token', res.data.refresh_token)
        const payload = JSON.parse(atob(res.data.access_token.split('.')[1]))
        const meRes = await fetch('/api/me', {
          headers: { Authorization: `Bearer ${res.data.access_token}` }
        })
        if (meRes.ok) {
          const user = await meRes.json()
          localStorage.setItem('user', JSON.stringify(user))
        } else {
          localStorage.setItem('user', JSON.stringify({ role: payload.role, balance: 0 }))
        }
        navigate('/')
      } else {
        await authAPI.register({ email: form.email, password: form.password, name: form.name })
        setMode('login')
        setError('Аккаунт создан — войдите')
      }
    } catch (e) {
      setError(e.response?.data?.error || 'Ошибка')
    } finally {
      setLoading(false)
    }
  }

  const inputStyle = {
    width: '100%', padding: '10px 0',
    background: 'none', border: 'none',
    borderBottom: '0.5px solid var(--border)',
    fontSize: 13, letterSpacing: '.04em',
    color: 'var(--text)',
    outline: 'none',
    transition: 'border-color .15s',
  }

  const labelStyle = {
    fontSize: 10, letterSpacing: '.12em',
    textTransform: 'uppercase', color: 'var(--text-muted)',
    display: 'block', marginBottom: 6,
  }

  return (
    <div style={{
      minHeight: '100vh', display: 'flex',
      alignItems: 'center', justifyContent: 'center',
      background: 'var(--bg)',
    }}>
      <div style={{ width: 320 }}>
        <div style={{
          fontSize: 13, fontWeight: 500, letterSpacing: '.14em',
          textTransform: 'uppercase', marginBottom: '3rem', textAlign: 'center',
        }}>
          dadqeds<span style={{ color: 'var(--accent)' }}>Shop</span>
        </div>

        <div style={{ display: 'flex', gap: '2rem', marginBottom: '2.5rem' }}>
          {['login', 'register'].map(m => (
            <button key={m} onClick={() => setMode(m)} style={{
              background: 'none', border: 'none', padding: 0,
              fontSize: 11, letterSpacing: '.1em', textTransform: 'uppercase',
              color: mode === m ? 'var(--text)' : 'var(--text-muted)',
              fontWeight: mode === m ? 500 : 400,
              borderBottom: mode === m ? '1px solid var(--text)' : '1px solid transparent',
              paddingBottom: 4,
            }}>
              {m === 'login' ? 'Войти' : 'Регистрация'}
            </button>
          ))}
        </div>

        <div style={{ display: 'flex', flexDirection: 'column', gap: '1.5rem', marginBottom: '2rem' }}>
          {mode === 'register' && (
            <div>
              <label style={labelStyle}>Имя</label>
              <input name="name" value={form.name} onChange={handle}
                placeholder="Иван" style={inputStyle} />
            </div>
          )}
          <div>
            <label style={labelStyle}>Email</label>
            <input name="email" type="email" value={form.email} onChange={handle}
              placeholder="you@email.com" style={inputStyle} />
          </div>
          <div>
            <label style={labelStyle}>Пароль</label>
            <input name="password" type="password" value={form.password} onChange={handle}
              placeholder="••••••••" style={inputStyle}
              onKeyDown={e => e.key === 'Enter' && submit()} />
          </div>
        </div>

        {error && (
          <div style={{ fontSize: 11, letterSpacing: '.06em', color: 'var(--accent)', marginBottom: '1rem' }}>
            {error}
          </div>
        )}

        <button onClick={submit} disabled={loading} style={{
          width: '100%', background: 'var(--text)', color: 'var(--bg)',
          border: 'none', padding: '13px 0',
          fontSize: 10, fontWeight: 500, letterSpacing: '.16em', textTransform: 'uppercase',
          opacity: loading ? .6 : 1,
          transition: 'background .15s',
        }}>
          {loading ? '...' : mode === 'login' ? 'Войти' : 'Создать аккаунт'}
        </button>
      </div>
    </div>
  )
}

import { useState } from 'react'
import { userAPI } from '../api'

export default function Profile() {
  const [user, setUser] = useState(() => JSON.parse(localStorage.getItem('user') || 'null'))
  const [name, setName] = useState(user?.name || '')
  const [passForm, setPassForm] = useState({ current: '', next: '', confirm: '' })
  const [msg, setMsg] = useState({ text: '', error: false })

  const flash = (text, error = false) => {
    setMsg({ text, error })
    setTimeout(() => setMsg({ text: '', error: false }), 3000)
  }

  const saveName = async () => {
    if (!name.trim()) return flash('Введите имя', true)
    try {
      await userAPI.updateMe({ name })
      const updated = { ...user, name }
      localStorage.setItem('user', JSON.stringify(updated))
      setUser(updated)
      flash('Имя обновлено')
    } catch (e) {
      flash(e.response?.data?.error || 'Ошибка', true)
    }
  }

  const savePassword = async () => {
    if (passForm.next.length < 6) return flash('Минимум 6 символов', true)
    if (passForm.next !== passForm.confirm) return flash('Пароли не совпадают', true)
    try {
      await userAPI.updateMe({ current_password: passForm.current, new_password: passForm.next })
      setPassForm({ current: '', next: '', confirm: '' })
      flash('Пароль изменён')
    } catch (e) {
      flash(e.response?.data?.error || 'Ошибка', true)
    }
  }

  const labelStyle = {
    fontSize: 9, letterSpacing: '.12em', textTransform: 'uppercase',
    color: 'var(--text-muted)', display: 'block', marginBottom: 6,
  }
  const inputStyle = {
    width: '100%', padding: '10px 0',
    background: 'none', border: 'none',
    borderBottom: '0.5px solid var(--border)',
    fontSize: 13, color: 'var(--text)', outline: 'none',
  }
  const btnStyle = {
    background: 'var(--text)', color: 'var(--bg)', border: 'none',
    padding: '11px 24px', fontSize: 9, fontWeight: 500,
    letterSpacing: '.14em', textTransform: 'uppercase', cursor: 'pointer',
    marginTop: '1rem',
  }

  return (
    <div style={{ maxWidth: 440, margin: '0 auto', padding: '3rem 2.5rem 4rem' }}>
      <div style={{ fontSize: 11, letterSpacing: '.14em', textTransform: 'uppercase', color: 'var(--text-muted)', marginBottom: '3rem' }}>
        Профиль
      </div>

      {msg.text && (
        <div style={{
          fontSize: 10, letterSpacing: '.08em', textTransform: 'uppercase',
          color: msg.error ? '#E24B4A' : 'var(--accent)', marginBottom: '1.5rem',
        }}>
          {msg.text}
        </div>
      )}

      {/* Info */}
      <div style={{ marginBottom: '2.5rem', borderTop: '0.5px solid var(--border)' }}>
        {[
          ['Email', user?.email],
          ['Роль', user?.role === 'admin' ? 'Администратор' : 'Клиент'],
          ['Баланс', `${Number(user?.balance || 0).toLocaleString('ru-RU')} ₽`],
        ].map(([label, value]) => (
          <div key={label} style={{
            display: 'flex', justifyContent: 'space-between', alignItems: 'baseline',
            padding: '12px 0', borderBottom: '0.5px solid var(--border)',
          }}>
            <span style={{ fontSize: 9, letterSpacing: '.12em', textTransform: 'uppercase', color: 'var(--text-muted)' }}>{label}</span>
            <span style={{ fontSize: 12, color: 'var(--text)' }}>{value}</span>
          </div>
        ))}
      </div>

      {/* Edit name */}
      <div style={{ marginBottom: '3rem' }}>
        <div style={{ fontSize: 10, letterSpacing: '.12em', textTransform: 'uppercase', color: 'var(--text)', marginBottom: '1.25rem' }}>
          Изменить имя
        </div>
        <label style={labelStyle}>Новое имя</label>
        <input value={name} onChange={e => setName(e.target.value)} style={inputStyle} />
        <button onClick={saveName} style={btnStyle}>Сохранить</button>
      </div>

      {/* Change password */}
      <div>
        <div style={{ fontSize: 10, letterSpacing: '.12em', textTransform: 'uppercase', color: 'var(--text)', marginBottom: '1.25rem' }}>
          Изменить пароль
        </div>
        <div style={{ display: 'flex', flexDirection: 'column', gap: '1.25rem' }}>
          {[
            ['Текущий пароль', 'current'],
            ['Новый пароль', 'next'],
            ['Повторите новый', 'confirm'],
          ].map(([label, field]) => (
            <div key={field}>
              <label style={labelStyle}>{label}</label>
              <input
                type="password"
                value={passForm[field]}
                onChange={e => setPassForm(f => ({ ...f, [field]: e.target.value }))}
                style={inputStyle}
              />
            </div>
          ))}
        </div>
        <button onClick={savePassword} style={btnStyle}>Изменить пароль</button>
      </div>
    </div>
  )
}

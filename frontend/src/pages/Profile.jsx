import { useEffect, useState } from 'react'
import { userAPI } from '../api'

const EMPTY_PASSWORD = { current: '', next: '', confirm: '' }

export default function Profile() {
  const [user, setUser] = useState(null)
  const [name, setName] = useState('')
  const [password, setPassword] = useState(EMPTY_PASSWORD)
  const [saving, setSaving] = useState('')
  const [feedback, setFeedback] = useState(null)
  const [loadError, setLoadError] = useState('')
  const [retry, setRetry] = useState(0)

  useEffect(() => {
    let current = true
    setLoadError('')
    userAPI.me().then(({ data }) => {
      if (!current) return
      setUser(data)
      setName(data.name || '')
    }).catch(() => {
      if (current) setLoadError('Не удалось загрузить профиль')
    })
    return () => { current = false }
  }, [retry])

  const saveName = async event => {
    event.preventDefault()
    const value = name.trim()
    if (!value) { setFeedback({ section: 'name', error: true, text: 'Введите имя' }); return }
    setSaving('name')
    setFeedback(null)
    try {
      await userAPI.updateMe({ name: value })
      const updated = { ...user, name: value }
      localStorage.setItem('user', JSON.stringify(updated))
      setUser(updated)
      setName(value)
      setFeedback({ section: 'name', text: 'Имя обновлено' })
    } catch (error) {
      setFeedback({ section: 'name', error: true, text: error.response?.data?.error || 'Не удалось сохранить имя' })
    } finally { setSaving('') }
  }

  const savePassword = async event => {
    event.preventDefault()
    if (password.next !== password.confirm) { setFeedback({ section: 'password', error: true, text: 'Пароли не совпадают' }); return }
    setSaving('password')
    setFeedback(null)
    try {
      await userAPI.updateMe({ current_password: password.current, new_password: password.next })
      setPassword(EMPTY_PASSWORD)
      setFeedback({ section: 'password', text: 'Пароль изменён' })
    } catch (error) {
      setFeedback({ section: 'password', error: true, text: error.response?.data?.error || 'Не удалось изменить пароль' })
    } finally { setSaving('') }
  }

  const formFeedback = section => feedback?.section === section && <p className="shop-feedback" role={feedback.error ? 'alert' : 'status'}>{feedback.text}</p>

  return (
    <main className="store-shell shop-account shop-profile">
      <h1 className="shop-account__title">Профиль</h1>
      {loadError ? (
        <div className="shop-panel shop-account__empty" role="alert"><p>{loadError}</p><button className="store-button" type="button" onClick={() => setRetry(value => value + 1)}>Попробовать снова</button></div>
      ) : !user ? <p className="catalog-message" role="status">Загрузка профиля…</p> : (
        <div className="shop-profile__grid">
          <section className="shop-panel shop-profile__summary" aria-labelledby="profile-details">
            <h2 id="profile-details">Личные данные</h2>
            <dl>
              <div><dt>Почта</dt><dd>{user.email}</dd></div>
              <div><dt>Роль</dt><dd>{user.role === 'admin' ? 'Администратор' : 'Клиент'}</dd></div>
            </dl>
            <form className="shop-form" onSubmit={saveName}>
              <label>Имя<input value={name} onChange={event => setName(event.target.value)} autoComplete="name" required /></label>
              <button className="store-button" type="submit" disabled={!!saving}>{saving === 'name' ? 'Сохраняем…' : 'Сохранить имя'}</button>
              {formFeedback('name')}
            </form>
          </section>
          <section className="shop-panel" aria-labelledby="profile-password">
            <h2 id="profile-password">Сменить пароль</h2>
            <form className="shop-form" onSubmit={savePassword}>
              {[
                ['Текущий пароль', 'current', 'current-password'],
                ['Новый пароль', 'next', 'new-password'],
                ['Повторите новый пароль', 'confirm', 'new-password'],
              ].map(([label, field, autocomplete]) => (
                <label key={field}>{label}<input type="password" value={password[field]} onChange={event => setPassword(value => ({ ...value, [field]: event.target.value }))} autoComplete={autocomplete} minLength={field === 'current' ? undefined : 6} required /></label>
              ))}
              <button className="store-button" type="submit" disabled={!!saving}>{saving === 'password' ? 'Сохраняем…' : 'Сменить пароль'}</button>
              {formFeedback('password')}
            </form>
          </section>
        </div>
      )}
    </main>
  )
}

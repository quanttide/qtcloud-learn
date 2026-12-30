import { useState, type FormEvent } from 'react'
import { AuthError, login } from './auth'

/** 登录表单：量潮学习云账号（身份云）登录；登录成功后由父组件刷新登录态。 */
export function LoginForm({ reason, onLoggedIn }: { reason?: string; onLoggedIn: () => void }) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    if (username.trim() === '' || password === '') {
      setError('请填写账号与密码')
      return
    }
    setBusy(true)
    setError('')
    try {
      await login(username.trim(), password)
      onLoggedIn()
    } catch (err: unknown) {
      setError(err instanceof AuthError || err instanceof Error ? err.message : '登录失败')
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="heroCard">
      <p className="eyebrow">量潮学习云 · 登录</p>
      <h2>登录学习云</h2>
      {reason && <p className="sub">{reason}</p>}
      <p className="identityHint">未登录时只能浏览公开的班级与作品。</p>
      <form className="loginForm" onSubmit={submit}>
        <label>
          <span>账号</span>
          <input
            aria-label="账号"
            name="username"
            autoComplete="username"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
          />
        </label>
        <label>
          <span>密码</span>
          <input
            aria-label="密码"
            name="password"
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </label>
        {error !== '' && (
          <p className="errorText" role="alert">
            {error}
          </p>
        )}
        <button type="submit" className="go" disabled={busy}>
          {busy ? '登录中…' : '登录'}
        </button>
      </form>
    </section>
  )
}

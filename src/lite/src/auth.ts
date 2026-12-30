/**
 * Lite 登录态：身份云 password grant 换 access token，token 存在本机，
 * 之后所有班级成员请求都带 Bearer token。退出即清除本机 token。
 */

const TOKEN_KEY = 'qtcloud-learn.lite.token'
const NAME_KEY = 'qtcloud-learn.lite.username'

/** 身份云基址：默认走线上网关，可用 VITE_QTCLOUD_AUTH_API_BASE_URL 覆盖 */
export function authApiBase(): string {
  const fromEnv = import.meta.env.VITE_QTCLOUD_AUTH_API_BASE_URL as string | undefined
  const base = fromEnv && fromEnv.trim() ? fromEnv.trim() : 'https://api.quanttide.com/qtcloud-auth'
  return base.replace(/\/+$/, '')
}

export function getToken(): string {
  try {
    return window.localStorage.getItem(TOKEN_KEY) ?? ''
  } catch {
    return ''
  }
}

export function getUsername(): string {
  try {
    return window.localStorage.getItem(NAME_KEY) ?? ''
  } catch {
    return ''
  }
}

export function setSession(token: string, username = ''): void {
  try {
    window.localStorage.setItem(TOKEN_KEY, token)
    if (username) window.localStorage.setItem(NAME_KEY, username)
  } catch {
    // 隐私模式下 localStorage 不可用，页面状态仍可继续使用。
  }
}

export function clearSession(): void {
  try {
    window.localStorage.removeItem(TOKEN_KEY)
    window.localStorage.removeItem(NAME_KEY)
  } catch {
    // 同上。
  }
}

export class AuthError extends Error {
  status: number
  constructor(message: string, status = 0) {
    super(message)
    this.status = status
  }
}

/** 账号密码登录：POST {auth}/oauth/token（grant_type=password）。 */
export async function login(username: string, password: string): Promise<string> {
  const body = new URLSearchParams({
    grant_type: 'password',
    username,
    password,
  })
  let resp: Response
  try {
    resp = await fetch(`${authApiBase()}/oauth/token`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
      body,
    })
  } catch {
    throw new AuthError('登录服务连接失败，请稍后重试')
  }
  if (resp.status >= 502 && resp.status <= 504) {
    throw new AuthError('认证服务正在唤醒（首次访问可能约 1 分钟），请稍后重试', resp.status)
  }
  if (!resp.ok) {
    let message = `登录失败（HTTP ${resp.status}）`
    try {
      const data = (await resp.json()) as Record<string, unknown>
      const detail = data.error_description ?? data.error
      if (typeof detail === 'string' && detail !== '') message = detail
    } catch {
      // 非 JSON 响应保留状态码文案。
    }
    throw new AuthError(message, resp.status)
  }
  const data = (await resp.json()) as { access_token?: string }
  if (!data.access_token) throw new AuthError('登录失败：认证服务未返回 token')
  setSession(data.access_token, username)
  return data.access_token
}

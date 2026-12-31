import '@testing-library/jest-dom/vitest'
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App'

const learners = [
  { id: 'lea-1', name: '陈川', badge: '2 件作品', bio: '课堂作品示例' },
  { id: 'learner-01', name: '李婕菡', slug: 'lijiehan', badge: '8 件作品', bio: 'AI 编程班学员' },
  { id: 'learner-02', name: '王五', slug: 'wangwu', badge: '', bio: '' },
]

const classes = [
  { id: 'ai-programming-1', name: 'AI编程班', start: '11 月 23 日' },
  { id: 'ai-creative-1', name: 'AI创意班', start: '11 月 25 日' },
]

const artifacts = [
  {
    id: 'a1',
    learner_id: 'learner-01',
    learner_slug: 'lijiehan',
    learner_name: '李婕菡',
    class_id: 'ai-programming-1',
    class_name: 'AI编程班',
    title: '连连看 ONET',
    note: '浏览器小游戏',
    state: '已完成',
    url: 'https://example.com/a1',
    slug: 'lianliankan-onet',
  },
  {
    id: 'a2',
    learner_id: 'learner-02',
    learner_slug: 'wangwu',
    learner_name: '王五',
    class_id: 'ai-programming-1',
    class_name: 'AI编程班',
    title: '四格漫画',
    note: '展示而非告知',
    state: '进行中',
    url: 'https://example.com/a2',
    slug: 'show-not-tell',
  },
]

const assignments = [
  { id: 'asn-1', class_id: 'ai-programming-1', title: '第一次作业', status: 'published' },
  { id: 'asn-2', class_id: 'ai-programming-1', title: '第二次作业', status: 'published' },
]

const submissions: Array<Record<string, unknown>> = []

function mockFetch(opts: { tokenValid?: boolean } = {}) {
  const tokenValid = opts.tokenValid ?? true
  return vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input), 'https://lite.learn.cloud.quanttide.com')
    const path = url.pathname
    const method = init?.method ?? 'GET'
    const headers = (init?.headers ?? {}) as Record<string, string>
    const authed = (headers.Authorization ?? '').startsWith('Bearer ')
    const json = (body: unknown, status = 200) =>
      ({ ok: status < 400, status, json: async () => body }) as Response

    if (method === 'POST' && path.endsWith('/oauth/token')) return json({ access_token: 'tok-1' })
    if (path.endsWith('/learners')) return json(learners)
    if (path.endsWith('/classes')) return json(classes)
    if (path.endsWith('/portfolios') || path.endsWith('/artifacts')) return json(artifacts)

    // 以下为登录后接口；匿名请求按 401 处理。
    if (path.endsWith('/enrollments')) {
      if (!authed) return json({ error: { code: 'authorization_required' } }, 401)
      if (!tokenValid) return json({ error: { code: 'authorization_required' } }, 401)
      return json({
        enrollments: [
          { id: 'ai-programming-1:learner-01', class_id: 'ai-programming-1', learner_id: 'learner-01', username: 'lijiehan' },
        ],
      })
    }
    if (path.endsWith('/classes/ai-programming-1/assignments')) {
      if (!authed) return json({ error: { code: 'authorization_required' } }, 401)
      return json(assignments)
    }
    if (path.endsWith('/me/submissions')) {
      if (!authed) return json({ error: { code: 'authorization_required' } }, 401)
      return json(submissions)
    }
    if (path.endsWith('/classes/ai-programming-1/shared')) {
      if (!authed) return json({ error: { code: 'authorization_required' } }, 401)
      return json({
        class_id: 'ai-programming-1',
        artifacts,
        learners: learners.map((l) => ({ id: l.id, name: l.name, badge: l.badge, bio: l.bio, ...(l.slug ? { slug: l.slug } : {}) })),
        progress: [
          {
            assignment_id: 'asn-1',
            title: '第一次作业',
            submitted_count: 1,
            roster_count: 2,
            submitted: [{ learner_id: 'learner-02', name: '王五' }],
          },
          {
            assignment_id: 'asn-2',
            title: '第二次作业',
            submitted_count: 0,
            roster_count: 2,
            submitted: [],
          },
        ],
      })
    }
    if (method === 'POST' && /\/assignments\/[^/]+\/submissions$/.test(path)) {
      if (!authed) return json({ error: { code: 'authorization_required' } }, 401)
      const body = JSON.parse(String(init?.body ?? '{}')) as { url?: string; note?: string }
      const id = path.split('/').slice(-2)[0]
      const row = {
        id: `sub-${submissions.length + 1}`,
        assignment_id: id,
        class_id: 'ai-programming-1',
        learner_id: 'learner-01',
        url: body.url,
        note: body.note,
        submitted_at: '2026-12-30T10:00:00Z',
        source: 'self',
      }
      submissions.push(row)
      return json(row, 201)
    }
    return json({}, 404)
  })
}

function setPath(path: string, search = '') {
  window.history.pushState({}, '', path + search)
}

describe('学习云 Lite 导航与作业入口', () => {
  beforeEach(() => {
    submissions.length = 0
    vi.stubGlobal('fetch', mockFetch())
    window.localStorage.clear()
    setPath('/')
  })

  afterEach(() => cleanup())

  it('默认入口是作业：未登录给登录表单，三 Tab 顺序为 班级 / 作业 / 我的', async () => {
    render(<App />)

    expect(await screen.findByRole('heading', { level: 2, name: '登录学习云' })).toBeInTheDocument()
    expect(screen.getByText('未登录时只能浏览公开的班级与作品。')).toBeInTheDocument()

    const nav = screen.getByRole('navigation', { name: '主导航' })
    const links = within(nav).getAllByRole('link')
    expect(links.map((link) => link.textContent)).toEqual(['👥班级', '📝作业', '👤我的'])
    expect(within(nav).getByRole('link', { name: /作业/ })).toHaveAttribute('aria-current', 'page')
    expect(within(nav).getByRole('link', { name: /班级/ })).toHaveAttribute('href', '/classes/')
    expect(within(nav).getByRole('link', { name: /我的/ })).toHaveAttribute('href', '/me/')
  })

  it('班级 Tab 展示公开班级与公开作品清单，作品不再单独占 Tab', async () => {
    setPath('/classes')
    render(<App />)

    expect(await screen.findByRole('heading', { level: 2, name: '选择班级看作品' })).toBeInTheDocument()
    const programming = screen.getByRole('link', { name: /AI编程班/ })
    expect(programming).toHaveAttribute('href', '/classes/ai-programming-1/')
    expect(within(programming).getByText('2 件作品')).toBeInTheDocument()

    expect(await screen.findByText('连连看 ONET')).toBeInTheDocument()
    expect(screen.getByText('四格漫画')).toBeInTheDocument()
    expect(screen.queryByRole('navigation', { name: '主导航' })?.textContent).not.toContain('作品')

    const classGroup = screen.getByRole('group', { name: '按班级筛选' })
    fireEvent.click(within(classGroup).getByRole('button', { name: 'AI创意班' }))
    expect(await screen.findByText('没有符合筛选的作品')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '清除筛选' }))
    expect(await screen.findByText('四格漫画')).toBeInTheDocument()
  })

  it('作品卡进入站内作品档案路由', async () => {
    setPath('/classes')
    render(<App />)
    const card = await screen.findByText('连连看 ONET')
    const article = card.closest('article')!
    expect(within(article).getByRole('link', { name: '查看作品 →' })).toHaveAttribute(
      'href',
      '/learners/lijiehan/portfolios/lianliankan-onet/',
    )
  })

  it('匿名进班级压入页：只看到公开作品，没有本班共享资源', async () => {
    setPath('/classes/ai-programming-1/')
    render(<App />)

    expect(await screen.findByRole('heading', { level: 1, name: 'AI编程班' })).toBeInTheDocument()
    expect(screen.getByText('连连看 ONET')).toBeInTheDocument()
    expect(screen.queryByRole('region', { name: '班级进度' })).not.toBeInTheDocument()
    expect(screen.queryByRole('region', { name: '本班学员' })).not.toBeInTheDocument()
    expect(screen.queryByRole('navigation', { name: '主导航' })).not.toBeInTheDocument()
  })

  it('登录后在作业页看到本人作业、已交/未交、班级进度，并可提交与再次提交', async () => {
    const fetchMock = mockFetch()
    vi.stubGlobal('fetch', fetchMock)
    setPath('/')
    render(<App />)

    fireEvent.change(await screen.findByLabelText('账号'), { target: { value: 'lijiehan' } })
    fireEvent.change(screen.getByLabelText('密码'), { target: { value: 'secret' } })
    fireEvent.click(screen.getByRole('button', { name: '登录' }))

    expect(await screen.findByRole('heading', { level: 2, name: '我的作业' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 3, name: 'AI编程班' })).toBeInTheDocument()
    const first = screen.getByRole('article', { name: '第一次作业' })
    expect(within(first).getByText('未提交')).toBeInTheDocument()
    expect(within(first).getByText('班级进度：已交 1 / 名单 2')).toBeInTheDocument()
    expect(within(first).getByText('已交学员：王五')).toBeInTheDocument()
    expect(within(screen.getByRole('article', { name: '第二次作业' })).getByText('未提交')).toBeInTheDocument()

    fireEvent.change(screen.getByLabelText('第一次作业 提交链接'), { target: { value: 'https://example.com/my-work' } })
    fireEvent.change(screen.getByLabelText('第一次作业 备注'), { target: { value: '第一版' } })
    fireEvent.click(within(first).getByRole('button', { name: '提交作业' }))

    expect(await screen.findByText('已提交：第一次作业')).toBeInTheDocument()
    const after = await screen.findByRole('article', { name: '第一次作业' })
    expect(within(after).getByText('已提交')).toBeInTheDocument()
    expect(within(after).getByText(/最近一次提交：https:\/\/example.com\/my-work/)).toBeInTheDocument()
    expect(within(after).getByRole('button', { name: '再次提交' })).toBeInTheDocument()

    const post = fetchMock.mock.calls.find(([input, init]) => {
      const p = new URL(String(input), 'https://x').pathname
      return (init?.method ?? 'GET') === 'POST' && p.endsWith('/assignments/asn-1/submissions')
    })
    expect(post).toBeTruthy()
    const body = JSON.parse(String(post?.[1]?.body)) as Record<string, unknown>
    expect(body).toEqual({ url: 'https://example.com/my-work', note: '第一版' })
    expect(body).not.toHaveProperty('learner_id')
    const headers = (post?.[1]?.headers ?? {}) as Record<string, string>
    expect(headers.Authorization).toBe('Bearer tok-1')
  })

  it('登录后没有本班学籍：作业页给提示，不给填报入口', async () => {
    const base = mockFetch()
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = new URL(String(input), 'https://lite.learn.cloud.quanttide.com')
        if (url.pathname.endsWith('/enrollments')) {
          return { ok: true, status: 200, json: async () => ({ enrollments: [] }) } as Response
        }
        return base(input, init)
      }),
    )
    window.localStorage.setItem('qtcloud-learn.lite.token', 'tok-1')
    setPath('/')
    render(<App />)

    expect(await screen.findByText(/当前账号还没有本班学籍/)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '提交作业' })).not.toBeInTheDocument()
  })

  it('登录失效（401）时清掉登录态并回到登录表单', async () => {
    vi.stubGlobal('fetch', mockFetch({ tokenValid: false }))
    window.localStorage.setItem('qtcloud-learn.lite.token', 'expired')
    setPath('/')
    render(<App />)

    expect(await screen.findByRole('heading', { level: 2, name: '登录学习云' })).toBeInTheDocument()
    await waitFor(() => expect(window.localStorage.getItem('qtcloud-learn.lite.token')).toBeNull())
  })

  it('登录后班级页显示本班共享资源：学员、班级进度、本班作品', async () => {
    window.localStorage.setItem('qtcloud-learn.lite.token', 'tok-1')
    setPath('/classes/ai-programming-1/')
    render(<App />)

    expect(await screen.findByRole('region', { name: '本班学员' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: '班级进度' })).toBeInTheDocument()
    expect(within(screen.getByRole('region', { name: '班级进度' })).getByText(/第一次作业/)).toBeInTheDocument()
    expect(screen.getByText(/已交 1 \/ 名单 2/)).toBeInTheDocument()
    expect(within(screen.getByRole('region', { name: '本班作品' })).getByText('四格漫画')).toBeInTheDocument()
    // 同班内容只有查看入口，没有编辑按钮
    expect(screen.queryByRole('button', { name: /编辑|删除|修改/ })).not.toBeInTheDocument()
  })

  it('我的 Tab 未登录给登录表单；登录后展示本人班级、本人提交记录与本人作品', async () => {
    setPath('/me')
    render(<App />)
    expect(await screen.findByRole('heading', { level: 2, name: '登录学习云' })).toBeInTheDocument()
    cleanup()

    window.localStorage.setItem('qtcloud-learn.lite.token', 'tok-1')
    window.localStorage.setItem('qtcloud-learn.lite.username', 'lijiehan')
    vi.stubGlobal('fetch', mockFetch())
    submissions.push({
      id: 'sub-9',
      assignment_id: 'asn-1',
      class_id: 'ai-programming-1',
      learner_id: 'learner-01',
      url: 'https://example.com/old',
      note: '旧提交',
      submitted_at: '2026-12-29T09:00:00Z',
      source: 'self',
    })
    render(<App />)

    expect(await screen.findByRole('heading', { level: 2, name: 'lijiehan' })).toBeInTheDocument()
    expect(screen.getByText('本人所在班级：AI编程班')).toBeInTheDocument()
    expect(within(screen.getByRole('region', { name: '本人提交记录' })).getByText(/第一次作业/)).toBeInTheDocument()
    expect(within(screen.getByRole('region', { name: '我的作品' })).getByText('连连看 ONET')).toBeInTheDocument()
    expect(screen.queryByText(/本机身份/)).not.toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: '退出登录' }))
    expect(await screen.findByRole('heading', { level: 2, name: '登录学习云' })).toBeInTheDocument()
    expect(window.localStorage.getItem('qtcloud-learn.lite.token')).toBeNull()
  })
})

describe('旧链接与兼容层退出', () => {
  beforeEach(() => {
    submissions.length = 0
    vi.stubGlobal('fetch', mockFetch())
    window.localStorage.clear()
  })

  afterEach(() => cleanup())

  it('旧 /works 链接把地址改写到班级页，作品清单只在班级页出现', async () => {
    setPath('/works/')
    render(<App />)
    expect(await screen.findByRole('heading', { level: 2, name: '选择班级看作品' })).toBeInTheDocument()
    expect(window.location.pathname).toBe('/classes/')
  })

  it('旧 ?learner= 档案入口退役：按现行路由落作业入口，不再有旧档案页', async () => {
    setPath('/', '?learner=learner-01')
    render(<App />)
    expect(await screen.findByRole('heading', { level: 2, name: '登录学习云' })).toBeInTheDocument()
    expect(screen.queryByText('学习者公开档案')).not.toBeInTheDocument()
  })

  it('学习者公开档案页的返回链接指向班级页', async () => {
    setPath('/learners/lijiehan/')
    render(<App />)
    const back = await screen.findByRole('link', { name: '← 班级' })
    expect(back).toHaveAttribute('href', '/classes/')
  })
})

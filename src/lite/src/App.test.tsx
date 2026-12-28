import '@testing-library/jest-dom/vitest'
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App'

const learners = [
  { id: 'lea-1', name: '陈川', badge: '2 件作品', bio: '课堂作品示例' },
  { id: 'learner-01', name: '李婕菡', slug: 'lijiehan', badge: '8 件作品', bio: 'AI 编程班学员' },
]

const classes = [
  { id: 'ai-programming-1', name: 'AI编程班', start: '11 月 23 日' },
  { id: 'ai-creative-1', name: 'AI创意班', start: '11 月 25 日' },
]

const artifacts = [
  {
    id: 'a1',
    learner_id: 'learner-01',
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
    learner_id: 'learner-01',
    class_id: 'ai-creative-1',
    class_name: 'AI创意班',
    title: '四格漫画',
    note: '展示而非告知',
    state: '进行中',
    url: 'https://example.com/a2',
    slug: 'show-not-tell',
  },
]

function mockFetch() {
  return vi.fn(async (input: RequestInfo | URL) => {
    const url = new URL(String(input), 'https://lite.learn.cloud.quanttide.com')
    let body: unknown
    if (url.pathname.endsWith('/learners/learner-01')) body = learners[1]
    else if (url.pathname.endsWith('/learners/lea-1')) body = learners[0]
    else if (url.pathname.endsWith('/learners')) body = learners
    else if (url.pathname.endsWith('/classes')) body = classes
    else if (url.pathname.endsWith('/artifacts')) body = artifacts
    else return { ok: false, status: 404, json: async () => ({}) } as Response
    return { ok: true, status: 200, json: async () => body } as Response
  })
}

function setPath(path: string, search = '') {
  window.history.pushState({}, '', path + search)
}

describe('学习云 Lite 作品集导航', () => {
  beforeEach(() => {
    vi.stubGlobal('fetch', mockFetch())
    window.localStorage.clear()
    setPath('/')
  })

  afterEach(() => cleanup())

  it('主入口是作品集清单，按班级分组并显示微信式三 Tab', async () => {
    render(<App />)

    expect(await screen.findByRole('heading', { level: 2, name: '学员作品清单' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 3, name: 'AI编程班' })).toBeInTheDocument()
    expect(screen.getByText('连连看 ONET')).toBeInTheDocument()
    expect(screen.getByText('四格漫画')).toBeInTheDocument()

    const nav = screen.getByRole('navigation', { name: '主导航' })
    expect(within(nav).getByRole('link', { name: /班级/ })).toHaveAttribute('href', '/classes/')
    expect(within(nav).getByRole('link', { name: /作品/ })).toHaveAttribute('aria-current', 'page')
    expect(within(nav).getByRole('link', { name: /我的/ })).toHaveAttribute('href', '/me/')
  })

  it('作品卡进入站内作品档案路由', async () => {
    render(<App />)
    const card = await screen.findByText('连连看 ONET')
    const article = card.closest('article')!
    expect(within(article).getByRole('link', { name: '查看作品 →' })).toHaveAttribute(
      'href',
      '/learners/lijiehan/portfolios/lianliankan-onet/',
    )
  })

  it('班级 Tab 展示班级列表和作品数，进入班级压入页', async () => {
    setPath('/classes')
    render(<App />)

    expect(await screen.findByRole('heading', { level: 2, name: '选择班级看作品' })).toBeInTheDocument()
    const programming = screen.getByRole('link', { name: /AI编程班/ })
    expect(programming).toHaveAttribute('href', '/classes/ai-programming-1/')
    expect(within(programming).getByText('1 件作品')).toBeInTheDocument()

    cleanup()
    setPath('/classes/ai-programming-1/')
    render(<App />)
    expect(await screen.findByRole('heading', { level: 1, name: 'AI编程班' })).toBeInTheDocument()
    expect(screen.getByText('连连看 ONET')).toBeInTheDocument()
    expect(screen.queryByRole('navigation', { name: '主导航' })).not.toBeInTheDocument()
  })

  it('我的 Tab 可选择本机学员身份并展示其作品', async () => {
    setPath('/me')
    render(<App />)

    expect(await screen.findByRole('heading', { level: 2, name: '李婕菡' })).toBeInTheDocument()
    expect(screen.getByText('我的作品（2）')).toBeInTheDocument()
    expect(window.localStorage.getItem('qtcloud-learn.lite.learnerId')).toBe('learner-01')

    fireEvent.change(screen.getByLabelText('本机身份'), { target: { value: 'lea-1' } })
    expect(await screen.findByRole('heading', { level: 2, name: '陈川' })).toBeInTheDocument()
    expect(window.localStorage.getItem('qtcloud-learn.lite.learnerId')).toBe('lea-1')
  })

  it('旧 ?learner= 链接仍打开学员档案并展示四区', async () => {
    setPath('/', '?learner=lea-1')
    render(<App learnerId="lea-1" />)

    expect(await screen.findByRole('heading', { level: 2, name: '陈川' })).toBeInTheDocument()
    for (const name of ['产出', '考核记录', '学习轨迹', '能力画像']) {
      expect(screen.getByRole('region', { name })).toBeInTheDocument()
    }
  })
})

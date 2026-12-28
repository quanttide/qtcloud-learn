import '@testing-library/jest-dom/vitest'
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App'
import { DeadOrMissingState } from './DeadOrMissingState'

const learners = [
  { id: 'learner-01', name: '李婕菡', slug: 'lijiehan', badge: '3 件作品', bio: '' },
  { id: 'lea-2', name: '陈川', slug: 'chenchuan', badge: '1 件作品', bio: '' },
]

const classes = [
  { id: 'ai-programming-1', name: 'AI编程班', start: '11 月 23 日' },
  { id: 'ai-creative-1', name: 'AI创意班', start: '11 月 25 日' },
  { id: 'empty-class', name: '空班', start: '' },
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
    content_kind: 'html',
    hosted_url: '/content/a1',
    link_status: 'alive',
  },
  {
    id: 'a2',
    learner_id: 'learner-01',
    learner_slug: 'lijiehan',
    learner_name: '李婕菡',
    class_id: 'ai-creative-1',
    class_name: 'AI创意班',
    title: '四格漫画',
    note: '展示而非告知',
    state: '已完成',
    url: 'https://example.com/a2',
    slug: 'show-not-tell',
    content_kind: 'image',
    hosted_url: 'https://cdn.example.com/comic.png',
    link_status: 'alive',
  },
  {
    id: 'a3',
    learner_id: 'lea-2',
    learner_slug: 'chenchuan',
    learner_name: '陈川',
    class_id: 'ai-creative-1',
    class_name: 'AI创意班',
    title: '失效作品',
    note: '原托管已失效示例',
    state: '已完成',
    url: 'https://example.com/a3',
    slug: 'dead-work',
    content_kind: 'html',
    link_status: 'dead',
  },
  {
    id: 'a4',
    learner_id: 'learner-01',
    learner_slug: 'lijiehan',
    learner_name: '李婕菡',
    class_id: 'ai-programming-1',
    class_name: 'AI编程班',
    title: '缺依赖作品',
    note: '文件不完整示例',
    state: '进行中',
    url: 'https://example.com/a4',
    slug: 'missing-dep',
    content_kind: 'html',
    link_status: 'unknown',
  },
]

function mockFetch() {
  return vi.fn(async (input: RequestInfo | URL) => {
    const url = new URL(String(input), 'https://lite.learn.cloud.quanttide.com')
    const path = url.pathname
    let body: unknown
    const detail = path.match(/\/learners\/[^/]+\/portfolios\/([^/]+)$/)
    if (detail) {
      const hit = artifacts.find((item) => item.slug === detail[1])
      if (!hit) return { ok: false, status: 404, json: async () => ({}) } as Response
      body = hit
    } else if (path.endsWith('/learners/learner-01')) body = learners[0]
    else if (path.endsWith('/learners/lea-2')) body = learners[1]
    else if (path.endsWith('/learners')) body = learners
    else if (path.endsWith('/classes')) body = classes
    else if (path.endsWith('/portfolios') || path.endsWith('/artifacts')) body = artifacts
    else return { ok: false, status: 404, json: async () => ({}) } as Response
    return { ok: true, status: 200, json: async () => body } as Response
  })
}

beforeEach(() => {
  vi.stubGlobal('fetch', mockFetch())
  window.localStorage.clear()
  window.history.pushState({}, '', '/')
})

afterEach(() => cleanup())

describe('beta.2 封面与筛选', () => {
  it('作品卡有封面：图片类懒加载真实封面，其余用占位（可访问名称含标题）', async () => {
    render(<App />)
    expect(await screen.findByRole('heading', { level: 3, name: 'AI编程班' })).toBeInTheDocument()

    const image = screen.getByAltText('四格漫画 封面')
    expect(image).toHaveAttribute('loading', 'lazy')
    expect(image).toHaveAttribute('src', 'https://cdn.example.com/comic.png')

    expect(screen.getByRole('img', { name: '连连看 ONET 封面占位' })).toBeInTheDocument()
    expect(screen.getByRole('img', { name: '失效作品 封面占位' })).toBeInTheDocument()
  })

  it('班级/学员筛选 chips + 结果计数 + 无结果清除筛选', async () => {
    render(<App />)
    await screen.findByText('连连看 ONET')

    const classGroup = screen.getByRole('group', { name: '按班级筛选' })
    fireEvent.click(within(classGroup).getByRole('button', { name: 'AI创意班' }))
    expect(await screen.findByText(/当前显示 2 件/)).toBeInTheDocument()
    expect(screen.getByText('四格漫画')).toBeInTheDocument()
    expect(screen.queryByText('连连看 ONET')).toBeNull()

    const learnerGroup = screen.getByRole('group', { name: '按学员筛选' })
    fireEvent.click(within(learnerGroup).getByRole('button', { name: '陈川' }))
    expect(await screen.findByText(/当前显示 1 件/)).toBeInTheDocument()
    expect(screen.getByText('失效作品')).toBeInTheDocument()
    expect(screen.queryByText('四格漫画')).toBeNull()

    // 换到不匹配的班级 → 空态 + 清除筛选
    fireEvent.click(within(screen.getByRole('group', { name: '按班级筛选' })).getByRole('button', { name: 'AI编程班' }))
    expect(await screen.findByText('没有符合筛选的作品')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '清除筛选' }))
    expect(await screen.findByText('四格漫画')).toBeInTheDocument()
    expect(screen.getByText('连连看 ONET')).toBeInTheDocument()
    expect(screen.queryByText(/当前显示/)).toBeNull()
  })

  it('空班级给“该班作品整理中”而非空网格', async () => {
    window.history.pushState({}, '', '/classes/empty-class/')
    render(<App />)
    expect(await screen.findByText('该班作品整理中。')).toBeInTheDocument()
    expect(document.querySelector('.works')).toBeNull()
  })
})

describe('beta.2 统一缺失状态', () => {
  it('DeadOrMissingState 三类文案 + 原始出处 + 重试回调', () => {
    const onRetry = vi.fn()
    render(<DeadOrMissingState kind="dead" url="https://example.com/x" onRetry={onRetry} />)
    expect(screen.getByText('原托管已失效 · 存档待补')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /打开原始出处/ })).toHaveAttribute('href', 'https://example.com/x')
    fireEvent.click(screen.getByRole('button', { name: '重试' }))
    expect(onRetry).toHaveBeenCalledTimes(1)
    cleanup()

    render(<DeadOrMissingState kind="content_not_found" />)
    expect(screen.getByText('作品内容缺失：文件未归档或不完整')).toBeInTheDocument()
    cleanup()

    render(<DeadOrMissingState kind="missing_dependency" />)
    expect(screen.getByText('作品文件不完整：缺少依赖模块')).toBeInTheDocument()
  })

  it('详情页：dead 链给原托管已失效，无宿主地址的 html 给缺依赖', async () => {
    window.history.pushState({}, '', '/learners/chenchuan/portfolios/dead-work/')
    render(<App />)
    expect(await screen.findByText('原托管已失效 · 存档待补')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /打开原始出处/ })).toHaveAttribute('href', 'https://example.com/a3')
    cleanup()

    window.history.pushState({}, '', '/learners/lijiehan/portfolios/missing-dep/')
    render(<App />)
    expect(await screen.findByText('作品文件不完整：缺少依赖模块')).toBeInTheDocument()
  })
})

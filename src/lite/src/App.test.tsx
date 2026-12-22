import '@testing-library/jest-dom/vitest'
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App'

const learner = {
  id: 'lea-1',
  name: '陈川',
  badge: '2 件作品',
  bio: '课堂作品示例',
  note: '内部备注不应出现在公开页',
}

const artifacts = [
  {
    id: 'a1',
    learner_id: 'lea-1',
    class_id: 'ai-programming-1',
    class_name: 'AI编程班',
    title: '滁州夜市 · 串串摊（复刻版）',
    note: '照官方版复刻上线',
    state: '已完成',
    url: 'https://example.com/a1',
    action: '打开作品 →',
  },
  {
    id: 'a2',
    learner_id: 'lea-1',
    class_id: 'ai-creative-1',
    class_name: 'AI创意班',
    title: '四格漫画',
    note: '展示而非告知',
    state: '进行中',
    url: 'https://example.com/a2',
    action: '看漫画 →',
  },
]

function mockFetch() {
  return vi.fn(async (input: RequestInfo | URL) => {
    const url = new URL(String(input))
    let body: unknown
    if (url.pathname.endsWith('/learners/lea-1')) body = learner
    else if (url.pathname.endsWith('/learners')) body = [learner]
    else if (url.pathname.endsWith('/artifacts')) body = artifacts
    else return { ok: false, status: 404, json: async () => ({}) } as Response
    return { ok: true, status: 200, json: async () => body } as Response
  })
}

async function renderLoaded(learnerId: string) {
  render(<App learnerId={learnerId} />)
  await screen.findByRole('region', { name: '产出' })
}

describe('学习者公开档案', () => {
  beforeEach(() => {
    vi.stubGlobal('fetch', mockFetch())
  })

  afterEach(() => {
    cleanup()
  })

  it('单学习者：姓名、计数、简介与四区骨架', async () => {
    await renderLoaded('lea-1')

    expect(screen.getByRole('heading', { level: 2, name: '陈川' })).toBeInTheDocument()
    expect(screen.getByText('2 件作品')).toBeInTheDocument()
    expect(screen.getByText('课堂作品示例')).toBeInTheDocument()
    for (const name of ['产出', '考核记录', '学习轨迹', '能力画像']) {
      expect(screen.getByRole('region', { name })).toBeInTheDocument()
    }
  })

  it('不展示内部备注 note', async () => {
    await renderLoaded('lea-1')
    expect(screen.queryByText('内部备注不应出现在公开页')).not.toBeInTheDocument()
  })

  it('产出区展示该学习者的作品与外链', async () => {
    await renderLoaded('lea-1')

    const output = screen.getByRole('region', { name: '产出' })
    expect(within(output).getByText('滁州夜市 · 串串摊（复刻版）')).toBeInTheDocument()
    expect(within(output).getByText('已完成')).toBeInTheDocument()
    expect(within(output).getByText('四格漫画')).toBeInTheDocument()
    expect(within(output).getByText('进行中')).toBeInTheDocument()

    const open = within(output).getByRole('link', { name: '打开作品 →' })
    expect(open).toHaveAttribute('href', 'https://example.com/a1')
    expect(open).toHaveAttribute('target', '_blank')
    expect(within(output).getByRole('link', { name: '看漫画 →' })).toHaveAttribute('href', 'https://example.com/a2')
  })

  it('未接入的三区显示空态，不填假数据', async () => {
    await renderLoaded('lea-1')

    expect(
      within(screen.getByRole('region', { name: '考核记录' })).getByText(/尚未接入/),
    ).toBeInTheDocument()
    expect(within(screen.getByRole('region', { name: '学习轨迹' })).getByText(/尚未接入/)).toBeInTheDocument()
    expect(within(screen.getByRole('region', { name: '能力画像' })).getByText(/尚未接入/)).toBeInTheDocument()
  })

  it('页脚汇总作品数量', async () => {
    await renderLoaded('lea-1')
    expect(screen.getByText(/本页展示 2 件作品/)).toBeInTheDocument()
  })

  it('未指定 learnerId 时取学习者列表第一位', async () => {
    render(<App />)
    expect(await screen.findByRole('heading', { level: 2, name: '陈川' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: '产出' })).toBeInTheDocument()
  })

  it('加载失败显示错误并可重新加载', async () => {
    const failing = vi.fn(async () => ({ ok: false, status: 503, json: async () => ({}) }) as Response)
    vi.stubGlobal('fetch', failing)
    render(<App learnerId="lea-1" />)

    expect(await screen.findByText(/加载学习者失败（HTTP 503）/)).toBeInTheDocument()
    const retry = screen.getByRole('button', { name: '重新加载' })
    expect(retry).toBeInTheDocument()

    vi.stubGlobal('fetch', mockFetch())
    fireEvent.click(retry)
    expect(await screen.findByRole('region', { name: '产出' })).toBeInTheDocument()
  })
})

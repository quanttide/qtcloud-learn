import '@testing-library/jest-dom/vitest'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App'

const learners = [{ id: 'learner-01', name: '李婕菡', slug: 'lijiehan', badge: '', bio: '' }]
const classes = [{ id: 'ai-programming-1', name: 'AI编程班', start: '' }]
const videoWork = {
  id: 'v1',
  learner_id: 'learner-01',
  learner_slug: 'lijiehan',
  learner_name: '李婕菡',
  class_id: 'ai-programming-1',
  class_name: 'AI编程班',
  title: '演示视频',
  note: '',
  state: '已完成',
  url: 'https://example.com/v1',
  slug: 'demo-video',
  content_kind: 'video',
  hosted_url: '/learners/lijiehan/portfolios/demo-video/content/demo.mp4',
  link_status: 'alive',
}

function mockFetch() {
  return vi.fn(async (input: RequestInfo | URL) => {
    const url = new URL(String(input), 'https://lite.learn.cloud.quanttide.com')
    const path = url.pathname
    let body: unknown
    if (/\/learners\/[^/]+\/portfolios\/demo-video$/.test(path)) body = videoWork
    else if (path.endsWith('/learners')) body = learners
    else if (path.endsWith('/classes')) body = classes
    else if (path.endsWith('/portfolios') || path.endsWith('/artifacts')) body = [videoWork]
    else return { ok: false, status: 404, json: async () => ({}) } as Response
    return { ok: true, status: 200, json: async () => body } as Response
  })
}

beforeEach(() => {
  vi.stubGlobal('fetch', mockFetch())
  window.localStorage.clear()
  window.history.pushState({}, '', '/learners/lijiehan/portfolios/demo-video/')
})

afterEach(() => cleanup())

describe('beta.3 视频 Range 直连', () => {
  it('video 直接使用内容 URL（不整段 fetch 成 blob），缓冲提示随可播放消失', async () => {
    const mock = globalThis.fetch as unknown as ReturnType<typeof vi.fn>
    render(<App />)

    const video = (await screen.findByLabelText('演示视频')) as HTMLVideoElement
    expect(video.tagName).toBe('VIDEO')
    expect(video).toHaveAttribute('src', '/learners/lijiehan/portfolios/demo-video/content/demo.mp4')
    expect(video).toHaveAttribute('controls')
    expect(screen.getByText('视频缓冲中，网络较慢时请稍候…')).toBeInTheDocument()

    // 内容 URL 没有经过 fetchContentWithRetry（fetch 只用于 JSON 元数据）。
    expect(mock.mock.calls.some(([input]) => String(input).includes('/content/demo.mp4'))).toBe(false)

    fireEvent.canPlay(video)
    expect(screen.queryByText('视频缓冲中，网络较慢时请稍候…')).toBeNull()
  })
})

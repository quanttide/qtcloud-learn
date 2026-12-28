import { afterEach, describe, expect, it, vi } from 'vitest'
import { fetchAllWorks, listPublicPortfolios } from './profile'

afterEach(() => {
  vi.unstubAllGlobals()
})

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

/** 从 vi.fn mock 安全取出每次调用的第一个参数（请求 URL），规避零参元组类型。 */
function callUrls(mock: ReturnType<typeof vi.fn>): string[] {
  return ((mock.mock.calls as unknown[][]) ?? []).map((c) => String(c[0]))
}

const portfolioRows = [
  {
    id: 'a1',
    learner_id: 'learner-01',
    learner_slug: 'lijiehan',
    learner_name: '李婕菡',
    class_id: 'ai-programming-1',
    class_name: 'AI编程班',
    title: '连连看',
    state: '已完成',
    url: 'u1',
    slug: 'lianliankan-onet',
    content_kind: 'html',
  },
]

describe('listPublicPortfolios', () => {
  it('请求 /portfolios 并映射 snake→camel 与学员身份', async () => {
    const mock = vi.fn(async () => jsonResponse(portfolioRows))
    vi.stubGlobal('fetch', mock)

    const works = await listPublicPortfolios()
    expect(works).toHaveLength(1)
    expect(works[0]).toMatchObject({
      id: 'a1',
      learnerId: 'learner-01',
      learnerSlug: 'lijiehan',
      learnerName: '李婕菡',
      className: 'AI编程班',
      contentKind: 'html',
      note: '',
    })
    expect(callUrls(mock)[0] ?? '').toContain('/portfolios')
  })

  it('带上 class_id 与 learner_slug 查询参数', async () => {
    const mock = vi.fn(async () => jsonResponse([]))
    vi.stubGlobal('fetch', mock)

    await listPublicPortfolios({ classId: 'c1', learnerSlug: 'lijiehan' })
    const url = callUrls(mock)[0] ?? ''
    expect(url).toContain('class_id=c1')
    expect(url).toContain('learner_slug=lijiehan')
  })

  it('非 2xx 抛错（不在这里吞）', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => jsonResponse({ error: {} }, 500)))
    await expect(listPublicPortfolios()).rejects.toThrow(/HTTP 500/)
  })
})

describe('fetchAllWorks 优先 /portfolios，404 回退旧 join', () => {
  it('/portfolios 200 时直接使用，不再请求 /artifacts 与 /learners', async () => {
    const mock = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url.includes('/portfolios')) return jsonResponse(portfolioRows)
      return jsonResponse([])
    })
    vi.stubGlobal('fetch', mock)

    const works = await fetchAllWorks()
    expect(works).toHaveLength(1)
    const urls = callUrls(mock)
    expect(urls.some((u) => u.includes('/portfolios'))).toBe(true)
    expect(urls.some((u) => u.includes('/artifacts'))).toBe(false)
  })

  it('/portfolios 404 时回退 /artifacts + /learners join 补学员 slug', async () => {
    const artifacts = [
      {
        id: 'a9',
        learner_id: 'learner-01',
        class_id: 'c1',
        class_name: 'AI编程班',
        title: '旧链路作品',
        note: '备注',
        state: '已完成',
        url: 'u9',
        slug: 'old-one',
      },
    ]
    const learners = [{ id: 'learner-01', name: '李婕菡', slug: 'lijiehan' }]
    const mock = vi.fn(async (input: RequestInfo | URL) => {
      const path = String(input)
      if (path.includes('/portfolios')) return new Response('nf', { status: 404 })
      if (path.includes('/artifacts')) return jsonResponse(artifacts)
      if (path.includes('/learners')) return jsonResponse(learners)
      return new Response('nf', { status: 404 })
    })
    vi.stubGlobal('fetch', mock)

    const works = await fetchAllWorks()
    expect(works).toHaveLength(1)
    expect(works[0].learnerSlug).toBe('lijiehan')
    expect(works[0].learnerName).toBe('李婕菡')
    expect(works[0].note).toBe('备注')
    const urls = callUrls(mock)
    expect(urls.some((u) => u.includes('/artifacts'))).toBe(true)
  })

  it('/portfolios 500 时不回退、直接抛错（避免掩盖真实故障）', async () => {
    const mock = vi.fn(async (input: RequestInfo | URL) => {
      if (String(input).includes('/portfolios')) return jsonResponse({ error: {} }, 500)
      return jsonResponse([])
    })
    vi.stubGlobal('fetch', mock)
    await expect(fetchAllWorks()).rejects.toThrow(/HTTP 500/)
  })
})

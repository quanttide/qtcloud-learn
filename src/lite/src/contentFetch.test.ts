import { describe, expect, it, vi, afterEach } from 'vitest'
import { fetchContentWithRetry } from './contentFetch'

describe('fetchContentWithRetry', () => {
  afterEach(() => vi.restoreAllMocks())

  it('502 后自动重试并返回成功响应', async () => {
    const ok = new Response('ok', { status: 200 })
    const fetchMock = vi
      .spyOn(globalThis, 'fetch')
      .mockResolvedValueOnce(new Response('bad', { status: 502 }))
      .mockResolvedValueOnce(ok)

    const resp = await fetchContentWithRetry('https://example.test/content', undefined, 3)
    expect(resp.status).toBe(200)
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })

  it('404 不重试，立即返回', async () => {
    const fetchMock = vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response('missing', { status: 404 }))
    const resp = await fetchContentWithRetry('https://example.test/missing', undefined, 3)
    expect(resp.status).toBe(404)
    expect(fetchMock).toHaveBeenCalledTimes(1)
  })
})

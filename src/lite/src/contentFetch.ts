/**
 * 作品内容请求：FC/Gitea 冷启动或实例切换时可能瞬时返回 502/503/504，
 * 对幂等 GET 做有限退避重试；404/400 等确定性错误立即返回。
 */
export async function fetchContentWithRetry(
  input: string,
  init?: RequestInit,
  attempts = 3,
): Promise<Response> {
  let lastError: unknown
  for (let attempt = 0; attempt < attempts; attempt += 1) {
    try {
      const resp = await fetch(input, init)
      if (
        attempt < attempts - 1 &&
        [429, 502, 503, 504].includes(resp.status)
      ) {
        await resp.body?.cancel().catch(() => undefined)
        await new Promise((resolve) => setTimeout(resolve, 500 * (attempt + 1)))
        continue
      }
      return resp
    } catch (error) {
      lastError = error
      if (attempt >= attempts - 1) throw error
      await new Promise((resolve) => setTimeout(resolve, 500 * (attempt + 1)))
    }
  }
  throw lastError instanceof Error ? lastError : new Error('content fetch failed')
}

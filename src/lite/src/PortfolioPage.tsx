import { useEffect, useState } from 'react'
import { fetchPortfolio, type Work } from './profile'
import { fetchContentWithRetry } from './contentFetch'
import { DeadOrMissingState } from './DeadOrMissingState'
import { missingKindFromError, missingKindOfWork } from './missingState'

async function fetchResolvedHtml(src: string, signal?: AbortSignal, hops = 0): Promise<{ src: string; text: string }> {
  const resp = await fetchContentWithRetry(src, { signal })
  if (!resp.ok) throw new Error(`HTTP ${resp.status}`)
  const text = await resp.text()
  if (hops >= 3) return { src, text }
  // 兼容学员作品常见的“开场页 location.href='game.html'”与 meta refresh：
  // FC 默认域名下顶层跳转会触发附件下载，因此在 lite 侧改取目标 HTML 后继续 srcdoc 渲染。
  const match =
    text.match(/location\.href\s*=\s*["']([^"'?#]+\.html)(?:[?#][^"']*)?["']/i) ??
    text.match(/<meta[^>]+http-equiv=["']?refresh["']?[^>]+url=([^"'>]+\.html)/i)
  if (!match?.[1]) return { src, text }
  const next = new URL(match[1], src).href
  if (next === src) return { src, text }
  return fetchResolvedHtml(next, signal, hops + 1)
}

function HtmlFrame({ work, src }: { work: Work; src: string }) {
  const [html, setHtml] = useState<string | null>(null)
  const [error, setError] = useState('')
  const [attempt, setAttempt] = useState(0)
  const retry = () => {
    setError('')
    setHtml(null)
    setAttempt((n) => n + 1)
  }

  useEffect(() => {
    const controller = new AbortController()
    fetchResolvedHtml(src, controller.signal)
      .then((resolved) => {
        // 相对资源（脚本/图片）仍从最终 HTML 所在目录取；FC 默认域名的 attachment 只影响顶层导航，
        // 所以把 HTML 取回后用 srcdoc 渲染，效果等同于按请求加载。
        const base = new URL('.', resolved.src).href.replace(/"/g, '&quot;')
        const withBase = /<head[^>]*>/i.test(resolved.text)
          ? resolved.text.replace(/<head[^>]*>/i, (head) => `${head}<base href="${base}">`)
          : `<base href="${base}">${resolved.text}`
        setHtml(withBase)
      })
      .catch((err: unknown) => {
        if (controller.signal.aborted) return
        setError(err instanceof Error ? err.message : '加载失败')
      })
    return () => controller.abort()
  }, [src, attempt])

  if (error !== '') {
    const kind = missingKindFromError(error)
    if (kind) return <DeadOrMissingState kind={kind} url={work.url} onRetry={retry} />
    return (
      <div className="workFrame fallback">
        <p>作品内容加载失败（{error}）</p>
        <a href={work.url} target="_blank" rel="noopener noreferrer">
          打开原始出处 →
        </a>{' '}
        <button type="button" className="tab" onClick={retry}>
          重试
        </button>
      </div>
    )
  }
  if (html === null) {
    return (
      <div className="workFrame fallback">
        <p>加载作品内容…</p>
      </div>
    )
  }
  return (
    <div className="workFrame">
      <iframe
        className="workIframe"
        srcDoc={html}
        title={work.title}
        sandbox="allow-scripts allow-same-origin allow-pointer-lock allow-forms allow-downloads allow-popups"
        loading="lazy"
        allow="fullscreen; autoplay"
      />
    </div>
  )
}

function ImageFrame({ work, src }: { work: Work; src: string }) {
  const [url, setUrl] = useState('')
  const [error, setError] = useState('')
  const [attempt, setAttempt] = useState(0)
  const retry = () => {
    setError('')
    setUrl('')
    setAttempt((n) => n + 1)
  }

  useEffect(() => {
    const controller = new AbortController()
    let objectUrl = ''
    fetchContentWithRetry(src, { signal: controller.signal })
      .then(async (resp) => {
        if (!resp.ok) throw new Error(`HTTP ${resp.status}`)
        return resp.blob()
      })
      .then((blob) => {
        objectUrl = URL.createObjectURL(blob)
        setUrl(objectUrl)
      })
      .catch((err: unknown) => {
        if (controller.signal.aborted) return
        setError(err instanceof Error ? err.message : '加载失败')
      })
    return () => {
      controller.abort()
      if (objectUrl !== '') URL.revokeObjectURL(objectUrl)
    }
  }, [src, attempt])

  if (error !== '') {
    const missing = missingKindFromError(error)
    if (missing) return <DeadOrMissingState kind={missing} url={work.url} onRetry={retry} />
    return (
      <div className="workFrame fallback">
        <p>作品内容加载失败（{error}）</p>
        <a href={work.url} target="_blank" rel="noopener noreferrer">
          打开原始出处 →
        </a>{' '}
        <button type="button" className="tab" onClick={retry}>
          重试
        </button>
      </div>
    )
  }
  if (url === '') {
    return (
      <div className="workFrame fallback">
        <p>加载作品内容…</p>
      </div>
    )
  }
  return (
    <div className="workFrame">
      <img className="workImage" src={url} alt={work.title} />
    </div>
  )
}

/**
 * 视频直连 provider 内容端点（beta.3 起支持 Range/206）：
 * 浏览器原生分段加载、可拖动，不再整段 fetch 成 blob；弱网时显示缓冲提示。
 */
function VideoFrame({ work, src }: { work: Work; src: string }) {
  const [buffering, setBuffering] = useState(true)
  const [error, setError] = useState('')
  return (
    <div className="workFrame">
      {buffering && error === '' && (
        <p className="videoBuffering" aria-live="polite">
          视频缓冲中，网络较慢时请稍候…
        </p>
      )}
      {error !== '' && <DeadOrMissingState kind="content_not_found" url={work.url} />}
      <video
        className="workVideo"
        src={src}
        controls
        playsInline
        preload="metadata"
        aria-label={work.title}
        onWaiting={() => setBuffering(true)}
        onCanPlay={() => setBuffering(false)}
        onPlaying={() => setBuffering(false)}
        onError={() => {
          setBuffering(false)
          setError('video-error')
        }}
      />
    </div>
  )
}

function WorkFrame({ work }: { work: Work }) {
  if (!work.hostedUrl) {
    const missing = missingKindOfWork(work)
    if (missing) return <DeadOrMissingState kind={missing} url={work.url} />
    return (
      <div className="workFrame fallback">
        <p>该作品暂未接入量潮内容服务，请前往原始出处查看。</p>
        <a href={work.url} target="_blank" rel="noopener noreferrer">
          打开原始出处 →
        </a>
      </div>
    )
  }
  if (work.contentKind === 'image') {
    return <ImageFrame work={work} src={work.hostedUrl} />
  }
  if (work.contentKind === 'video') {
    return <VideoFrame work={work} src={work.hostedUrl} />
  }
  return <HtmlFrame work={work} src={work.hostedUrl} />
}

/** 单件作品档案页：主区域由 provider 内容入口（按请求从 Gitea 读取）渲染。 */
export function PortfolioPage({ learnerSlug, workSlug }: { learnerSlug: string; workSlug: string }) {
  const [work, setWork] = useState<Work | null>(null)
  const [error, setError] = useState('')
  const [reloadKey, setReloadKey] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    fetchPortfolio(learnerSlug, workSlug, controller.signal)
      .then((row) => setWork(row))
      .catch((err: unknown) => {
        if (controller.signal.aborted) return
        setError(err instanceof Error ? err.message : '加载失败')
      })
    return () => controller.abort()
  }, [learnerSlug, workSlug, reloadKey])

  return (
    <main className="wrap portfolio">
      <header>
        <p className="sub">
          <a href={`/learners/${learnerSlug}/`}>← 返回学员主页</a>
        </p>
        <h1>{work?.title ?? '作品档案'}</h1>
        {work && (
          <p className="sub">
            {work.className} · {work.state}
          </p>
        )}
      </header>

      {work === null && error === '' && <p className="empty">加载中…</p>}
      {error !== '' && (
        <p className="empty">
          {error}{' '}
          <button
            type="button"
            className="tab"
            onClick={() => {
              setError('')
              setReloadKey((k) => k + 1)
            }}
          >
            重新加载
          </button>
        </p>
      )}

      {work !== null && (
        <>
          <WorkFrame work={work} />
          {work.note !== '' && <p className="workNote">{work.note}</p>}
          <footer>
            <a href={`/learners/${learnerSlug}/`}>学员主页</a> ·{' '}
            <a href={work.url} target="_blank" rel="noopener noreferrer">
              原始出处
            </a>
            {work.linkStatus === 'dead' ? ' · 原托管已失效' : ''}
          </footer>
        </>
      )}
    </main>
  )
}

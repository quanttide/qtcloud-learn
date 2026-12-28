import { useEffect, useState } from 'react'
import { fetchPortfolio, type Work } from './profile'

function WorkFrame({ work }: { work: Work }) {
  if (!work.hostedUrl) {
    if (work.linkStatus === 'dead') {
      return (
        <div className="workFrame fallback">
          <p>原托管已失效 · 存档待补</p>
          <a href={work.url} target="_blank" rel="noopener noreferrer">
            查看原始出处 →
          </a>
        </div>
      )
    }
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
    return (
      <div className="workFrame">
        <img className="workImage" src={work.hostedUrl} alt={work.title} loading="lazy" />
      </div>
    )
  }
  if (work.contentKind === 'video') {
    return (
      <div className="workFrame">
        <video className="workVideo" src={work.hostedUrl} controls playsInline preload="metadata" />
      </div>
    )
  }
  return (
    <div className="workFrame">
      <iframe
        className="workIframe"
        src={work.hostedUrl}
        title={work.title}
        sandbox="allow-scripts allow-same-origin allow-pointer-lock allow-forms"
        loading="lazy"
        allow="fullscreen; autoplay"
      />
    </div>
  )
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

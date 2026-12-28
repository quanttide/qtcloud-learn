import { useEffect, useState, type ReactNode } from 'react'
import { fetchProfile, fetchProfileBySlug, type PublicProfile, type Work } from './profile'
import { parseRoute, type Route } from './router'
import { PortfolioPage } from './PortfolioPage'
import './App.css'

/** 状态配色：配套材料是灰蓝、进行中是琥珀，其余为绿。state 是状态文案，不是枚举。 */
function stateClass(state: string): string {
  if (state === '配套材料') return 'state info'
  if (state === '进行中') return 'state doing'
  return 'state'
}

function WorkCard({ work, learnerSlug }: { work: Work; learnerSlug?: string }) {
  const internal = work.slug && learnerSlug ? `/learners/${learnerSlug}/portfolios/${work.slug}/` : ''
  const href = internal || work.url
  return (
    <article className="work">
      <h3>{work.title}</h3>
      <p>{work.note}</p>
      <div className="meta">
        <span className="klass">{work.className}</span>
        <span className={stateClass(work.state)}>{work.state}</span>
        {internal ? (
          <a className="go" href={href}>
            {work.action ?? '查看作品档案 →'}
          </a>
        ) : (
          <a className="go" href={href} target="_blank" rel="noopener noreferrer">
            {work.action ?? '打开作品 →'}
          </a>
        )}
      </div>
    </article>
  )
}

/** 学习档案的一个区：标题 + 内容，未接入时给空态 */
function Zone({ id, title, children }: { id: string; title: string; children: ReactNode }) {
  return (
    <section className="zone" aria-labelledby={`${id}-title`} data-zone={id}>
      <h2 id={`${id}-title`}>{title}</h2>
      {children}
    </section>
  )
}

function LearnerArchive({ profile, learnerSlug }: { profile: PublicProfile; learnerSlug?: string }) {
  const slug = learnerSlug || profile.learner.slug || ''
  return (
    <>
      <section className="person" aria-labelledby="profile-name">
        <div className="personHead">
          <h2 id="profile-name">{profile.learner.name}</h2>
          {profile.learner.badge !== '' && <span className="badge">{profile.learner.badge}</span>}
        </div>
        {profile.learner.bio !== '' && <p className="personBio">{profile.learner.bio}</p>}
      </section>

      <Zone id="output" title="产出">
        {profile.works.length === 0 ? (
          <p className="empty">暂无公开展示的作品。</p>
        ) : (
          <div className="works">
            {profile.works.map((work) => (
              <WorkCard key={work.id} work={work} learnerSlug={slug} />
            ))}
          </div>
        )}
      </Zone>

      <Zone id="assessment" title="考核记录">
        <p className="empty">尚未接入：待考核记录数据来源确定。</p>
      </Zone>

      <Zone id="trail" title="学习轨迹">
        <p className="empty">尚未接入：待课时完成度与课程结构就绪。</p>
      </Zone>

      <Zone id="portrait" title="能力画像">
        <p className="empty">尚未接入：待能力画像模型确定。</p>
      </Zone>

      <footer>
        本页展示 {profile.works.length} 件作品 · 学习者 {profile.learner.id}
      </footer>
    </>
  )
}

function ArchiveFrame({ children }: { children: ReactNode }) {
  return (
    <main className="wrap">
      <header>
        <h1>学习者公开档案</h1>
        <p className="sub">量潮学习云 · 只读展示，无需登录。管理操作在 Studio 进行。</p>
      </header>
      {children}
    </main>
  )
}

function LegacyProfileView({ learnerId }: { learnerId?: string }) {
  const [profile, setProfile] = useState<PublicProfile | null>(null)
  const [error, setError] = useState('')
  const [reloadKey, setReloadKey] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    const requested = learnerId ?? new URLSearchParams(window.location.search).get('learner') ?? undefined
    fetchProfile(requested, controller.signal)
      .then((row) => setProfile(row))
      .catch((err: unknown) => {
        if (controller.signal.aborted) return
        setError(err instanceof Error ? err.message : '加载失败')
      })
    return () => controller.abort()
  }, [learnerId, reloadKey])

  return (
    <>
      {profile === null && error === '' && <p className="empty">加载中…</p>}
      {error !== '' && (
        <p className="empty">
          {error}{' '}
          <button
            type="button"
            className="tab"
            onClick={() => {
              setProfile(null)
              setError('')
              setReloadKey((k) => k + 1)
            }}
          >
            重新加载
          </button>
        </p>
      )}
      {profile !== null && <LearnerArchive profile={profile} />}
    </>
  )
}

function SlugProfileView({ learnerSlug }: { learnerSlug: string }) {
  const [profile, setProfile] = useState<PublicProfile | null>(null)
  const [error, setError] = useState('')
  const [reloadKey, setReloadKey] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    fetchProfileBySlug(learnerSlug, controller.signal)
      .then((row) => setProfile(row))
      .catch((err: unknown) => {
        if (controller.signal.aborted) return
        setError(err instanceof Error ? err.message : '加载失败')
      })
    return () => controller.abort()
  }, [learnerSlug, reloadKey])

  return (
    <>
      {profile === null && error === '' && <p className="empty">加载中…</p>}
      {error !== '' && (
        <p className="empty">
          {error}{' '}
          <button
            type="button"
            className="tab"
            onClick={() => {
              setProfile(null)
              setError('')
              setReloadKey((k) => k + 1)
            }}
          >
            重新加载
          </button>
        </p>
      )}
      {profile !== null && <LearnerArchive profile={profile} learnerSlug={learnerSlug} />}
    </>
  )
}

export default function App({ learnerId }: { learnerId?: string }) {
  const [route, setRoute] = useState<Route>(() => parseRoute(window.location.pathname))

  useEffect(() => {
    const onPop = () => setRoute(parseRoute(window.location.pathname))
    window.addEventListener('popstate', onPop)
    return () => window.removeEventListener('popstate', onPop)
  }, [])

  if (route.name === 'portfolio') {
    return (
      <PortfolioPage
        key={`${route.learnerSlug}/${route.workSlug}`}
        learnerSlug={route.learnerSlug}
        workSlug={route.workSlug}
      />
    )
  }

  return (
    <ArchiveFrame>
      {route.name === 'learner' ? (
        <SlugProfileView key={route.learnerSlug} learnerSlug={route.learnerSlug} />
      ) : (
        <LegacyProfileView learnerId={learnerId} />
      )}
    </ArchiveFrame>
  )
}

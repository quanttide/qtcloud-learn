import { useEffect, useState, type ReactNode } from 'react'
import { fetchProfile, fetchProfileBySlug, type PublicProfile } from './profile'
import { WorkGrid } from './WorkCard'

/** 学习档案的一个区：标题 + 内容，未接入时给空态 */
function Zone({ id, title, children }: { id: string; title: string; children: ReactNode }) {
  return (
    <section className="zone" aria-labelledby={`${id}-title`} data-zone={id}>
      <h2 id={`${id}-title`}>{title}</h2>
      {children}
    </section>
  )
}

export function LearnerArchive({ profile, learnerSlug }: { profile: PublicProfile; learnerSlug?: string }) {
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
        <WorkGrid works={profile.works} learnerSlug={slug} />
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

function ProfileLoadState({
  profile,
  error,
  reload,
  learnerSlug,
}: {
  profile: PublicProfile | null
  error: string
  reload: () => void
  learnerSlug?: string
}) {
  return (
    <>
      {profile === null && error === '' && <p className="empty">加载中…</p>}
      {error !== '' && (
        <p className="empty" role="alert">
          {error}{' '}
          <button type="button" className="tab" onClick={reload}>
            重新加载
          </button>
        </p>
      )}
      {profile !== null && <LearnerArchive profile={profile} learnerSlug={learnerSlug} />}
    </>
  )
}

export function LegacyProfileView({ learnerId }: { learnerId?: string }) {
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
    <ProfileLoadState
      profile={profile}
      error={error}
      reload={() => {
        setProfile(null)
        setError('')
        setReloadKey((k) => k + 1)
      }}
    />
  )
}

export function SlugProfileView({ learnerSlug }: { learnerSlug: string }) {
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
    <div className="pushPage">
      <a className="backLink" href="/works/">← 作品集</a>
      <ProfileLoadState
        profile={profile}
        error={error}
        learnerSlug={learnerSlug}
        reload={() => {
          setProfile(null)
          setError('')
          setReloadKey((k) => k + 1)
        }}
      />
    </div>
  )
}

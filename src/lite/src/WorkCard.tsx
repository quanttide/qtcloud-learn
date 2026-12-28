import type { Work } from './profile'
import { stateClass } from './workState'

/** 没有 provider cover_url 时的占位色：按班级 id 哈希出稳定色相。 */
function hueOf(seed: string): number {
  let h = 0
  for (let i = 0; i < seed.length; i += 1) h = (h * 31 + seed.charCodeAt(i)) % 360
  return h
}

/** 作品封面：图片类直接懒加载内容地址；HTML/视频/链接用标题首字（或类型符）+ 班级色占位。 */
function WorkCover({ work }: { work: Work }) {
  if (work.contentKind === 'image' && work.hostedUrl) {
    return (
      <div className="workCover">
        <img src={work.hostedUrl} alt={`${work.title} 封面`} loading="lazy" decoding="async" />
      </div>
    )
  }
  const glyph =
    work.contentKind === 'video'
      ? '▶'
      : work.contentKind === 'html'
        ? '可玩'
        : (work.title.trim()[0] ?? '作')
  const hue = hueOf(work.classId || work.className || work.title)
  return (
    <div
      className="workCover is-placeholder"
      role="img"
      aria-label={`${work.title} 封面占位`}
      style={{
        background: `linear-gradient(135deg, hsl(${hue} 70% 93%), hsl(${(hue + 40) % 360} 65% 85%))`,
        color: `hsl(${hue} 55% 30%)`,
      }}
    >
      <span aria-hidden="true">{glyph}</span>
    </div>
  )
}

/** 作品卡：有两级 slug 时进入站内作品档案，否则保留第三方原始链接。 */
export function WorkCard({ work, learnerSlug }: { work: Work; learnerSlug?: string }) {
  const slug = learnerSlug || work.learnerSlug || ''
  const internal = work.slug && slug ? `/learners/${slug}/portfolios/${work.slug}/` : ''
  const href = internal || work.url
  return (
    <article className="work">
      <WorkCover work={work} />
      <h3>{work.title}</h3>
      <p>{work.note}</p>
      <div className="meta">
        <span className="klass">{work.className}</span>
        <span className={stateClass(work.state)}>{work.state}</span>
        {internal ? (
          <a className="go" href={href}>
            {work.action ?? '查看作品 →'}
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

export function WorkGrid({
  works,
  learnerSlug,
  emptyText = '暂无公开作品。',
}: {
  works: Work[]
  learnerSlug?: string
  emptyText?: string
}) {
  if (works.length === 0) return <p className="empty">{emptyText}</p>
  return (
    <div className="works">
      {works.map((work) => (
        <WorkCard key={work.id} work={work} learnerSlug={learnerSlug} />
      ))}
    </div>
  )
}

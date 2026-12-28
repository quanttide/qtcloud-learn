import type { Work } from './profile'
import { stateClass } from './workState'

/** 作品卡：有两级 slug 时进入站内作品档案，否则保留第三方原始链接。 */
export function WorkCard({ work, learnerSlug }: { work: Work; learnerSlug?: string }) {
  const slug = learnerSlug || work.learnerSlug || ''
  const internal = work.slug && slug ? `/learners/${slug}/portfolios/${work.slug}/` : ''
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

export function WorkGrid({ works, learnerSlug }: { works: Work[]; learnerSlug?: string }) {
  if (works.length === 0) return <p className="empty">暂无公开作品。</p>
  return (
    <div className="works">
      {works.map((work) => (
        <WorkCard key={work.id} work={work} learnerSlug={learnerSlug} />
      ))}
    </div>
  )
}

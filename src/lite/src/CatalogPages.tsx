import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  fetchAllWorks,
  fetchClasses,
  fetchLearners,
  getSelectedLearnerId,
  setSelectedLearnerId,
  type ClassInfo,
  type PublicLearner,
  type Work,
} from './profile'
import { WorkGrid } from './WorkCard'

function Loading({ label = '加载中…' }: { label?: string }) {
  return <p className="empty" aria-live="polite">{label}</p>
}

function LoadError({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <p className="empty" role="alert">
      {message}{' '}
      <button type="button" className="tab" onClick={onRetry}>
        重新加载
      </button>
    </p>
  )
}

function useAsync<T>(loader: (signal: AbortSignal) => Promise<T>, deps: unknown[]) {
  const [data, setData] = useState<T | null>(null)
  const [error, setError] = useState('')
  const [reloadKey, setReloadKey] = useState(0)
  const reload = useCallback(() => {
    setData(null)
    setError('')
    setReloadKey((k) => k + 1)
  }, [])

  useEffect(() => {
    const controller = new AbortController()
    loader(controller.signal)
      .then((row) => {
        if (!controller.signal.aborted) setData(row)
      })
      .catch((err: unknown) => {
        if (controller.signal.aborted) return
        setError(err instanceof Error ? err.message : '加载失败')
      })
    return () => controller.abort()
    // 调用方按页面提供稳定 deps。
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [reloadKey, ...deps])

  return { data, error, reload }
}

/** 作品 Tab：默认首页，全部公开作品集清单，按班级分组（可按班级/学员筛选与计数）。 */
export function WorksPage() {
  const { data: works, error, reload } = useAsync(fetchAllWorks, [])
  const [classFilter, setClassFilter] = useState('')
  const [learnerFilter, setLearnerFilter] = useState('')
  if (error !== '') return <LoadError message={error} onRetry={reload} />
  if (!works || works.length === 0) return works ? <p className="empty">还没有学员作品。</p> : <Loading />

  const classes = [...new Map(works.map((work) => [work.classId, work.className])).entries()]
  const learners = [
    ...new Map(works.map((work) => [work.learnerId, work.learnerName || work.learnerId])).entries(),
  ].filter(([id]) => id !== '')
  const filtered = works.filter(
    (work) =>
      (!classFilter || work.classId === classFilter) &&
      (!learnerFilter || work.learnerId === learnerFilter),
  )
  const active = classFilter !== '' || learnerFilter !== ''
  const clearFilters = () => {
    setClassFilter('')
    setLearnerFilter('')
  }

  const groups = new Map<string, { name: string; works: Work[] }>()
  for (const work of filtered) {
    const key = work.classId
    if (!groups.has(key)) groups.set(key, { name: work.className, works: [] })
    groups.get(key)!.works.push(work)
  }

  return (
    <div className="tabPage">
      <section className="heroCard">
        <p className="eyebrow">量潮学习云 · 作品集</p>
        <h2>学员作品清单</h2>
        <p className="sub">
          共 {works.length} 件作品{active ? `，当前显示 ${filtered.length} 件` : ''}，点开卡片可直接体验；作品内容按请求从课堂仓库加载。
        </p>
      </section>
      <div className="filters">
        <div className="filterRow" role="group" aria-label="按班级筛选">
          <span className="filterLabel">班级</span>
          <button
            type="button"
            className={`chip${classFilter === '' ? ' is-active' : ''}`}
            aria-pressed={classFilter === ''}
            onClick={() => setClassFilter('')}
          >
            全部
          </button>
          {classes.map(([id, name]) => (
            <button
              key={id}
              type="button"
              className={`chip${classFilter === id ? ' is-active' : ''}`}
              aria-pressed={classFilter === id}
              onClick={() => setClassFilter(id)}
            >
              {name}
            </button>
          ))}
        </div>
        <div className="filterRow" role="group" aria-label="按学员筛选">
          <span className="filterLabel">学员</span>
          <button
            type="button"
            className={`chip${learnerFilter === '' ? ' is-active' : ''}`}
            aria-pressed={learnerFilter === ''}
            onClick={() => setLearnerFilter('')}
          >
            全部
          </button>
          {learners.map(([id, name]) => (
            <button
              key={id}
              type="button"
              className={`chip${learnerFilter === id ? ' is-active' : ''}`}
              aria-pressed={learnerFilter === id}
              onClick={() => setLearnerFilter(id)}
            >
              {name}
            </button>
          ))}
        </div>
      </div>
      {filtered.length === 0 ? (
        <p className="empty">
          没有符合筛选的作品{' '}
          <button type="button" className="tab" onClick={clearFilters}>
            清除筛选
          </button>
        </p>
      ) : (
        [...groups.entries()].map(([classId, group]) => (
          <section className="listGroup" key={classId} aria-labelledby={`works-${classId}`}>
            <div className="groupHead">
              <h3 id={`works-${classId}`}>{group.name}</h3>
              <a href={`/classes/${encodeURIComponent(classId)}/`}>班级页 →</a>
            </div>
            <WorkGrid works={group.works} />
          </section>
        ))
      )}
    </div>
  )
}

const COURSE_CLASS_NAMES: Record<string, string> = {
  'vibe-creating': 'AI创意班',
  'vibe-working': 'AI办公班',
  'vibe-coding': 'AI编程班',
  'vibe-writing': 'AI写作班',
  'production-internship': '生产实习班',
}

/**
 * 班级展示名：/classes 的 name 当前是期次“首期”，不是班级业务名。
 * 优先用作品快照里的 class_name；没有作品的班按课程代码映射，最后退回期次名。
 */
function classNameFor(klass: ClassInfo, works: Work[]): string {
  const fromWorks = works.find((work) => work.classId === klass.id)?.className
  if (fromWorks && fromWorks !== klass.name) return fromWorks
  if (klass.course && COURSE_CLASS_NAMES[klass.course]) return COURSE_CLASS_NAMES[klass.course]
  return klass.name
}

/** 班级 Tab：班级列表 + 每班作品数。 */
export function ClassesPage() {
  const classesState = useAsync<ClassInfo[]>(fetchClasses, [])
  const worksState = useAsync<Work[]>(fetchAllWorks, [])
  const retry = () => {
    classesState.reload()
    worksState.reload()
  }
  const error = classesState.error || worksState.error
  if (error) return <LoadError message={error} onRetry={retry} />
  if (!classesState.data || !worksState.data) return <Loading />

  const classes = classesState.data
  const works = worksState.data
  const counts = new Map<string, number>()
  for (const work of works) counts.set(work.classId, (counts.get(work.classId) ?? 0) + 1)

  return (
    <div className="tabPage">
      <section className="heroCard compact">
        <p className="eyebrow">班级</p>
        <h2>选择班级看作品</h2>
      </section>
      <div className="classList">
        {classes.map((klass) => (
          <a className="classCard" key={klass.id} href={`/classes/${encodeURIComponent(klass.id)}/`}>
            <div>
              <h3>{classNameFor(klass, works)}</h3>
              <p>{klass.start ? `开课：${klass.start}` : '班级信息以课堂安排为准'}</p>
            </div>
            <span className="countPill">{counts.get(klass.id) ?? 0} 件作品</span>
          </a>
        ))}
      </div>
    </div>
  )
}

/** 班级压入页：班级信息 + 该班作品；底部 Tab 隐藏。 */
export function ClassDetailPage({ classId }: { classId: string }) {
  const classesState = useAsync<ClassInfo[]>(fetchClasses, [])
  const worksState = useAsync<Work[]>(fetchAllWorks, [])
  const retry = () => {
    classesState.reload()
    worksState.reload()
  }
  const error = classesState.error || worksState.error
  if (error) return <LoadError message={error} onRetry={retry} />
  if (!classesState.data || !worksState.data) return <Loading />

  const klass = classesState.data.find((item) => item.id === classId)
  const works = worksState.data.filter((item) => item.classId === classId)

  return (
    <div className="pushPage">
      <a className="backLink" href="/classes/">← 班级</a>
      <header className="pushHeader">
        <h1>{klass ? classNameFor(klass, works) : classId}</h1>
        {klass?.start && <p className="sub">开课：{klass.start}</p>}
        {klass?.apply && <p className="classApply">{klass.apply}</p>}
      </header>
      {works.length === 0 ? <p className="empty">该班作品整理中。</p> : <WorkGrid works={works} />}
    </div>
  )
}

/** 我的 Tab：学员暂无账号，先在本机选择“我是哪位学员”。 */
export function MePage() {
  const learnersState = useAsync<PublicLearner[]>(fetchLearners, [])
  const worksState = useAsync<Work[]>(fetchAllWorks, [])
  const [selectedId, setSelectedId] = useState(() => getSelectedLearnerId())

  const effectiveId = useMemo(() => {
    if (selectedId && learnersState.data?.some((learner) => learner.id === selectedId)) return selectedId
    return learnersState.data?.find((learner) => learner.slug)?.id ?? learnersState.data?.[0]?.id ?? ''
  }, [learnersState.data, selectedId])

  useEffect(() => {
    if (effectiveId && selectedId !== effectiveId) setSelectedLearnerId(effectiveId)
  }, [effectiveId, selectedId])

  const retry = () => {
    learnersState.reload()
    worksState.reload()
  }
  const error = learnersState.error || worksState.error
  if (error) return <LoadError message={error} onRetry={retry} />
  if (!learnersState.data || !worksState.data || !effectiveId) return <Loading label="正在读取学员身份…" />

  const learner = learnersState.data.find((item) => item.id === effectiveId)!
  const works = worksState.data.filter((work) => work.learnerId === effectiveId)

  return (
    <div className="tabPage mePage">
      <section className="heroCard">
        <p className="eyebrow">我的</p>
        <h2>{learner.name}</h2>
        {learner.badge && <span className="badge">{learner.badge}</span>}
        {learner.bio && <p className="sub">{learner.bio}</p>}
        <label className="identitySelect">
          <span>本机身份</span>
          <select
            value={effectiveId}
            onChange={(event) => {
              setSelectedId(event.target.value)
              setSelectedLearnerId(event.target.value)
            }}
          >
            {learnersState.data.map((item) => (
              <option key={item.id} value={item.id}>
                {item.name}
              </option>
            ))}
          </select>
        </label>
        <p className="identityHint">学员账号尚未开通；这里只在当前手机记住选择，不代表登录。</p>
      </section>

      <section className="listGroup">
        <div className="groupHead">
          <h3>我的作品（{works.length}）</h3>
          {learner.slug && <a href={`/learners/${learner.slug}/`}>完整档案 →</a>}
        </div>
        <WorkGrid works={works} learnerSlug={learner.slug} />
      </section>
    </div>
  )
}

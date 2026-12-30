import { useCallback, useEffect, useState } from 'react'
import { fetchAllWorks, fetchClasses, type ClassInfo, type Work } from './profile'
import { WorkGrid } from './WorkCard'
import { ClassSharedSection } from './MemberPages'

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

function classNameFor(klass: ClassInfo | undefined, works: Work[]): string {
  if (!klass) return '未知班级'
  if (klass.name) return klass.name
  const hit = works.find((work) => work.classId === klass.id)
  return hit ? hit.className : klass.id
}

/** 班级 Tab：公开班级列表 + 公开作品清单（作品不再单独占 Tab）。 */
export function ClassesPage() {
  const classesState = useAsync<ClassInfo[]>(fetchClasses, [])
  const worksState = useAsync<Work[]>(fetchAllWorks, [])
  const [classFilter, setClassFilter] = useState('')
  const [learnerFilter, setLearnerFilter] = useState('')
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
      <section className="heroCard compact">
        <p className="eyebrow">班级</p>
        <h2>选择班级看作品</h2>
        <p className="sub">匿名访客可浏览公开班级与作品；登录且在本班有学籍后，班级页还会显示本班共享资源与班级进度。</p>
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

      <section className="listGroup" aria-labelledby="public-works-heading">
        <div className="groupHead">
          <h3 id="public-works-heading">
            公开作品清单（共 {works.length} 件{active ? `，当前显示 ${filtered.length} 件` : ''}）
          </h3>
        </div>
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
            {classes.map((klass) => (
              <button
                key={klass.id}
                type="button"
                className={`chip${classFilter === klass.id ? ' is-active' : ''}`}
                aria-pressed={classFilter === klass.id}
                onClick={() => setClassFilter(klass.id)}
              >
                {classNameFor(klass, works)}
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
            {works.length === 0 ? '还没有学员作品。' : '没有符合筛选的作品'}{' '}
            {active && (
              <button type="button" className="tab" onClick={clearFilters}>
                清除筛选
              </button>
            )}
          </p>
        ) : (
          [...groups.entries()].map(([classId, group]) => (
            <div className="listGroup" key={classId}>
              <div className="groupHead">
                <h4>{group.name}</h4>
                <a href={`/classes/${encodeURIComponent(classId)}/`}>班级页 →</a>
              </div>
              <WorkGrid works={group.works} />
            </div>
          ))
        )}
      </section>
    </div>
  )
}

/** 班级压入页：班级信息 + 本班共享资源（登录成员）或公开作品；底部 Tab 隐藏。 */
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
      <ClassSharedSection classId={classId} />
      {works.length === 0 ? <p className="empty">该班作品整理中。</p> : <WorkGrid works={works} />}
    </div>
  )
}

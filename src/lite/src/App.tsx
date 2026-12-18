import { useEffect, useMemo, useState } from 'react'
import { classNames, fetchLearners, type ClassName, type Learner, type Work, type WorkState } from './learners'
import './App.css'

/** 状态配色：配套材料是灰蓝、进行中是琥珀，其余（完成/同步/收录/封版）是绿 */
function stateClass(state: WorkState): string {
  if (state === '配套材料') return 'state info'
  if (state === '进行中') return 'state doing'
  return 'state'
}

function WorkCard({ work }: { work: Work }) {
  return (
    <article className="work">
      <h3>{work.title}</h3>
      <p>{work.note}</p>
      <div className="meta">
        <span className="klass">{work.className}</span>
        <span className={stateClass(work.state)}>{work.state}</span>
        <a className="go" href={work.url} target="_blank" rel="noopener noreferrer">
          {work.action ?? '打开作品 →'}
        </a>
      </div>
    </article>
  )
}

function LearnerCard({ learner }: { learner: Learner }) {
  return (
    <section className="person" id={learner.id} aria-labelledby={`${learner.id}-name`}>
      <div className="personHead">
        <h2 id={`${learner.id}-name`}>{learner.name}</h2>
        <span className="badge">{learner.badge}</span>
      </div>
      <p className="personNote">{learner.note}</p>
      <div className="works">
        {learner.works.map((work) => (
          <WorkCard key={work.title} work={work} />
        ))}
      </div>
    </section>
  )
}

/** 标签栏一行：同一维度的一组互斥标签 */
function TabRow<T extends string>({
  label,
  options,
  active,
  onChange,
}: {
  label: string
  options: T[]
  active: T
  onChange: (value: T) => void
}) {
  return (
    <div className="tabRow" role="group" aria-label={`按${label}切换`}>
      <span className="tabLabel">{label}</span>
      {options.map((option) => (
        <button
          key={option}
          type="button"
          className={option === active ? 'tab on' : 'tab'}
          aria-pressed={option === active}
          onClick={() => onChange(option)}
        >
          {option}
        </button>
      ))}
    </div>
  )
}

const ALL = '全部'

export default function App() {
  const [learners, setLearners] = useState<Learner[] | null>(null)
  const [error, setError] = useState('')
  const [reloadKey, setReloadKey] = useState(0)
  const [activeClass, setActiveClass] = useState<ClassName | typeof ALL>(ALL)
  const [activeLearner, setActiveLearner] = useState<string>(ALL)

  useEffect(() => {
    const controller = new AbortController()
    fetchLearners(controller.signal)
      .then((rows) => setLearners(rows))
      .catch((err: unknown) => {
        if (controller.signal.aborted) return
        setError(err instanceof Error ? err.message : '加载失败')
      })
    return () => controller.abort()
  }, [reloadKey])

  const shown = useMemo(
    () =>
      (learners ?? [])
        .filter((learner) => activeLearner === ALL || learner.name === activeLearner)
        .map((learner) => ({
          ...learner,
          works: learner.works.filter((work) => activeClass === ALL || work.className === activeClass),
        }))
        .filter((learner) => learner.works.length > 0),
    [learners, activeClass, activeLearner],
  )

  const total = (learners ?? []).reduce((n, learner) => n + learner.works.length, 0)
  const shownWorks = shown.reduce((n, learner) => n + learner.works.length, 0)

  return (
    <main className="wrap">
      <header>
        <h1>学员作品合集</h1>
        <p className="sub">
          量潮学习云 · 2026-12-04 作品研讨会，外加 12-07 前的创意课作品——每位作者一个入口，点开即可看到他的全部作品并直接跳转试玩。
        </p>
        <div className="tip">
          使用说明：标签栏按班级和学员两个维度切换，两个维度叠加生效；卡片里每个作品都有入口，「看视频 →」「看漫画 →」是作品本身，「读学习记录 →」是配套材料。
        </div>
      </header>

      {learners === null && error === '' && <p className="empty">加载中…</p>}
      {error !== '' && (
        <p className="empty">
          {error}{' '}
          <button
            type="button"
            className="tab"
            onClick={() => {
              setLearners(null)
              setError('')
              setReloadKey((k) => k + 1)
            }}
          >
            重新加载
          </button>
        </p>
      )}

      {learners !== null && (
        <>
          <nav className="tabs" aria-label="作品筛选">
            <TabRow<ClassName | typeof ALL>
              label="班级"
              options={[ALL, ...classNames]}
              active={activeClass}
              onChange={setActiveClass}
            />
            <TabRow<string>
              label="学员"
              options={[ALL, ...learners.map((learner) => learner.name)]}
              active={activeLearner}
              onChange={setActiveLearner}
            />
          </nav>

          {shown.map((learner) => (
            <LearnerCard key={learner.id} learner={learner} />
          ))}

          {shown.length === 0 && <p className="empty">这个组合下还没有作品。</p>}

          <footer>
            当前显示 {shown.length} 位作者、{shownWorks} 件作品；全站共 {learners.length} 位作者、{total} 件作品。作品信息来自作品试玩页与班级学习记录。
          </footer>
        </>
      )}
    </main>
  )
}

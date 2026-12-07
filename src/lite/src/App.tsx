import { learners, type Learner, type Work, type WorkState } from './learners'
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

export default function App() {
  const total = learners.reduce((n, learner) => n + learner.works.length, 0)

  return (
    <main className="wrap">
      <header>
        <h1>学员作品合集</h1>
        <p className="sub">
          量潮学习云 · 2026-12-04 作品研讨会，外加 12-07 前的创意课作品——每位作者一个入口，点开即可看到他的全部作品并直接跳转试玩。
        </p>
        <div className="tip">
          使用说明：点导航里的名字跳到对应作者；卡片里每个作品都有「打开作品 →」，点开即试玩，「读学习记录 →」是配套材料。
        </div>
      </header>

      <nav aria-label="作者导航">
        {learners.map((learner) => (
          <a key={learner.id} href={`#${learner.id}`}>
            {learner.name}
          </a>
        ))}
      </nav>

      {learners.map((learner) => (
        <LearnerCard key={learner.id} learner={learner} />
      ))}

      <footer>
        共 {learners.length} 位作者、{total} 件作品。作品信息来自作品试玩页与班级学习记录；视频作品见研讨会纪要。
      </footer>
    </main>
  )
}

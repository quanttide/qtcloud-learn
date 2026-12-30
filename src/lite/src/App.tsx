import { useEffect, useState } from 'react'
import { parseRoute, type Route } from './router'
import { PortfolioPage } from './PortfolioPage'
import { ClassDetailPage, ClassesPage } from './CatalogPages'
import { AssignmentPage } from './AssignmentPage'
import { MePage } from './MemberPages'
import { LegacyProfileView, SlugProfileView } from './ProfileViews'
import { BottomNav } from './BottomNav'
import './App.css'

export default function App({ learnerId }: { learnerId?: string }) {
  const [route, setRoute] = useState<Route>(() => parseRoute(window.location.pathname))

  useEffect(() => {
    const onPop = () => {
      setRoute(parseRoute(window.location.pathname))
      window.scrollTo(0, 0)
    }
    window.addEventListener('popstate', onPop)
    return () => window.removeEventListener('popstate', onPop)
  }, [])

  // 旧入口 ?learner=<id> 没有对应 Tab 路由：保留旧档案页，不展示底部主导航。
  const hasLegacyLearnerQuery = new URLSearchParams(window.location.search).has('learner')
  if (hasLegacyLearnerQuery && route.name === 'classes') {
    return (
      <main className="wrap">
        <header>
          <h1>学习者公开档案</h1>
          <p className="sub">量潮学习云 · 只读展示，无需登录。</p>
        </header>
        <LegacyProfileView learnerId={learnerId} />
      </main>
    )
  }

  if (route.name === 'portfolio') {
    return (
      <PortfolioPage
        key={`${route.learnerSlug}/${route.workSlug}`}
        learnerSlug={route.learnerSlug}
        workSlug={route.workSlug}
      />
    )
  }

  if (route.name === 'learner') {
    return (
      <main className="wrap pushShell">
        <SlugProfileView key={route.learnerSlug} learnerSlug={route.learnerSlug} />
      </main>
    )
  }

  if (route.name === 'class') {
    return (
      <main className="appShell">
        <ClassDetailPage classId={route.classId} />
      </main>
    )
  }

  return (
    <div className="appShell">
      <main className="tabShell">
        {route.name === 'classes' && <ClassesPage />}
        {route.name === 'assignments' && <AssignmentPage />}
        {route.name === 'me' && <MePage />}
      </main>
      <BottomNav active={route.name} />
    </div>
  )
}

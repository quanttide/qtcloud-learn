import { useEffect, useState } from 'react'
import { parseRoute, type Route } from './router'
import { PortfolioPage } from './PortfolioPage'
import { ClassDetailPage, ClassesPage } from './CatalogPages'
import { AssignmentPage } from './AssignmentPage'
import { MePage } from './MemberPages'
import { SlugProfileView } from './ProfileViews'
import { BottomNav } from './BottomNav'
import './App.css'

export default function App() {
  // 旧 /works 链接收口到班级页：先在地址栏改写，再按现行路由渲染。
  if (window.location.pathname.replace(/\/+$/, '') === '/works') {
    window.history.replaceState(null, '', '/classes/')
  }
  const [route, setRoute] = useState<Route>(() => parseRoute(window.location.pathname))

  useEffect(() => {
    const onPop = () => {
      setRoute(parseRoute(window.location.pathname))
      window.scrollTo(0, 0)
    }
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

import { routeHref, type Route } from './router'

const TABS: Array<{ route: Extract<Route, { name: 'works' | 'classes' | 'me' }>; label: string; icon: string }> = [
  { route: { name: 'classes' }, label: '班级', icon: '👥' },
  { route: { name: 'works' }, label: '作品', icon: '🗂️' },
  { route: { name: 'me' }, label: '我的', icon: '👤' },
]

/** 微信式底部三 Tab：班级 / 作品 / 我的；压入页不渲染。 */
export function BottomNav({ active }: { active: Route['name'] }) {
  return (
    <nav className="bottomNav" aria-label="主导航">
      {TABS.map((tab) => {
        const current = active === tab.route.name
        return (
          <a
            key={tab.label}
            href={routeHref(tab.route)}
            className={current ? 'navItem active' : 'navItem'}
            aria-current={current ? 'page' : undefined}
          >
            <span className="navIcon" aria-hidden="true">{tab.icon}</span>
            <span>{tab.label}</span>
          </a>
        )
      })}
    </nav>
  )
}

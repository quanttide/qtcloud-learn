export type Route =
  | { name: 'assignments' }
  | { name: 'classes' }
  | { name: 'me' }
  | { name: 'class'; classId: string }
  | { name: 'learner'; learnerSlug: string }
  | { name: 'portfolio'; learnerSlug: string; workSlug: string }

/**
 * 解析 Lite 路由。
 * Tab：/assignments（作业，默认入口）、/classes、/me。
 * 压入页：/classes/<id>/、/learners/<slug>/、/learners/<slug>/portfolios/<work>/。
 * 根路径与未知路径落作业；旧 /works 由 App 改写地址后归到班级（作品清单并入班级页）；
 * 旧 `?learner=` 查询参数不再有专门页面，按现行路由落到作业入口。
 */
export function parseRoute(pathname: string): Route {
  const clean = pathname.replace(/\/+$/, '') || '/'
  if (clean === '/' || clean === '/assignments') return { name: 'assignments' }
  if (clean === '/classes' || clean === '/works') return { name: 'classes' }
  if (clean === '/me') return { name: 'me' }

  const parts = clean
    .split('/')
    .filter(Boolean)
    .map((part) => {
      try {
        return decodeURIComponent(part)
      } catch {
        return part
      }
    })

  if (parts.length === 2 && parts[0] === 'classes') return { name: 'class', classId: parts[1] }
  if (parts.length === 2 && parts[0] === 'learners') {
    return { name: 'learner', learnerSlug: parts[1] }
  }
  if (parts.length === 4 && parts[0] === 'learners' && parts[2] === 'portfolios') {
    return { name: 'portfolio', learnerSlug: parts[1], workSlug: parts[3] }
  }
  return { name: 'assignments' }
}

export function routeHref(route: Route): string {
  switch (route.name) {
    case 'assignments':
      return '/assignments/'
    case 'classes':
      return '/classes/'
    case 'me':
      return '/me/'
    case 'class':
      return `/classes/${encodeURIComponent(route.classId)}/`
    case 'learner':
      return `/learners/${encodeURIComponent(route.learnerSlug)}/`
    case 'portfolio':
      return `/learners/${encodeURIComponent(route.learnerSlug)}/portfolios/${encodeURIComponent(route.workSlug)}/`
  }
}

export function isTabRoute(route: Route): route is Extract<Route, { name: 'assignments' | 'classes' | 'me' }> {
  return route.name === 'assignments' || route.name === 'classes' || route.name === 'me'
}

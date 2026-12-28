export type Route =
  | { name: 'works' }
  | { name: 'classes' }
  | { name: 'me' }
  | { name: 'class'; classId: string }
  | { name: 'learner'; learnerSlug: string }
  | { name: 'portfolio'; learnerSlug: string; workSlug: string }

/**
 * 解析 Lite 路由。
 * Tab：/works、/classes、/me（根路径默认作品清单）。
 * 压入页：/classes/<id>/、/learners/<slug>/、/learners/<slug>/portfolios/<work>/。
 * 未知路径回作品清单；旧 ?learner= 仍由 App 兼容。
 */
export function parseRoute(pathname: string): Route {
  const clean = pathname.replace(/\/+$/, '') || '/'
  if (clean === '/' || clean === '/works') return { name: 'works' }
  if (clean === '/classes') return { name: 'classes' }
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
  return { name: 'works' }
}

export function routeHref(route: Route): string {
  switch (route.name) {
    case 'works':
      return '/works/'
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

export function isTabRoute(route: Route): route is Extract<Route, { name: 'works' | 'classes' | 'me' }> {
  return route.name === 'works' || route.name === 'classes' || route.name === 'me'
}

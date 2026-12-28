export type Route =
  | { name: 'home' }
  | { name: 'learner'; learnerSlug: string }
  | { name: 'portfolio'; learnerSlug: string; workSlug: string }

/** 解析 lite 两级公开路由：/learners/<slug>/ 与 /learners/<slug>/portfolios/<work>/；未知路径回默认档案。 */
export function parseRoute(pathname: string): Route {
  const clean = pathname.replace(/\/+$/, '') || '/'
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
  if (parts.length === 2 && parts[0] === 'learners') {
    return { name: 'learner', learnerSlug: parts[1] }
  }
  if (parts.length === 4 && parts[0] === 'learners' && parts[2] === 'portfolios') {
    return { name: 'portfolio', learnerSlug: parts[1], workSlug: parts[3] }
  }
  return { name: 'home' }
}

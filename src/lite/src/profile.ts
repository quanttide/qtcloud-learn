/**
 * 学习云 Lite 的公开数据层：作品清单、班级、学习者与本机身份选择。
 *
 * 数据来自 provider 公开读接口：`GET /learners`、`GET /classes`、`GET /artifacts`、
 * `GET /learners/{learnerSlug}/portfolios/{workSlug}`。学员尚未有账号，「我的」只在本机选择身份。
 */

export interface Work {
  id: string
  title: string
  note: string
  state: string
  className: string
  classId: string
  learnerId: string
  url: string
  action?: string
  slug?: string
  hostedUrl?: string
  contentKind?: string
  entryPath?: string
  linkStatus?: string
  learnerSlug?: string
  learnerName?: string
}

export interface PublicLearner {
  id: string
  name: string
  badge: string
  bio: string
  slug?: string
}

export interface ClassInfo {
  id: string
  course?: string
  name: string
  status?: string
  start?: string
  apply?: string
  window?: string
  quota?: string
}

export interface PublicProfile {
  learner: PublicLearner
  works: Work[]
}

interface ApiLearner {
  id: string
  name?: string
  badge?: string
  bio?: string
  slug?: string
}

interface ApiClass {
  id: string
  course?: string
  name?: string
  status?: string
  start?: string
  apply?: string
  window?: string
  quota?: string
}

interface ApiArtifact {
  id: string
  learner_id: string
  class_id: string
  class_name?: string
  title: string
  note?: string
  state: string
  url: string
  action?: string
  slug?: string
  hosted_url?: string
  content_kind?: string
  entry_path?: string
  link_status?: string
  learner_slug?: string
  learner_name?: string
}

/** `/portfolios` 与两级档案的公开投影：字段同 ApiArtifact，但不含 note（服务端已裁剪）。 */
type ApiPortfolio = Omit<ApiArtifact, 'note'>

/** 学习云 API 基址：默认走线上网关，可用 VITE_QTCLOUD_LEARN_API_BASE_URL 覆盖 */
export function learnApiBase(): string {
  const fromEnv = import.meta.env.VITE_QTCLOUD_LEARN_API_BASE_URL as string | undefined
  const base = fromEnv && fromEnv.trim() ? fromEnv.trim() : 'https://api.quanttide.com/qtcloud-learn'
  return base.replace(/\/+$/, '')
}

async function getJSON<T>(url: string, what: string, signal?: AbortSignal): Promise<T> {
  const resp = await fetch(url, { signal })
  if (!resp.ok) {
    throw new Error(`加载${what}失败（HTTP ${resp.status}）`)
  }
  return (await resp.json()) as T
}

function workFromApi(artifact: ApiArtifact, learners: ApiLearner[] = []): Work {
  const learner = learners.find((item) => item.id === artifact.learner_id)
  // 新公开投影（/portfolios、两级档案）自带 learner_slug/name；旧 /artifacts 靠 learners join。
  const learnerSlug = artifact.learner_slug ?? learner?.slug
  const learnerName = artifact.learner_name ?? learner?.name
  return {
    id: artifact.id,
    title: artifact.title,
    note: artifact.note ?? '',
    state: artifact.state,
    className: artifact.class_name ?? artifact.class_id,
    classId: artifact.class_id,
    learnerId: artifact.learner_id,
    url: artifact.url,
    ...(artifact.action ? { action: artifact.action } : {}),
    ...(artifact.slug ? { slug: artifact.slug } : {}),
    ...(artifact.hosted_url ? { hostedUrl: artifact.hosted_url } : {}),
    ...(artifact.content_kind ? { contentKind: artifact.content_kind } : {}),
    ...(artifact.entry_path ? { entryPath: artifact.entry_path } : {}),
    ...(artifact.link_status ? { linkStatus: artifact.link_status } : {}),
    ...(learnerSlug ? { learnerSlug } : {}),
    ...(learnerName ? { learnerName } : {}),
  }
}

export async function fetchLearners(signal?: AbortSignal): Promise<PublicLearner[]> {
  const rows = await getJSON<ApiLearner[]>(`${learnApiBase()}/learners`, '学习者', signal)
  return rows.map((learner) => ({
    id: learner.id,
    name: learner.name ?? learner.id,
    badge: learner.badge ?? '',
    bio: learner.bio ?? '',
    ...(learner.slug ? { slug: learner.slug } : {}),
  }))
}

export async function fetchClasses(signal?: AbortSignal): Promise<ClassInfo[]> {
  const rows = await getJSON<ApiClass[]>(`${learnApiBase()}/classes`, '班级', signal)
  return rows.map((row) => ({
    id: row.id,
    name: row.name ?? row.id,
    ...(row.course ? { course: row.course } : {}),
    ...(row.status ? { status: row.status } : {}),
    ...(row.start ? { start: row.start } : {}),
    ...(row.apply ? { apply: row.apply } : {}),
    ...(row.window ? { window: row.window } : {}),
    ...(row.quota ? { quota: row.quota } : {}),
  }))
}

/**
 * 取公开作品集清单（provider beta.1+ 的 `GET /portfolios`）。
 * 响应已含 learner_slug/learner_name 且裁剪内部字段；可选 classId/learnerSlug 过滤。
 * 端点不存在（旧 provider/网关未登记）或请求失败时由调用方决定是否回退。
 */
export async function listPublicPortfolios(
  opts: { classId?: string; learnerSlug?: string; signal?: AbortSignal } = {},
): Promise<Work[]> {
  const params = new URLSearchParams()
  if (opts.classId) params.set('class_id', opts.classId)
  if (opts.learnerSlug) params.set('learner_slug', opts.learnerSlug)
  const qs = params.toString()
  const rows = await getJSON<ApiPortfolio[]>(
    `${learnApiBase()}/portfolios${qs ? `?${qs}` : ''}`,
    '作品集',
    opts.signal,
  )
  return rows.map((row) => workFromApi(row))
}

/**
 * 全部作品：优先用干净的公开 `/portfolios`（无需再拉 /learners join）；
 * 若该端点不可用（404，网关未登记或 provider 尚旧），回退 `/artifacts` + `/learners` join，
 * 保证生产网关路由补齐前页面不空白。
 */
export async function fetchAllWorks(signal?: AbortSignal): Promise<Work[]> {
  try {
    return await listPublicPortfolios({ signal })
  } catch (err) {
    if (err instanceof Error && err.message.includes('HTTP 404')) {
      const [artifacts, learners] = await Promise.all([
        getJSON<ApiArtifact[]>(`${learnApiBase()}/artifacts`, '作品', signal),
        getJSON<ApiLearner[]>(`${learnApiBase()}/learners`, '学习者', signal),
      ])
      return artifacts.map((artifact) => workFromApi(artifact, learners))
    }
    throw err
  }
}

/**
 * 取单个学习者的公开档案。
 *
 * 未指定 learnerId 时，从学习者列表取第一位有公开 slug 的学员，保证旧链接仍有内容；
 * 指定时按 id 读取，对应地址参数 `?learner=<id>`。
 */
export async function fetchProfile(learnerId: string | undefined, signal?: AbortSignal): Promise<PublicProfile> {
  const base = learnApiBase()
  let id = learnerId
  let learner: ApiLearner | undefined
  if (!id) {
    const learners = await getJSON<ApiLearner[]>(`${base}/learners`, '学习者', signal)
    if (learners.length === 0) throw new Error('没有可展示的学习者')
    const first = learners.find((item) => item.slug) ?? learners[0]
    id = first.id
    learner = first
  }
  if (!learner) {
    learner = await getJSON<ApiLearner>(`${base}/learners/${encodeURIComponent(id)}`, '学习者', signal)
  }
  const artifacts = await getJSON<ApiArtifact[]>(
    `${base}/artifacts?learner_id=${encodeURIComponent(id)}`,
    '作品',
    signal,
  )
  return {
    learner: {
      id: learner.id,
      name: learner.name ?? learner.id,
      badge: learner.badge ?? '',
      bio: learner.bio ?? '',
      ...(learner.slug ? { slug: learner.slug } : {}),
    },
    works: artifacts.map((artifact) => workFromApi(artifact)),
  }
}

/** 按公开 learner slug 取档案（/learners/<slug>/）：先由学习者列表解析内部 id，再读档案。 */
export async function fetchProfileBySlug(learnerSlug: string, signal?: AbortSignal): Promise<PublicProfile> {
  const base = learnApiBase()
  const learners = await getJSON<ApiLearner[]>(`${base}/learners`, '学习者', signal)
  const row = learners.find((item) => item.slug === learnerSlug)
  if (!row) throw new Error(`找不到学习者 ${learnerSlug}`)
  return fetchProfile(row.id, signal)
}

/** 按公开两级 slug 取作品档案（/learners/<slug>/portfolios/<work>/）。 */
export async function fetchPortfolio(
  learnerSlug: string,
  workSlug: string,
  signal?: AbortSignal,
): Promise<Work> {
  const base = learnApiBase()
  const raw = await getJSON<ApiArtifact>(
    `${base}/learners/${encodeURIComponent(learnerSlug)}/portfolios/${encodeURIComponent(workSlug)}`,
    '作品档案',
    signal,
  )
  return workFromApi(raw)
}

const IDENTITY_KEY = 'qtcloud-learn.lite.learnerId'

/** 读取本机选择的学员身份；仅用于「我的」Tab，不构成登录或服务端身份。 */
export function getSelectedLearnerId(): string {
  try {
    return window.localStorage.getItem(IDENTITY_KEY) ?? ''
  } catch {
    return ''
  }
}

export function setSelectedLearnerId(id: string): void {
  try {
    if (id) window.localStorage.setItem(IDENTITY_KEY, id)
    else window.localStorage.removeItem(IDENTITY_KEY)
  } catch {
    // 隐私模式等场景下 localStorage 不可用，当前页状态仍可工作。
  }
}

export type { ApiLearner, ApiClass, ApiArtifact }

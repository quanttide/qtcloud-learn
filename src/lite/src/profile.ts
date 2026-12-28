/**
 * 学习者公开档案：一个地址只对应一位学习者。
 *
 * 数据来自学习云 provider 的公开读接口：`GET /learners`、`GET /learners/{id}`、
 * `GET /artifacts?learner_id={id}` 与 `GET /learners/{learnerSlug}/portfolios/{workSlug}`。
 * 公开学员卡只展示公开字段；Learner.note 属内部备注，不在这里呈现。
 */

export interface Work {
  /** 作品标识 */
  id: string
  /** 作品名 */
  title: string
  /** 一句话说明 */
  note: string
  /** 状态文案：自由文本，不是枚举，也不参与公开判定 */
  state: string
  /** 所属班级展示名 */
  className: string
  /** 原始出处地址 */
  url: string
  /** 链接文案，缺省按是否有档案链接决定 */
  action?: string
  /** 作品公开 slug */
  slug?: string
  /** provider 作品内容入口（按请求从 Gitea 读取；不是静态快照） */
  hostedUrl?: string
  /** html / image / video / link */
  contentKind?: string
  /** 仓库内的入口路径 */
  entryPath?: string
  /** 外链健康状态：alive / dead / archived / unknown */
  linkStatus?: string
}

/** 公开学员卡投影：只含公开字段 */
export interface PublicLearner {
  id: string
  name: string
  badge: string
  bio: string
  slug?: string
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

interface ApiArtifact {
  id: string
  learner_id: string
  class_id: string
  class_name?: string
  title: string
  note: string
  state: string
  url: string
  action?: string
  slug?: string
  hosted_url?: string
  content_kind?: string
  entry_path?: string
  link_status?: string
}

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

function workFromApi(artifact: ApiArtifact): Work {
  return {
    id: artifact.id,
    title: artifact.title,
    note: artifact.note,
    state: artifact.state,
    className: artifact.class_name ?? artifact.class_id,
    url: artifact.url,
    ...(artifact.action ? { action: artifact.action } : {}),
    ...(artifact.slug ? { slug: artifact.slug } : {}),
    ...(artifact.hosted_url ? { hostedUrl: artifact.hosted_url } : {}),
    ...(artifact.content_kind ? { contentKind: artifact.content_kind } : {}),
    ...(artifact.entry_path ? { entryPath: artifact.entry_path } : {}),
    ...(artifact.link_status ? { linkStatus: artifact.link_status } : {}),
  }
}

/**
 * 取单个学习者的公开档案。
 *
 * 未指定 learnerId 时，从学习者列表取第一位，保证静态站直接打开也有内容；
 * 指定时按 id 读取，对应地址参数 `?learner=<id>`。
 */
export async function fetchProfile(learnerId: string | undefined, signal?: AbortSignal): Promise<PublicProfile> {
  const base = learnApiBase()
  let id = learnerId
  let learner: ApiLearner | undefined
  if (!id) {
    const learners = await getJSON<ApiLearner[]>(`${base}/learners`, '学习者', signal)
    if (learners.length === 0) {
      throw new Error('没有可展示的学习者')
    }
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
    works: artifacts.map(workFromApi),
  }
}

/** 按公开 learner slug 取档案（/learners/<slug>/）：先由学习者列表解析内部 id，再读档案。 */
export async function fetchProfileBySlug(learnerSlug: string, signal?: AbortSignal): Promise<PublicProfile> {
  const base = learnApiBase()
  const learners = await getJSON<ApiLearner[]>(`${base}/learners`, '学习者', signal)
  const row = learners.find((item) => item.slug === learnerSlug)
  if (!row) {
    throw new Error(`找不到学习者 ${learnerSlug}`)
  }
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

export type { ApiLearner }

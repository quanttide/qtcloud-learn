/**
 * 学习者公开档案：一个地址只对应一位学习者。
 *
 * 数据来自学习云 provider 的公开读接口：`GET /learners/{id}` 与
 * `GET /artifacts?learner_id={id}`。公开学员卡只展示 id / name / badge / bio；
 * Learner.note 属内部备注，不在这里呈现。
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
  /** 作品地址，新窗口打开；站内作品图用 /works/ 开头 */
  url: string
  /** 链接文案，缺省为「打开作品 →」 */
  action?: string
}

/** 公开学员卡投影：只含公开字段 */
export interface PublicLearner {
  id: string
  name: string
  badge: string
  bio: string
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

/**
 * 取单个学习者的公开档案。
 *
 * 未指定 learnerId 时，从学习者列表取第一位，保证静态站直接打开也有内容；
 * 指定时按 id 读取，对应地址参数 `?learner=<id>`。
 */
export async function fetchProfile(learnerId: string | undefined, signal?: AbortSignal): Promise<PublicProfile> {
  const base = learnApiBase()
  let id = learnerId
  if (!id) {
    const learners = await getJSON<ApiLearner[]>(`${base}/learners`, '学习者', signal)
    if (learners.length === 0) {
      throw new Error('没有可展示的学习者')
    }
    id = learners[0].id
  }

  const [learner, artifacts] = await Promise.all([
    getJSON<ApiLearner>(`${base}/learners/${encodeURIComponent(id)}`, '学习者', signal),
    getJSON<ApiArtifact[]>(`${base}/artifacts?learner_id=${encodeURIComponent(id)}`, '作品', signal),
  ])

  return {
    learner: {
      id: learner.id,
      name: learner.name ?? learner.id,
      badge: learner.badge ?? '',
      bio: learner.bio ?? '',
    },
    works: artifacts.map((artifact) => ({
      id: artifact.id,
      title: artifact.title,
      note: artifact.note,
      state: artifact.state,
      className: artifact.class_name ?? artifact.class_id,
      url: artifact.url,
      ...(artifact.action ? { action: artifact.action } : {}),
    })),
  }
}

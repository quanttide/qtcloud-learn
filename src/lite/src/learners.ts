/**
 * 学员与作品模型：页面契约保持不变，数据来自学习云 provider。
 *
 * 学员用真名（署名口径已定，2026-12-07）；作品按班级归类，标签栏按班级与学员双向切换。
 * 数据源：GET /qtcloud-learn/learners + GET /qtcloud-learn/artifacts。
 */

export type ClassName = 'AI编程班' | 'AI创意班'

export type WorkState = '已完成' | '进行中' | '已同步' | '已收录' | '已封版' | '配套材料'

export interface Work {
  /** 作品名 */
  title: string
  /** 一句话说明 */
  note: string
  /** 当前状态（研讨会当天口径） */
  state: WorkState
  /** 所属班级：标签栏按班级筛选用 */
  className: ClassName
  /** 作品地址，新窗口打开；站内作品图用 /works/ 开头 */
  url: string
  /** 链接文案，缺省为「打开作品 →」 */
  action?: string
}

export interface Learner {
  /** 锚点 id：学员卡与标签栏共用 */
  id: string
  /** 学员姓名 */
  name: string
  /** 卡片右上角的作品计数 */
  badge: string
  /** 卡片导语 */
  note: string
  works: Work[]
}

/** 班级标签：保持固定展示顺序，作品里出现的新班级追加在后 */
export const classNames: ClassName[] = ['AI编程班', 'AI创意班']

interface ApiLearner {
  id: string
  name?: string
  badge?: string
  note?: string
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

/** 从学习云加载学员与作品，组装成页面契约的 Learner 数组 */
export async function fetchLearners(signal?: AbortSignal): Promise<Learner[]> {
  const base = learnApiBase()
  const [learnersResp, artifactsResp] = await Promise.all([
    fetch(`${base}/learners`, { signal }),
    fetch(`${base}/artifacts`, { signal }),
  ])
  if (!learnersResp.ok) {
    throw new Error(`加载学员失败（HTTP ${learnersResp.status}）`)
  }
  if (!artifactsResp.ok) {
    throw new Error(`加载作品失败（HTTP ${artifactsResp.status}）`)
  }
  const apiLearners = (await learnersResp.json()) as ApiLearner[]
  const apiArtifacts = (await artifactsResp.json()) as ApiArtifact[]

  const worksByLearner = new Map<string, Work[]>()
  for (const artifact of apiArtifacts) {
    const works = worksByLearner.get(artifact.learner_id) ?? []
    works.push({
      title: artifact.title,
      note: artifact.note,
      state: artifact.state as WorkState,
      className: (artifact.class_name ?? artifact.class_id) as ClassName,
      url: artifact.url,
      ...(artifact.action ? { action: artifact.action } : {}),
    })
    worksByLearner.set(artifact.learner_id, works)
  }

  return apiLearners
    .map((learner) => ({
      id: learner.id,
      name: learner.name ?? learner.id,
      badge: learner.badge ?? '',
      note: learner.note ?? '',
      works: worksByLearner.get(learner.id) ?? [],
    }))
    // 作品合集只展示有作品的学员，忽略学习云里仅用于报名/导入的历史学习者
    .filter((learner) => learner.works.length > 0)
}

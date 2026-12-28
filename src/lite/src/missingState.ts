import type { Work } from './profile'

/** 三类“看不了”的统一说明：原链失效、内容文件缺失、作品文件不完整（缺依赖）。 */
export type MissingKind = 'dead' | 'content_not_found' | 'missing_dependency'

export const MISSING_COPY: Record<MissingKind, string> = {
  dead: '原托管已失效 · 存档待补',
  content_not_found: '作品内容缺失：文件未归档或不完整',
  missing_dependency: '作品文件不完整：缺少依赖模块',
}

/** 从错误里粗判内容 404；真实文件缺失类错误都归到 content_not_found。 */
export function missingKindFromError(error: string): MissingKind | null {
  return /\b404\b/.test(error) ? 'content_not_found' : null
}

/** 作品本身没有托管内容地址时的统一判定：失效链 vs 缺依赖/未归档。 */
export function missingKindOfWork(work: Work): MissingKind | null {
  if (work.linkStatus === 'dead') return 'dead'
  if (!work.hostedUrl && work.contentKind === 'html') return 'missing_dependency'
  return null
}

/** 作品状态配色类名：state 是自由文本，不是枚举。 */
export function stateClass(state: string): string {
  if (state === '配套材料') return 'state info'
  if (state === '进行中') return 'state doing'
  return 'state'
}

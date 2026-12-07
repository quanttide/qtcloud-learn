/**
 * 学员与作品清单：本页的唯一数据源。
 *
 * 署名口径未定——学员一律用代号，真名不入仓；口径定了只改这个文件。
 * 作品链接来自已公开的试玩页与创意课作品页，状态沿用作品研讨会当天的口径，创意课作品补到 2026-12-07 群内反馈。
 */

export type WorkState = '已完成' | '进行中' | '已同步' | '已收录' | '已封版' | '配套材料'

export interface Work {
  /** 作品名 */
  title: string
  /** 一句话说明 */
  note: string
  /** 当前状态（研讨会当天口径） */
  state: WorkState
  /** 作品地址，新窗口打开 */
  url: string
  /** 链接文案，缺省为「打开作品 →」 */
  action?: string
}

export interface Learner {
  /** 锚点 id：导航药丸与学员卡共用 */
  id: string
  /** 署名代号 */
  name: string
  /** 卡片右上角的作品计数 */
  badge: string
  /** 卡片导语 */
  note: string
  works: Work[]
}

export const learners: Learner[] = [
  {
    id: 'learner-a',
    name: '学员 A',
    badge: '5 个游戏 + 1 个视频 + 1 份学习记录',
    note: '从复刻到改造、从游戏到经营看板，完整记录每一步怎么做、遇到什么问题。',
    works: [
      {
        title: '滁州夜市 · 串串摊（复刻版）',
        note: '照官方版复刻上线：7 天经营、定价备货、三段街、周目奖励、吉祥物收集。',
        state: '已完成',
        url: 'https://a0d8cbf05824feedb.app.workbuddy.host/?sharecode=OHGNKPSGWM',
      },
      {
        title: '咖啡店版（加每日随机事件）',
        note: '换背景与 BGM、改时间体系，新增 21 个随机事件与节日特殊订单。',
        state: '已完成',
        url: 'https://ac327c17616cb40c.app.workbuddy.host/?sharecode=OHGNKPSGWM',
      },
      {
        title: '打工人游戏',
        note: '自定玩法与配乐，适配手机端，摸鱼与高压用不同音乐烘托。',
        state: '已完成',
        url: 'https://a1ce713bcef763322.app.workbuddy.host/?sharecode=TKOYFB4NKT',
      },
      {
        title: '宣传册与真人试玩反馈',
        note: '做宣传册和海报，找 3 位真人试玩，收集玩法与 bug 反馈再改进。',
        state: '已完成',
        url: 'https://a1ce713bcef763322.app.workbuddy.host/promo.html?sharecode=TKOYFB4NKT',
      },
      {
        title: '门店经营看板',
        note: '把游戏里的经营界面抽出来，做成店主真会用的门店经营看板。',
        state: '已完成',
        url: 'https://ac327c17616cb40c.app.workbuddy.host/?sharecode=OHGNKPSGWM',
      },
      {
        title: '创意剪辑 · 从一句话到一款能玩的游戏',
        note: '把 AI 编程课一路做下来的经历剪成一条可刷的短视频，按「需求 → 改进意见 → 迭代 → 上线」四步铺开；改版已重发，正在收集读者反馈。',
        state: '进行中',
        url: 'https://ai-coding-course-video.app.workbuddy.host/?sharecode=PPYKEOT23T',
        action: '看视频 →',
      },
      {
        title: '完整学习记录（5 个作品 + 心得）',
        note: '每一步怎么做、遇到什么问题、心得是什么，配套材料。',
        state: '配套材料',
        action: '读学习记录 →',
        url: 'https://mp.weixin.qq.com/s/jMNTSJe1K_UIIzDm7sXpSQ',
      },
    ],
  },
  {
    id: 'learner-b',
    name: '学员 B',
    badge: '1 个游戏',
    note: '串串摊改造：做了一个简单版本请大家试玩，讲师提了机制缺陷后正在修改。',
    works: [
      {
        title: '串串摊改造',
        note: '简单版本已开放试玩反馈，欢迎挑毛病。',
        state: '进行中',
        url: 'https://a647ed4d70be19f19.app.workbuddy.host/?sharecode=VUIGBPXRKN',
      },
    ],
  },
  {
    id: 'learner-c',
    name: '学员 C',
    badge: '1 个游戏',
    note: '滁州夜市 · 串串小摊（改造版），2026-12-04 已同步新链接。',
    works: [
      {
        title: '滁州夜市 · 串串小摊（改造版）',
        note: '改造版，试玩入口已更新为 pages.dev 新链接。',
        state: '已同步',
        url: 'https://chuzhou-night-stall-kza.pages.dev/',
      },
    ],
  },
  {
    id: 'learner-d',
    name: '学员 D',
    badge: '2 个游戏 + 1 个视频',
    note: '滁州夜市系列：一串烟火（三轮经营小摊）与串串摊速玩版 v2.8（3 分钟一局），外加一条讲这游戏怎么做出来的引导视频。',
    works: [
      {
        title: '滁州夜市 · 一串烟火',
        note: '醉翁亭下，摆个串串摊。三轮经营，从慢火试炉到旺火收摊；看清客人要几串，选料、下锅、蘸料、上菜。',
        state: '已收录',
        url: 'https://chuzhou-night-skewers.app.workbuddy.host/?sharecode=ZSCXNMHBX6',
      },
      {
        title: '滁州夜市 · 串串摊（速玩版 v2.8 消息版）',
        note: '军师整周有偏、价牌自己写、消息钱袋、周目无尽与 18 只吉祥物；BGM《西市上头鼓》。',
        state: '已封版',
        url: 'https://tycoon.game.quanttide.com',
      },
      {
        title: '一款游戏是怎么做出来的（引导视频）',
        note: '把课上「一款游戏怎么做出来」的文字提示词做成竖屏引导视频，从真实成品倒推六步复刻一遍；同页还有成品游戏、六条提示词版和宣传册。',
        state: '已完成',
        url: 'https://chuzhou-night-market-comic.app.workbuddy.host/guide.html?sharecode=YLFWORR2NC',
        action: '看引导视频 →',
      },
    ],
  },
  {
    id: 'learner-e',
    name: '学员 E',
    badge: '1 部漫画',
    note: '课上跟着课时 1 的产线走出来的漫画草稿：雨夜没接的电话、隔了一个多月才凑齐的聚餐、女主出差前的那天。',
    works: [
      {
        title: '漫画草稿 · 雨夜、聚餐与出差',
        note: '对话与旁白都压在格子里，按页分块导出成一张长图（1080 × 7299）；生图的手部缺陷还没改掉。',
        state: '已完成',
        url: '/works/learner-e-comic.png',
        action: '看漫画 →',
      },
    ],
  },
]

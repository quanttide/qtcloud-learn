import '@testing-library/jest-dom/vitest'
import { render, screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import App from './App'
import { learners } from './learners'

describe('学员作品合集', () => {
  it('导航药丸逐个对应学员卡锚点', () => {
    render(<App />)

    const pills = within(screen.getByRole('navigation', { name: '作者导航' })).getAllByRole('link')
    expect(pills.map((pill) => pill.textContent)).toEqual(learners.map((l) => l.name))
    expect(pills.map((pill) => pill.getAttribute('href'))).toEqual(learners.map((l) => `#${l.id}`))

    for (const learner of learners) {
      expect(document.getElementById(learner.id)).not.toBeNull()
    }
  })

  it('每张学员卡有代号标题与作品计数', () => {
    render(<App />)

    for (const learner of learners) {
      const card = document.getElementById(learner.id)
      expect(card).not.toBeNull()
      const scope = within(card as HTMLElement)
      expect(scope.getByRole('heading', { level: 2, name: learner.name })).toBeInTheDocument()
      expect(scope.getByText(learner.badge)).toBeInTheDocument()
      expect(scope.getByText(learner.note)).toBeInTheDocument()
    }
  })

  it('作品共 13 件，全部是可外链的 https 地址或站内作品图', () => {
    render(<App />)

    const links = screen
      .getAllByRole('link')
      .filter((link) => (link.textContent ?? '').endsWith('→') && !link.getAttribute('href')?.startsWith('#'))

    expect(links).toHaveLength(13)
    for (const link of links) {
      expect(link.getAttribute('href')).toMatch(/^(https:\/\/|\/works\/)/)
      expect(link).toHaveAttribute('target', '_blank')
      expect(link).toHaveAttribute('rel', 'noopener noreferrer')
    }
  })

  it('状态按研讨会当天口径渲染', () => {
    render(<App />)

    expect(screen.getAllByText('已完成')).toHaveLength(7)
    expect(screen.getAllByText('进行中')).toHaveLength(2)
    expect(screen.getAllByText('已同步')).toHaveLength(1)
    expect(screen.getAllByText('已收录')).toHaveLength(1)
    expect(screen.getAllByText('已封版')).toHaveLength(1)
    expect(screen.getAllByText('配套材料')).toHaveLength(1)
  })

  it('页脚汇总作者数与作品数', () => {
    render(<App />)

    const total = learners.reduce((n, learner) => n + learner.works.length, 0)
    expect(screen.getByText(`共 ${learners.length} 位作者、${total} 件作品。作品信息来自作品试玩页与班级学习记录；视频作品见研讨会纪要。`)).toBeInTheDocument()
  })
})

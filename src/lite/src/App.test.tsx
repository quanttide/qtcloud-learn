import '@testing-library/jest-dom/vitest'
import { fireEvent, render, screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import App from './App'
import { learners } from './learners'

describe('学员作品合集', () => {
  it('学员卡用真名，标签栏按班级与学员两行切换', () => {
    render(<App />)

    const classes = screen.getByRole('group', { name: '按班级切换' })
    expect(within(classes).getAllByRole('button').map((b) => b.textContent)).toEqual([
      '全部',
      'AI编程班',
      'AI创意班',
    ])

    const people = screen.getByRole('group', { name: '按学员切换' })
    expect(within(people).getAllByRole('button').map((b) => b.textContent)).toEqual([
      '全部',
      ...learners.map((learner) => learner.name),
    ])
    expect(learners.map((learner) => learner.name)).not.toContain('学员 A')
  })

  it('每张学员卡有姓名标题、作品计数与导语', () => {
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

  it('作品共 17 件，全部是可外链的 https 地址或站内作品图', () => {
    render(<App />)

    const links = screen
      .getAllByRole('link')
      .filter((link) => (link.textContent ?? '').endsWith('→'))

    expect(links).toHaveLength(17)
    for (const link of links) {
      expect(link.getAttribute('href')).toMatch(/^(https:\/\/|\/works\/)/)
      expect(link).toHaveAttribute('target', '_blank')
      expect(link).toHaveAttribute('rel', 'noopener noreferrer')
    }
  })

  it('状态按研讨会当天口径渲染', () => {
    render(<App />)

    expect(screen.getAllByText('已完成')).toHaveLength(11)
    expect(screen.getAllByText('进行中')).toHaveLength(2)
    expect(screen.getAllByText('已同步')).toHaveLength(1)
    expect(screen.getAllByText('已收录')).toHaveLength(1)
    expect(screen.getAllByText('已封版')).toHaveLength(1)
    expect(screen.getAllByText('配套材料')).toHaveLength(1)
  })

  it('切到创意班只剩创意课作品，切回全部恢复', () => {
    render(<App />)

    fireEvent.click(within(screen.getByRole('group', { name: '按班级切换' })).getByRole('button', { name: 'AI创意班' }))

    expect(screen.getByText('创意剪辑 · 从一句话到一款能玩的游戏')).toBeInTheDocument()
    expect(screen.getAllByText('四格漫画 · 展示，而非告知').length).toBeGreaterThan(0)
    expect(screen.queryByText('滁州夜市 · 串串摊（复刻版）')).not.toBeInTheDocument()
    // 有创意课作品的学员还在，只有编程班作品的学员被隐藏
    expect(document.getElementById('qinyuexin')).not.toBeNull()
    expect(document.getElementById('liuyueyun')).not.toBeNull()
    expect(document.getElementById('kza')).toBeNull()

    fireEvent.click(within(screen.getByRole('group', { name: '按班级切换' })).getByRole('button', { name: '全部' }))
    expect(screen.getByText('滁州夜市 · 串串摊（复刻版）')).toBeInTheDocument()
    expect(screen.getByText('连连看 ONET · 量潮 2.0')).toBeInTheDocument()
  })

  it('两个维度叠加：选学员再选班级只留该学员该班作品', () => {
    render(<App />)

    fireEvent.click(within(screen.getByRole('group', { name: '按学员切换' })).getByRole('button', { name: '李婕菡' }))
    expect(screen.queryByText('四格漫画 · 展示，而非告知')).not.toBeInTheDocument()

    fireEvent.click(within(screen.getByRole('group', { name: '按班级切换' })).getByRole('button', { name: 'AI创意班' }))
    expect(screen.getByText('创意剪辑 · 从一句话到一款能玩的游戏')).toBeInTheDocument()
    expect(screen.queryByText('打工人游戏')).not.toBeInTheDocument()
  })

  it('页脚汇总当前显示与全站数量', () => {
    render(<App />)

    const total = learners.reduce((n, learner) => n + learner.works.length, 0)
    expect(
      screen.getByText(
        `当前显示 ${learners.length} 位作者、${total} 件作品；全站共 ${learners.length} 位作者、${total} 件作品。作品信息来自作品试玩页与班级学习记录。`,
      ),
    ).toBeInTheDocument()
  })
})

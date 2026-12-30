/**
 * 班级成员页面：我的（本人班级、本人提交记录、本人作品）与本班共享资源区
 * （同学作品、学员公开档案与班级进度）。未登录只给登录引导。
 */

import { useEffect, useState } from 'react'
import { clearSession, getToken, getUsername } from './auth'
import { LoginForm } from './LoginForm'
import {
  classShared,
  classAssignments,
  myEnrollments,
  mySubmissions,
  type Assignment,
  type Enrollment,
  type SharedResources,
  type Submission,
} from './memberApi'
import { fetchClasses, fetchLearners, type ClassInfo, type PublicLearner, type Work } from './profile'
import { WorkGrid } from './WorkCard'

function sharedArtifactToWork(artifact: SharedResources['artifacts'][number], learners: PublicLearner[]): Work {
  const learner = learners.find((item) => item.id === artifact.learner_id)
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

/** 我的 Tab：登录后展示本人所在班级、本人提交记录与本人作品；不提供班级管理入口。 */
export function MePage() {
  const [loggedIn, setLoggedIn] = useState(() => getToken() !== '')
  if (!loggedIn) {
    return (
      <div className="tabPage">
        <LoginForm reason="登录后查看本人班级、本人提交记录与本人作品。" onLoggedIn={() => setLoggedIn(true)} />
      </div>
    )
  }
  return (
    <MeBoard
      onLogout={() => {
        clearSession()
        setLoggedIn(false)
      }}
    />
  )
}

function MeBoard({ onLogout }: { onLogout: () => void }) {
  const [enrollments, setEnrollments] = useState<Enrollment[] | null>(null)
  const [submissions, setSubmissions] = useState<Submission[]>([])
  const [assignments, setAssignments] = useState<Record<string, Assignment>>({})
  const [works, setWorks] = useState<Work[]>([])
  const [error, setError] = useState('')

  useEffect(() => {
    const controller = new AbortController()
    const load = async () => {
      try {
        const [myEnrollmentsRows, classes, learners] = await Promise.all([
          myEnrollments(controller.signal),
          fetchClasses(controller.signal),
          fetchLearners(controller.signal),
        ])
        const subs = await mySubmissions(undefined, controller.signal)
        const assignmentMap: Record<string, Assignment> = {}
        const myWorks: Work[] = []
        for (const enrollment of myEnrollmentsRows) {
          const [rows, shared] = await Promise.all([
            classAssignments(enrollment.class_id, controller.signal),
            classShared(enrollment.class_id, controller.signal),
          ])
          for (const row of rows) assignmentMap[row.id] = row
          for (const artifact of shared.artifacts ?? []) {
            if (artifact.learner_id === enrollment.learner_id) {
              myWorks.push(sharedArtifactToWork(artifact, learners))
            }
          }
        }
        if (controller.signal.aborted) return
        setEnrollments(myEnrollmentsRows.map((row) => ({
          ...row,
          name: classNameOf(classes, row.class_id),
        })))
        setSubmissions(subs)
        setAssignments(assignmentMap)
        setWorks(myWorks)
      } catch (err: unknown) {
        if (controller.signal.aborted) return
        const message = err instanceof Error ? err.message : '加载失败'
        if (message.includes('登录已失效')) {
          clearSession()
          onLogout()
          return
        }
        setError(message)
      }
    }
    load()
    return () => controller.abort()
  }, [onLogout])

  if (error !== '') {
    return (
      <div className="tabPage">
        <p className="empty" role="alert">
          {error}
        </p>
      </div>
    )
  }
  if (enrollments === null) return <p className="empty" aria-live="polite">加载中…</p>

  const username = getUsername()

  return (
    <div className="tabPage mePage">
      <section className="heroCard">
        <p className="eyebrow">我的</p>
        <h2>{username !== '' ? username : '学习云账号'}</h2>
        <p className="sub">
          {enrollments.length > 0
            ? `本人所在班级：${enrollments.map((item) => item.name ?? item.class_id).join('、')}`
            : '当前账号还没有本班学籍。'}
        </p>
        <button type="button" className="tab" onClick={onLogout}>
          退出登录
        </button>
      </section>

      <section className="listGroup" aria-label="本人提交记录">
        <div className="groupHead">
          <h3>本人提交记录（{submissions.length}）</h3>
        </div>
        {submissions.length === 0 ? (
          <p className="empty">还没有提交记录。</p>
        ) : (
          <ul className="recordList">
            {submissions.map((sub) => (
              <li key={sub.id}>
                <strong>{assignments[sub.assignment_id]?.title ?? sub.assignment_id}</strong>
                {' · '}
                {sub.url}
                {sub.note ? ` · 备注：${sub.note}` : ''}
                {sub.submitted_at ? ` · ${sub.submitted_at}` : ''}
              </li>
            ))}
          </ul>
        )}
      </section>

      <section className="listGroup" aria-label="我的作品">
        <div className="groupHead">
          <h3>我的作品（{works.length}）</h3>
        </div>
        {works.length === 0 ? <p className="empty">还没有本人作品。</p> : <WorkGrid works={works} />}
      </section>
    </div>
  )
}

function classNameOf(classes: ClassInfo[], classId: string): string {
  return classes.find((item) => item.id === classId)?.name ?? classId
}

/**
 * 本班共享资源区：登录且在本班有学籍时展示同学作品、学员公开档案与班级进度；
 * 其余情况不展示（匿名只看公开内容）。
 */
export function ClassSharedSection({ classId }: { classId: string }) {
  const [shared, setShared] = useState<SharedResources | null>(null)
  const [learners, setLearners] = useState<PublicLearner[]>([])

  useEffect(() => {
    if (getToken() === '') return
    const controller = new AbortController()
    Promise.all([classShared(classId, controller.signal), fetchLearners(controller.signal)])
      .then(([data, learnerRows]) => {
        if (controller.signal.aborted) return
        setShared(data)
        setLearners(learnerRows)
      })
      .catch(() => {
        // 未入班或未登录：回退到公开作品区，不展示共享资源。
      })
    return () => controller.abort()
  }, [classId])

  if (!shared) return null

  const works = (shared.artifacts ?? []).map((artifact) => sharedArtifactToWork(artifact, learners))
  const roster = shared.learners ?? []
  const progress = shared.progress ?? []

  return (
    <div className="sharedSection">
      <section className="listGroup" aria-label="本班学员">
        <div className="groupHead">
          <h3>本班学员（{roster.length}）</h3>
        </div>
        <ul className="rosterList">
          {roster.map((learner) => (
            <li key={learner.id}>
              {learner.slug ? (
                <a href={`/learners/${encodeURIComponent(learner.slug)}/`}>{learner.name}</a>
              ) : (
                learner.name
              )}
              {learner.badge ? ` · ${learner.badge}` : ''}
            </li>
          ))}
        </ul>
      </section>

      <section className="listGroup" aria-label="班级进度">
        <div className="groupHead">
          <h3>班级进度</h3>
        </div>
        {progress.length === 0 ? (
          <p className="empty">本班还没有布置作业。</p>
        ) : (
          <ul className="recordList">
            {progress.map((item) => (
              <li key={item.assignment_id}>
                <strong>{item.title}</strong>
                {` · 已交 ${item.submitted_count} / 名单 ${item.roster_count}`}
                {(item.submitted ?? []).length > 0
                  ? ` · 已交学员：${(item.submitted ?? []).map((s) => s.name).join('、')}`
                  : ''}
              </li>
            ))}
          </ul>
        )}
      </section>

      <section className="listGroup" aria-label="本班作品">
        <div className="groupHead">
          <h3>本班作品（{works.length}）</h3>
        </div>
        {works.length === 0 ? <p className="empty">本班还没有作品。</p> : <WorkGrid works={works} />}
      </section>
    </div>
  )
}

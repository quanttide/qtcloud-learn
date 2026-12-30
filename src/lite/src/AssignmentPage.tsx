/**
 * 作业 Tab（默认入口）：登录学员看到本人在本班的作业、自己交没交、
 * 本班进度（谁交了）与提交表单（提交链接 + 可选备注，可再次提交）。
 * 未登录只给登录引导；没有本班学籍的账号给提示，不给填报入口。
 */

import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { clearSession, getToken } from './auth'
import { LoginForm } from './LoginForm'
import {
  classAssignments,
  classShared,
  myEnrollments,
  mySubmissions,
  submitAssignment,
  type Assignment,
  type Enrollment,
  type ProgressItem,
  type Submission,
} from './memberApi'
import { fetchClasses, type ClassInfo } from './profile'

interface ClassAssignments {
  enrollment: Enrollment
  className: string
  assignments: Assignment[]
  submissions: Submission[]
  progress: ProgressItem[]
}

function classNameOf(classes: ClassInfo[], classId: string): string {
  return classes.find((item) => item.id === classId)?.name ?? classId
}

function latestSubmission(submissions: Submission[], assignmentId: string): Submission | undefined {
  const mine = submissions.filter((sub) => sub.assignment_id === assignmentId)
  if (mine.length === 0) return undefined
  return mine.reduce((latest, cur) =>
    (cur.submitted_at ?? '') >= (latest.submitted_at ?? '') ? cur : latest,
  )
}

export function AssignmentPage() {
  const [loggedIn, setLoggedIn] = useState(() => getToken() !== '')
  if (!loggedIn) {
    return (
      <div className="tabPage">
        <LoginForm reason="登录后查看本人作业并提交。" onLoggedIn={() => setLoggedIn(true)} />
      </div>
    )
  }
  return <AssignmentBoard onLogout={() => setLoggedIn(false)} />
}

function AssignmentBoard({ onLogout }: { onLogout: () => void }) {
  const [data, setData] = useState<ClassAssignments[] | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [reloadKey, setReloadKey] = useState(0)
  const reload = useCallback(() => setReloadKey((k) => k + 1), [])

  useEffect(() => {
    const controller = new AbortController()
    const load = async () => {
      setLoading(true)
      setError('')
      try {
        const [enrollments, classes] = await Promise.all([
          myEnrollments(controller.signal),
          fetchClasses(controller.signal),
        ])
        const rows: ClassAssignments[] = []
        for (const enrollment of enrollments) {
          const [assignments, submissions, shared] = await Promise.all([
            classAssignments(enrollment.class_id, controller.signal),
            mySubmissions(enrollment.class_id, controller.signal),
            classShared(enrollment.class_id, controller.signal),
          ])
          rows.push({
            enrollment,
            className: classNameOf(classes, enrollment.class_id),
            assignments,
            submissions,
            progress: shared.progress ?? [],
          })
        }
        if (controller.signal.aborted) return
        setData(rows)
      } catch (err: unknown) {
        if (controller.signal.aborted) return
        const message = err instanceof Error ? err.message : '加载失败'
        if (message.includes('登录已失效')) {
          clearSession()
          onLogout()
          return
        }
        setError(message)
      } finally {
        if (!controller.signal.aborted) setLoading(false)
      }
    }
    load()
    return () => controller.abort()
  }, [reloadKey, onLogout])

  if (loading && data === null) return <p className="empty" aria-live="polite">加载中…</p>
  if (error !== '') {
    return (
      <div className="tabPage">
        <p className="empty" role="alert">
          {error}{' '}
          <button type="button" className="tab" onClick={reload}>
            重新加载
          </button>
        </p>
      </div>
    )
  }
  if (!data || data.length === 0) {
    return (
      <div className="tabPage">
        <section className="heroCard">
          <p className="eyebrow">作业</p>
          <h2>我的作业</h2>
          <p className="sub">当前账号还没有本班学籍，所以看不到作业。请联系班级管理员把你加入学籍名单。</p>
        </section>
      </div>
    )
  }

  return (
    <div className="tabPage">
      <section className="heroCard">
        <p className="eyebrow">作业</p>
        <h2>我的作业</h2>
        <p className="sub">
          本班作业与我交没交都在这里；填写提交链接和可选备注即可提交，同一份作业可以再次提交，核对按最新一次计。
        </p>
      </section>
      {data.map((row) => (
        <AssignmentGroup key={row.enrollment.class_id} row={row} onSubmitted={reload} />
      ))}
    </div>
  )
}

function AssignmentGroup({ row, onSubmitted }: { row: ClassAssignments; onSubmitted: () => void }) {
  const [message, setMessage] = useState('')
  return (
    <section className="listGroup" aria-label={`${row.className} 作业`}>
      <div className="groupHead">
        <h3>{row.className}</h3>
        <a href={`/classes/${encodeURIComponent(row.enrollment.class_id)}/`}>班级页 →</a>
      </div>
      {message !== '' && <p className="hint" role="status">{message}</p>}
      {row.assignments.length === 0 ? (
        <p className="empty">本班还没有布置作业。</p>
      ) : (
        row.assignments.map((assignment) => {
          const mine = latestSubmission(row.submissions, assignment.id)
          const progress = row.progress.find((item) => item.assignment_id === assignment.id)
          return (
            <AssignmentCard
              key={assignment.id}
              assignment={assignment}
              mine={mine}
              progress={progress}
              onDone={(text) => {
                setMessage(text)
                onSubmitted()
              }}
            />
          )
        })
      )}
    </section>
  )
}

function AssignmentCard({
  assignment,
  mine,
  progress,
  onDone,
}: {
  assignment: Assignment
  mine?: Submission
  progress?: ProgressItem
  onDone: (message: string) => void
}) {
  const [url, setUrl] = useState('')
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const submitted = mine !== undefined

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    if (url.trim() === '') {
      setError('请填写提交链接')
      return
    }
    setBusy(true)
    setError('')
    try {
      await submitAssignment(assignment.id, url.trim(), note.trim())
      setUrl('')
      setNote('')
      onDone(`已提交：${assignment.title}`)
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : '提交失败')
    } finally {
      setBusy(false)
    }
  }

  return (
    <article className="card assignmentCard" aria-label={assignment.title}>
      <div className="cardHead">
        <h4>{assignment.title}</h4>
        <span className={`state ${submitted ? 'info' : 'doing'}`}>{submitted ? '已提交' : '未提交'}</span>
      </div>
      {assignment.brief && <p className="workNote">{assignment.brief}</p>}
      {assignment.due_at && <p className="meta">截止 {assignment.due_at}</p>}
      {submitted && (
        <p className="meta">
          最近一次提交：{mine.url}
          {mine.submitted_at ? `（${mine.submitted_at}）` : ''}
          {mine.note ? ` · 备注：${mine.note}` : ''}
        </p>
      )}
      {progress && (
        <div className="classProgress">
          <p className="meta">
            班级进度：已交 {progress.submitted_count} / 名单 {progress.roster_count}
          </p>
          {(progress.submitted ?? []).length > 0 && (
            <p className="meta">
              已交学员：{(progress.submitted ?? []).map((item) => item.name).join('、')}
            </p>
          )}
        </div>
      )}
      <form className="submitForm" onSubmit={submit}>
        <input
          aria-label={`${assignment.title} 提交链接`}
          placeholder="提交链接（如作品地址）"
          value={url}
          onChange={(e) => setUrl(e.target.value)}
        />
        <input
          aria-label={`${assignment.title} 备注`}
          placeholder="备注（选填）"
          value={note}
          onChange={(e) => setNote(e.target.value)}
        />
        <button type="submit" className="go" disabled={busy}>
          {busy ? '提交中…' : submitted ? '再次提交' : '提交作业'}
        </button>
      </form>
      {error !== '' && (
        <p className="errorText" role="alert">
          {error}
        </p>
      )}
    </article>
  )
}

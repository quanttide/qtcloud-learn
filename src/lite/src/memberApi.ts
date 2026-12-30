/**
 * 班级成员访问与本人提交：登录后按登录身份读写 provider 的班级共享资源、
 * 本人学籍、本班作业、本人提交记录与本人提交表单。
 *
 * 身份由 token 决定（服务端把账号对应到学习者）；请求体不传 learner_id。
 */

import { getToken } from './auth'
import { learnApiBase } from './profile'

export interface Enrollment {
  id: string
  class_id: string
  learner_id: string
  username?: string
  name?: string
}

export interface Assignment {
  id: string
  class_id: string
  title: string
  brief?: string
  due_at?: string
  status?: string
}

export interface Submission {
  id: string
  assignment_id: string
  class_id: string
  learner_id: string
  url?: string
  note?: string
  submitted_at?: string
  source?: string
}

export interface SharedArtifact {
  id: string
  learner_id: string
  learner_slug?: string
  learner_name?: string
  class_id: string
  class_name?: string
  title: string
  note?: string
  state: string
  url: string
  action?: string
  slug?: string
  content_kind?: string
  hosted_url?: string
  entry_path?: string
  link_status?: string
}

export interface SharedLearner {
  id: string
  name: string
  badge?: string
  bio?: string
  slug?: string
}

export interface ProgressItem {
  assignment_id: string
  title: string
  submitted_count: number
  roster_count: number
  submitted?: Array<{ learner_id: string; name: string }>
}

export interface SharedResources {
  class_id: string
  artifacts: SharedArtifact[]
  learners: SharedLearner[]
  progress: ProgressItem[]
}

export class MemberApiError extends Error {
  status: number
  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }
}

function authHeaders(json = false): Record<string, string> {
  const token = getToken()
  return {
    ...(json ? { 'Content-Type': 'application/json' } : {}),
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
  }
}

async function apiError(resp: Response): Promise<MemberApiError> {
  if (resp.status === 401) return new MemberApiError('登录已失效，请重新登录', 401)
  if (resp.status === 403) return new MemberApiError('没有本班访问权限', 403)
  let message = `请求失败（HTTP ${resp.status}）`
  try {
    const data = (await resp.json()) as { error?: { message?: string; code?: string } }
    const detail = data.error?.message ?? data.error?.code
    if (detail) message = detail
  } catch {
    // 保留状态码文案。
  }
  return new MemberApiError(message, resp.status)
}

async function getJSON<T>(path: string, signal?: AbortSignal): Promise<T> {
  const resp = await fetch(`${learnApiBase()}${path}`, { headers: authHeaders(), signal })
  if (!resp.ok) throw await apiError(resp)
  return (await resp.json()) as T
}

/** 我的学籍（本人所在班级）。GET /enrollments */
export async function myEnrollments(signal?: AbortSignal): Promise<Enrollment[]> {
  const data = await getJSON<{ enrollments?: Enrollment[] }>('/enrollments', signal)
  return data.enrollments ?? []
}

/** 本班共享资源：同学作品、学员公开档案与班级进度。GET /classes/{id}/shared */
export function classShared(classId: string, signal?: AbortSignal): Promise<SharedResources> {
  return getJSON<SharedResources>(`/classes/${encodeURIComponent(classId)}/shared`, signal)
}

/** 本班作业列表。GET /classes/{id}/assignments */
export function classAssignments(classId: string, signal?: AbortSignal): Promise<Assignment[]> {
  return getJSON<Assignment[]>(`/classes/${encodeURIComponent(classId)}/assignments`, signal)
}

/** 我的提交记录（可按班级过滤）。GET /me/submissions */
export async function mySubmissions(classId?: string, signal?: AbortSignal): Promise<Submission[]> {
  const qs = classId ? `?class_id=${encodeURIComponent(classId)}` : ''
  const rows = await getJSON<Submission[]>(`/me/submissions${qs}`, signal)
  return Array.isArray(rows) ? rows : []
}

/** 本人提交作业（链接与可选备注，可再次提交）。POST /assignments/{id}/submissions */
export async function submitAssignment(
  assignmentId: string,
  url: string,
  note = '',
): Promise<Submission> {
  const resp = await fetch(
    `${learnApiBase()}/assignments/${encodeURIComponent(assignmentId)}/submissions`,
    {
      method: 'POST',
      headers: authHeaders(true),
      body: JSON.stringify({ url, note }),
    },
  )
  if (!resp.ok) throw await apiError(resp)
  return (await resp.json()) as Submission
}

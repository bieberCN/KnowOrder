/**
 * KnowOrder 学生端 API 封装
 * 已上线接口直接复用 campusAPI / examAPI；P2-P4 未就绪接口统一走 tolerate404：
 * 后端 404 时返回 { ready:false }，页面据此渲染"该模块后端部署中"空状态，绝不抛错崩溃。
 */
import { get, post } from '@/utils/request'
import { campusAPI, type CampusCourse, type CampusLibrary, type CampusFile } from '@/api/campus'
import { examAPI, type Exam, type Attempt } from '@/api/exams'

const base = '/api/v1/campus'

/** 后端尚未部署的模块：统一返回该哨兵对象 */
export interface NotReady { ready: false }
export type Maybe<T> = T | NotReady
export const isNotReady = (v: unknown): v is NotReady =>
  !!v && typeof v === 'object' && (v as NotReady).ready === false

function is404(e: unknown): boolean {
  const status = (e as any)?.status ?? (e as any)?.$httpStatus ?? (e as any)?.response?.status
  return status === 404 || status === 501
}

/** 请求成功则解包 {success,data}；404/501 视为接口未部署，返回 {ready:false}；其余错误照常抛出 */
export async function tolerate404<T>(p: Promise<any>): Promise<Maybe<T>> {
  try {
    const r = await p
    if (r && typeof r === 'object' && 'success' in r && r.success === false) {
      throw Object.assign(new Error(r.message || '操作未完成'), { status: 400 })
    }
    const data = r && typeof r === 'object' && 'data' in r ? r.data : r
    return data as T
  } catch (e) {
    if (is404(e)) return { ready: false }
    throw e
  }
}

export interface ScheduleSlot {
  id?: string
  course_id?: string
  course_name?: string
  name?: string
  weekday: number // 1=周一 … 7=周日
  start_section: number
  end_section: number
  weeks?: string
  location?: string
  teacher_name?: string
  remark?: string
}

/** 兼容后端多种字段命名，规整为 ScheduleSlot（无法定位到星期与节次的记录被丢弃） */
export function normalizeSchedules(raw: any[]): ScheduleSlot[] {
  const out: ScheduleSlot[] = []
  for (const item of Array.isArray(raw) ? raw : []) {
    if (!item || typeof item !== 'object') continue
    let weekday = Number(item.weekday ?? item.day_of_week ?? item.weekday_index ?? 0)
    let start = Number(item.start_section ?? item.start ?? 0)
    let end = Number(item.end_section ?? item.end ?? 0)
    const section = typeof item.section === 'string' ? item.section : ''
    if ((!start || !end) && section) {
      const m = section.match(/(\d+)\s*[-–~]\s*(\d+)/)
      if (m) { start = Number(m[1]); end = Number(m[2]) }
    }
    if (!(weekday >= 1 && weekday <= 7)) continue
    if (!start) continue
    out.push({
      ...item,
      weekday,
      start_section: start,
      end_section: end || start,
    })
  }
  return out
}

export interface GradeRow {
  course_id?: string
  course_name?: string
  course_code?: string
  term?: string
  semester?: string
  kind?: string
  type?: string
  name?: string
  score?: number | string
  grade?: number | string
  credit?: number
  passed?: boolean
  created_at?: string
  remark?: string
}

export interface CreditSummary {
  earned?: number
  required?: number
  gpa?: number
  rows?: GradeRow[]
  [key: string]: unknown
}

export interface ThesisTopic {
  id?: string
  title?: string
  name?: string
  direction?: string
  status?: string
  stage?: string
  advisor_name?: string
  supervisor?: string
  submitted_at?: string
  updated_at?: string
  created_at?: string
  remark?: string
}

export const studentAPI = {
  // —— 身份与课程（已上线）——
  me: campusAPI.me,
  courses: campusAPI.courses,
  course: campusAPI.course,

  // —— 考试（已上线）——
  courseExams: examAPI.list,
  examDetail: examAPI.detail,
  startExam: examAPI.start,
  saveAttempt: (examId: string, answers: Record<string, string>) =>
    examAPI.saveAnswers(examId, answers, false),
  submitExam: (examId: string, answers: Record<string, string>) =>
    examAPI.saveAnswers(examId, answers, true),
  wrongQuestions: examAPI.wrong,

  // —— 课程资料（已上线）——
  libraries: (courseId?: string) => campusAPI.libraries(courseId),
  libraryFiles: campusAPI.files,
  download: campusAPI.download,

  // —— P2-P4 排课（未就绪容错）——
  schedules: () => tolerate404<ScheduleSlot[]>(get(`${base}/me/schedules`)),
  courseSchedules: (courseId: string) =>
    tolerate404<ScheduleSlot[]>(get(`${base}/courses/${encodeURIComponent(courseId)}/schedules`)),

  // —— P2 成绩 / 学分（未就绪容错）——
  grades: () => tolerate404<GradeRow[]>(get(`${base}/me/grades`)),
  credits: () => tolerate404<CreditSummary>(get(`${base}/me/credits`)),

  // —— P4 毕业设计（未就绪容错）——
  thesisMine: () => tolerate404<ThesisTopic[]>(get(`${base}/thesis?mine=1`)),
  submitThesis: (v: { title: string; direction?: string; abstract?: string; supervisor_hint?: string }) =>
    tolerate404<ThesisTopic>(post(`${base}/thesis`, v)),
}

export type { CampusCourse, CampusLibrary, CampusFile, Exam, Attempt }

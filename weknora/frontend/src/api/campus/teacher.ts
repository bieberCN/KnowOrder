/**
 * KnowOrder 教师端 API 封装
 * 已上线接口复用 campusAPI / examAPI；成绩册等 P2 接口走 tolerate404（404 → {ready:false}）。
 */
import { get, post } from '@/utils/request'
import { campusAPI, type CampusCourse, type CampusLibrary, type CampusFile } from '@/api/campus'
import { examAPI, type Exam, type Attempt } from '@/api/exams'
import { tolerate404, normalizeSchedules, isNotReady, type Maybe, type ScheduleSlot } from './student'

const base = '/api/v1/campus'

export interface GradebookRow {
  student_id?: string
  student_no?: string
  name?: string
  real_name?: string
  email?: string
  attendance?: number | string
  regular?: number | string
  midterm?: number | string
  final?: number | string
  total?: number | string
  score?: number | string
  status?: string // draft=待提交 submitted=待教务审核 approved=已审核
  updated_at?: string
  remark?: string
  [key: string]: unknown
}

export const teacherAPI = {
  // —— 课程与成员（已上线）——
  courses: campusAPI.courses,
  course: campusAPI.course,
  members: campusAPI.members,

  // —— 考试（已上线）——
  courseExams: examAPI.list,
  examDetail: examAPI.detail,
  examAttempts: examAPI.attempts,
  gradeAttempt: examAPI.grade,
  saveExam: examAPI.save,
  examAction: examAPI.action,

  // —— 课程知识库（已上线）——
  libraries: (courseId?: string) => campusAPI.libraries(courseId),
  libraryFiles: campusAPI.files,
  createLibrary: campusAPI.createLibrary,
  upload: campusAPI.upload,
  publishFile: campusAPI.publish,
  download: campusAPI.download,

  // —— P2 排课（未就绪容错）——
  schedules: () => tolerate404<ScheduleSlot[]>(get(`${base}/me/schedules`)),
  courseSchedules: (courseId: string) =>
    tolerate404<ScheduleSlot[]>(get(`${base}/courses/${encodeURIComponent(courseId)}/schedules`)),

  // —— P2 成绩册（未就绪容错）——
  gradebook: (courseId: string) =>
    tolerate404<GradebookRow[]>(get(`${base}/courses/${encodeURIComponent(courseId)}/gradebook`)),
  /** 提交成绩册至教务审核；后端未就绪时返回 {ready:false}，页面给出部署中提示 */
  submitGradebook: (courseId: string) =>
    tolerate404<unknown>(post(`${base}/courses/${encodeURIComponent(courseId)}/gradebook/submit`, {})),
}

export { normalizeSchedules, isNotReady }
export type { Maybe, ScheduleSlot, CampusCourse, CampusLibrary, CampusFile, Exam, Attempt }

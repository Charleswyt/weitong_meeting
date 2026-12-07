import { del, get, post, put, type ApiResponse } from '@/utils/request'

// ============ 培训课堂 ============
// 课程（老师建）→ 课节（每节一场预约会议）→ 签到 / 作业。字段与 backend/api/v1/classroom.go 一一对应。

export type ClassRole = 'teacher' | 'student'
export type LessonState = 'upcoming' | 'live' | 'finished' | 'canceled'
export type CheckinStatus = 'present' | 'late' | 'leave' | 'absent'

export interface ClassLessonVo {
  id: number
  courseId: number
  courseTitle: string
  title: string
  /** 课节背后那场会议的 id，入会走 /meeting/pre/:id */
  meetingId: number
  meetingNo: string
  startTime: string
  endTime: string
  durationMinutes: number
  state: LessonState
  role: ClassRole
  checkinOpen: boolean
  checkinUntil?: string
  /** 学员视角：没签到时为空串 */
  myCheckin?: CheckinStatus | ''
  total: number
  present: number
  late: number
  leave: number
}

export interface ClassStudentVo {
  userId: number
  displayName: string
  username: string
  avatar?: string
}

export interface ClassCheckinRowVo {
  userId: number
  displayName: string
  status: CheckinStatus
  checkedAt?: string
}

export interface ClassLessonDetailRes {
  lesson: ClassLessonVo
  checkins: ClassCheckinRowVo[]
}

export interface ClassHomeworkVo {
  id: number
  courseId: number
  courseTitle: string
  lessonId: number
  lessonTitle?: string
  title: string
  content: string
  dueTime: string
  fullScore: number
  createdAt: string
  overdue: boolean
  submitted: number
  total: number
  graded: number
  myStatus?: 'none' | 'submitted' | 'graded'
  myScore?: number
}

export interface ClassSubmissionVo {
  userId: number
  displayName: string
  content: string
  submittedAt?: string
  late: boolean
  score?: number
  comment?: string
  gradedAt?: string
  status: 'none' | 'submitted' | 'graded'
}

export interface ClassHomeworkDetailRes {
  homework: ClassHomeworkVo
  role: ClassRole
  submissions: ClassSubmissionVo[]
}

export interface ClassCourseVo {
  id: number
  title: string
  description: string
  teacherId: number
  teacherName: string
  role: ClassRole
  status: 'active' | 'archived'
  remindMin: number
  endRemindMin: number
  lateMin: number
  studentCount: number
  lessonCount: number
  finishedLessons: number
  nextLesson?: ClassLessonVo
  pendingHomework: number
  createdAt: string
}

export interface ClassCourseDetailRes {
  course: ClassCourseVo
  students: ClassStudentVo[]
  lessons: ClassLessonVo[]
  homework: ClassHomeworkVo[]
}

export interface ClassLessonInput {
  title?: string
  /** YYYY-MM-DD HH:mm:ss */
  startTime: string
  durationMinutes: number
}

export interface ClassCourseCreateReq {
  title: string
  description?: string
  studentIds: number[]
  remindMin?: number
  endRemindMin?: number
  lateMin?: number
  cloudRecord?: boolean
  lessons: ClassLessonInput[]
}

export interface ClassCourseCreateRes {
  course: ClassCourseVo
  lessons: ClassLessonVo[]
  /** 个别课节建会失败时的逐条原因；其余课节已正常建好 */
  failed?: string[]
}

export interface ClassContextRes {
  isClass: boolean
  role?: ClassRole
  lesson?: ClassLessonVo
  pendingHomework: number
  remindMin: number
  endRemindMin: number
}

export interface ClassReminderVo {
  key: string
  kind:
    | 'lesson_start'
    | 'lesson_live'
    | 'lesson_end'
    | 'checkin_open'
    | 'homework_new'
    | 'homework_due'
    | 'homework_graded'
  title: string
  message: string
  lessonId?: number
  meetingId?: number
  courseId?: number
  homeworkId?: number
}

/** 会中 WS 帧：`type: 'class'`，data.action 区分事件。 */
export interface ClassWsEvent {
  action: 'checkin_open' | 'checkin_close' | 'checkin_update' | 'homework_new' | string
  lessonId?: number
  until?: string
  userId?: number
  status?: CheckinStatus
  homeworkId?: number
  title?: string
  dueTime?: string
}

const B = '/api/v1/classes'

/** request 的信封里只取 data；失败时拦截器已弹提示并 reject。 */
async function d<T>(p: Promise<ApiResponse<T>>): Promise<T> {
  return (await p).data as T
}

export const listCourses = () => d(get<ClassCourseVo[]>(`${B}/courses`)).then((r) => r || [])
export const createCourse = (data: ClassCourseCreateReq) => d(post<ClassCourseCreateRes>(`${B}/courses`, data))
export const getCourse = (id: number) => d(get<ClassCourseDetailRes>(`${B}/courses/${id}`))
export const updateCourse = (
  id: number,
  data: { title: string; description?: string; remindMin: number; endRemindMin: number; lateMin: number },
) => d(put(`${B}/courses/${id}`, data))
export const archiveCourse = (id: number) => d(post(`${B}/courses/${id}/archive`))
export const addStudents = (id: number, studentIds: number[]) => d(post(`${B}/courses/${id}/students`, { studentIds }))
export const removeStudent = (id: number, userId: number) => d(del(`${B}/courses/${id}/students/${userId}`))

export const addLessons = (id: number, data: { cloudRecord?: boolean; lessons: ClassLessonInput[] }) =>
  d(post<{ lessons: ClassLessonVo[]; failed?: string[] }>(`${B}/courses/${id}/lessons`, data))
export const updateLesson = (id: number, data: ClassLessonInput) => d(put<ClassLessonVo>(`${B}/lessons/${id}`, data))
export const cancelLesson = (id: number) => d(post(`${B}/lessons/${id}/cancel`))
export const getLesson = (id: number) => d(get<ClassLessonDetailRes>(`${B}/lessons/${id}`))
export const getSchedule = (from?: string, to?: string) =>
  d(get<ClassLessonVo[]>(`${B}/schedule`, { params: { from, to } })).then((r) => r || [])
export const getClassByMeeting = (meetingId: number) =>
  d(get<ClassContextRes>(`${B}/by-meeting/${meetingId}`, { silent: true }))

export const openCheckin = (lessonId: number, minutes: number) =>
  d(post<ClassLessonVo>(`${B}/lessons/${lessonId}/checkin/open`, { minutes }))
export const closeCheckin = (lessonId: number) => d(post<ClassLessonVo>(`${B}/lessons/${lessonId}/checkin/close`))
export const checkin = (lessonId: number) => d(post<{ status: CheckinStatus }>(`${B}/lessons/${lessonId}/checkin`))
export const markCheckin = (lessonId: number, userId: number, status: CheckinStatus) =>
  d(put(`${B}/lessons/${lessonId}/checkin/${userId}`, { status }))

export const publishHomework = (
  courseId: number,
  data: { lessonId?: number; title: string; content: string; dueTime: string; fullScore?: number },
) => d(post<ClassHomeworkVo>(`${B}/courses/${courseId}/homework`, data))
export const getHomework = (id: number) => d(get<ClassHomeworkDetailRes>(`${B}/homework/${id}`))
export const deleteHomework = (id: number) => d(del(`${B}/homework/${id}`))
export const submitHomework = (id: number, content: string) => d(post(`${B}/homework/${id}/submit`, { content }))
export const gradeHomework = (id: number, userId: number, score: number, comment: string) =>
  d(put(`${B}/homework/${id}/grade/${userId}`, { score, comment }))

export const listClassReminders = () =>
  d(get<ClassReminderVo[]>(`${B}/reminders`, { silent: true })).then((r) => r || [])
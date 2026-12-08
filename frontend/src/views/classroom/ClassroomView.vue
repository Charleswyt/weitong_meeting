<template>
  <div class="cr-page">
    <div class="cr-topbar">
      <div class="cr-title">
        <button type="button" class="cr-back" aria-label="返回首页" @click="router.push('/')"><i class="ri-arrow-left-s-line" /></button>
        <i class="ri-graduation-cap-line cr-title-ico" />
        <span class="cr-title-text">培训课堂</span>
      </div>
      <button type="button" class="cls-btn" @click="openCreate"><i class="ri-add-line" />新建课程</button>
    </div>

    <!-- 下一节课 -->
    <div v-if="nextLesson" class="cr-next" :class="{ live: nextLesson.state === 'live' }">
      <div class="cr-next-info">
        <div class="cr-next-tag">{{ nextLesson.state === 'live' ? '正在上课' : '下一节课' }}</div>
        <div class="cr-next-title">{{ nextLesson.courseTitle }} · {{ nextLesson.title }}</div>
        <div class="cr-next-sub">
          {{ dayHeading(lessonDayKey(nextLesson)) }} {{ lessonRange(nextLesson) }}
          <template v-if="nextLesson.state === 'upcoming' && untilText(nextLesson.startTime, now)">
            · {{ untilText(nextLesson.startTime, now) }}开课
          </template>
          <template v-if="nextLesson.state === 'live'"> · 距下课 {{ clock(new Date(nextLesson.endTime).getTime() - now) }}</template>
        </div>
      </div>
      <div class="cr-next-act">
        <button
          v-if="nextLesson.role === 'student' && nextLesson.checkinOpen && !nextLesson.myCheckin"
          type="button"
          class="cls-btn cr-next-sign"
          @click="doCheckin(nextLesson)"
        >
          <i class="ri-checkbox-circle-line" />立即签到
        </button>
        <button type="button" class="cls-btn cr-next-enter" @click="enter(nextLesson)">
          <i class="ri-video-on-line" />{{ nextLesson.role === 'teacher' && nextLesson.state !== 'live' ? '开始上课' : '进入课堂' }}
        </button>
      </div>
    </div>

    <div class="cr-tabs">
      <button type="button" class="cr-tab" :class="{ on: tab === 'schedule' }" @click="tab = 'schedule'">课表</button>
      <button type="button" class="cr-tab" :class="{ on: tab === 'courses' }" @click="tab = 'courses'">
        我的课程<em v-if="courses.length">{{ courses.length }}</em>
      </button>
    </div>

    <!-- 课表 -->
    <div v-if="tab === 'schedule'" class="cr-body">
      <div class="cr-week-bar">
        <button type="button" class="cr-nav" aria-label="上一周" @click="shiftWeek(-1)"><i class="ri-arrow-left-s-line" /></button>
        <span class="cr-week-label">{{ weekLabel }}</span>
        <button type="button" class="cr-nav" aria-label="下一周" @click="shiftWeek(1)"><i class="ri-arrow-right-s-line" /></button>
        <button type="button" class="cls-btn cls-btn-ghost cls-btn-sm" @click="goToday">今天</button>
        <span class="cr-week-sum">本周 {{ weekLessons.length }} 节课</span>
      </div>
      <div class="cr-week">
        <button
          v-for="d in weekDays"
          :key="d.key"
          type="button"
          class="cr-day"
          :class="{ on: d.key === selectedDay, today: d.key === today }"
          @click="selectedDay = d.key"
        >
          <span class="cr-day-w">{{ d.week }}</span>
          <b>{{ d.day }}</b>
          <i v-if="d.count" class="cr-day-dot">{{ d.count }}</i>
        </button>
      </div>

      <div class="cr-list">
        <div v-if="loadingSchedule && !weekLessons.length" class="cls-empty">加载中…</div>
        <template v-else-if="dayLessons.length">
          <LessonCard
            v-for="l in dayLessons"
            :key="l.id"
            :lesson="l"
            :now="now"
            show-course
            @enter="enter"
            @checkin="doCheckin"
            @attendance="openAttendance"
          />
        </template>
        <div v-else class="cls-empty">
          <i class="ri-calendar-line cr-empty-ico" />
          <div>{{ dayHeading(selectedDay) }}没有课</div>
          <div v-if="!courses.length" class="cr-empty-hint">还没有课程。点右上角「新建课程」给学员排课，或等老师把你加进课程。</div>
        </div>
      </div>
    </div>

    <!-- 我的课程 -->
    <div v-else class="cr-body">
      <div v-if="loadingCourses && !courses.length" class="cls-empty">加载中…</div>
      <div v-else-if="courses.length" class="cr-courses">
        <div v-for="c in courses" :key="c.id" class="cr-course" @click="openCourse(c.id)">
          <div class="cr-course-head">
            <span class="cr-course-name">{{ c.title }}</span>
            <span class="cls-chip" :class="c.role">{{ c.role === 'teacher' ? '我教的课' : '我上的课' }}</span>
            <span v-if="c.status === 'archived'" class="cls-chip finished">已结课</span>
          </div>
          <div class="cr-course-desc">{{ c.description || (c.role === 'student' ? `授课老师：${c.teacherName}` : '暂无简介') }}</div>
          <div class="cr-course-stats">
            <span><i class="ri-team-line" />{{ c.studentCount }} 名学员</span>
            <span><i class="ri-calendar-check-line" />{{ c.finishedLessons }}/{{ c.lessonCount }} 节</span>
            <span v-if="c.pendingHomework" class="cr-pending">
              <i class="ri-edit-box-line" />{{ c.role === 'teacher' ? `${c.pendingHomework} 份待批改` : `${c.pendingHomework} 项作业未交` }}
            </span>
          </div>
          <div class="cr-course-bar"><i :style="{ width: progress(c) + '%' }" /></div>
          <div class="cr-course-next">
            <template v-if="c.nextLesson">
              <i class="ri-time-line" />下一节：{{ dayHeading(lessonDayKey(c.nextLesson)) }} {{ lessonRange(c.nextLesson) }}
            </template>
            <template v-else>暂无待上课节</template>
          </div>
        </div>
      </div>
      <div v-else class="cls-empty">
        <i class="ri-graduation-cap-line cr-empty-ico" />
        <div>还没有课程</div>
        <button type="button" class="cls-btn cr-empty-btn" @click="openCreate"><i class="ri-add-line" />新建课程</button>
      </div>
    </div>

    <CourseDialog v-model="showCreate" @saved="onCreated" />
    <AttendanceDialog v-model="showAttendance" :lesson-id="attendanceLessonId" @changed="reload" />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import LessonCard from '@/components/classroom/LessonCard.vue'
import CourseDialog from '@/components/classroom/CourseDialog.vue'
import AttendanceDialog from '@/components/classroom/AttendanceDialog.vue'
import { checkin, getSchedule, listCourses, type ClassCourseVo, type ClassLessonVo } from '@/api/classroom'
import { enterLesson } from '@/utils/classEnter'
import { businessDayKey } from '@/utils/time'
import {
  addDaysKey,
  checkinLabel,
  clock,
  dayHeading,
  lessonDayKey,
  lessonRange,
  todayKey,
  untilText,
  weekKeys,
} from '@/utils/classroom'

const router = useRouter()
const tab = ref<'schedule' | 'courses'>('schedule')
const courses = ref<ClassCourseVo[]>([])
const weekLessons = ref<ClassLessonVo[]>([])
const loadingCourses = ref(false)
const loadingSchedule = ref(false)
const showCreate = ref(false)
const showAttendance = ref(false)
const attendanceLessonId = ref<number | null>(null)
const now = ref(Date.now())
let tick: ReturnType<typeof setInterval> | null = null
let poll: ReturnType<typeof setInterval> | null = null

const today = ref(todayKey())
const anchor = ref(today.value)
const selectedDay = ref(today.value)

const weekDays = computed(() => {
  const counts = new Map<string, number>()
  for (const l of weekLessons.value) {
    if (l.state === 'canceled') continue
    const k = lessonDayKey(l)
    counts.set(k, (counts.get(k) || 0) + 1)
  }
  const labels = ['一', '二', '三', '四', '五', '六', '日']
  return weekKeys(anchor.value).map((key, i) => ({
    key,
    week: `周${labels[i]}`,
    day: Number(key.slice(8)),
    count: counts.get(key) || 0,
  }))
})
const weekLabel = computed(() => {
  const ks = weekKeys(anchor.value)
  if (!ks.length) return ''
  const f = (k: string) => `${Number(k.slice(5, 7))}月${Number(k.slice(8))}日`
  return `${f(ks[0])} – ${f(ks[6])}`
})
const dayLessons = computed(() =>
  weekLessons.value.filter((l) => lessonDayKey(l) === selectedDay.value).sort((a, b) => a.startTime.localeCompare(b.startTime)),
)

// 「下一节课」：正在上的优先，其次最近的一节未开始的（取自各课程的 nextLesson）。
const nextLesson = computed<ClassLessonVo | null>(() => {
  const all = courses.value.filter((c) => c.status === 'active' && c.nextLesson).map((c) => c.nextLesson!) 
  if (!all.length) return null
  const live = all.find((l) => l.state === 'live')
  if (live) return live
  return [...all].filter((l) => l.state === 'upcoming').sort((a, b) => a.startTime.localeCompare(b.startTime))[0] || null
})

function progress(c: ClassCourseVo) {
  return c.lessonCount ? Math.round((c.finishedLessons / c.lessonCount) * 100) : 0
}

async function loadSchedule() {
  const ks = weekKeys(anchor.value)
  if (!ks.length) return
  loadingSchedule.value = true
  try {
    weekLessons.value = await getSchedule(`${ks[0]} 00:00:00`, `${addDaysKey(ks[6], 1)} 00:00:00`)
  } catch {
    weekLessons.value = []
  } finally {
    loadingSchedule.value = false
  }
}

async function loadCourses() {
  loadingCourses.value = true
  try {
    courses.value = await listCourses()
  } catch {
    courses.value = []
  } finally {
    loadingCourses.value = false
  }
}

async function reload() {
  await Promise.all([loadSchedule(), loadCourses()])
}

function shiftWeek(n: number) {
  anchor.value = addDaysKey(anchor.value, n * 7)
  const ks = weekKeys(anchor.value)
  selectedDay.value = ks.includes(today.value) ? today.value : ks[0]
  void loadSchedule()
}

function goToday() {
  today.value = todayKey()
  anchor.value = today.value
  selectedDay.value = today.value
  void loadSchedule()
}

const enter = (l: ClassLessonVo) => enterLesson(router, l)

async function doCheckin(l: ClassLessonVo) {
  try {
    const r = await checkin(l.id)
    ElMessage.success(`签到成功：${checkinLabel(r.status)}`)
    await reload()
  } catch {
    // 提示已由拦截器给出
  }
}

function openAttendance(l: ClassLessonVo) {
  attendanceLessonId.value = l.id
  showAttendance.value = true
}

function openCourse(id: number) {
  void router.push(`/classroom/${id}`)
}

function openCreate() {
  showCreate.value = true
}

async function onCreated(id: number) {
  await reload()
  void router.push(`/classroom/${id}`)
}

onMounted(() => {
  void reload()
  tick = setInterval(() => {
    now.value = Date.now()
    const k = businessDayKey(now.value)
    if (k !== today.value) today.value = k
  }, 1000)
  // 上课状态、签到开关都会随时间变，低频刷新一下。
  poll = setInterval(() => {
    if (!document.hidden) void reload()
  }, 30_000)
})
onBeforeUnmount(() => {
  if (tick) clearInterval(tick)
  if (poll) clearInterval(poll)
})
</script>

<style scoped>
.cr-page { display: flex; flex-direction: column; height: 100%; min-height: 0; padding: 16px 24px 24px; gap: 14px; overflow-y: auto; }
.cr-topbar { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.cr-title { display: flex; align-items: center; gap: 8px; }
.cr-back {
  display: none; width: 32px; height: 32px; align-items: center; justify-content: center; border: none; border-radius: 8px;
  background: transparent; color: var(--text-primary); font-size: 22px; cursor: pointer;
}
.cr-title-ico { font-size: 22px; color: var(--primary-text); }
.cr-title-text { font-size: 18px; font-weight: 600; color: var(--text-primary); }

.cr-next {
  display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 14px 18px; border-radius: 14px;
  background: linear-gradient(135deg, var(--primary-soft), var(--bg-card)); border: 1px solid var(--border-color);
}
.cr-next.live { border-color: rgba(16, 185, 129, .55); background: linear-gradient(135deg, rgba(16, 185, 129, .12), var(--bg-card)); }
.cr-next-tag { font-size: 12px; font-weight: 700; color: var(--primary-text); }
.cr-next.live .cr-next-tag { color: #0f9d6b; }
.cr-next-title { margin-top: 2px; font-size: 16px; font-weight: 700; color: var(--text-primary); }
.cr-next-sub { margin-top: 3px; font-size: 13px; color: var(--text-secondary); }
.cr-next-act { display: flex; gap: 8px; flex-shrink: 0; }
.cr-next-sign { background: #0f9d6b; }

.cr-tabs { display: flex; gap: 22px; border-bottom: 1px solid var(--border-color); }
.cr-tab {
  position: relative; padding: 8px 2px 10px; border: none; background: none; font-size: 15px; color: var(--text-secondary); cursor: pointer;
}
.cr-tab.on { color: var(--primary-text); font-weight: 700; }
.cr-tab.on::after { content: ''; position: absolute; left: 0; right: 0; bottom: -1px; height: 2px; background: var(--primary); border-radius: 2px; }
.cr-tab em {
  margin-left: 5px; padding: 0 6px; border-radius: 999px; font-style: normal; font-size: 12px; background: var(--bg-hover); color: var(--text-secondary);
}

.cr-body { display: flex; flex-direction: column; gap: 12px; }
.cr-week-bar { display: flex; align-items: center; gap: 8px; }
.cr-week-label { min-width: 120px; text-align: center; font-weight: 600; color: var(--text-primary); }
.cr-week-sum { margin-left: auto; font-size: 13px; color: var(--text-muted); }
.cr-nav {
  width: 30px; height: 30px; display: inline-flex; align-items: center; justify-content: center; border-radius: 8px; cursor: pointer;
  border: 1px solid var(--border-color); background: var(--bg-card); color: var(--text-primary); font-size: 18px;
}
.cr-nav:hover { border-color: var(--primary); color: var(--primary-text); }
.cr-week { display: grid; grid-template-columns: repeat(7, 1fr); gap: 8px; }
.cr-day {
  position: relative; display: flex; flex-direction: column; align-items: center; gap: 2px; padding: 8px 0; cursor: pointer;
  border: 1px solid var(--border-color); border-radius: 12px; background: var(--bg-card); color: var(--text-primary);
}
.cr-day-w { font-size: 12px; color: var(--text-muted); }
.cr-day b { font-size: 18px; }
.cr-day.today b { color: var(--primary-text); }
.cr-day.on { border-color: var(--primary); background: var(--primary-soft); }
.cr-day-dot {
  position: absolute; top: 4px; right: 6px; min-width: 16px; height: 16px; padding: 0 4px; border-radius: 999px; font-style: normal;
  font-size: 11px; line-height: 16px; text-align: center; background: var(--primary); color: #fff;
}
.cr-list { display: flex; flex-direction: column; gap: 10px; }
.cr-empty-ico { font-size: 34px; display: block; margin-bottom: 6px; opacity: .6; }
.cr-empty-hint { margin-top: 6px; font-size: 12px; }
.cr-empty-btn { margin-top: 12px; }

.cr-courses { display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); gap: 14px; }
.cr-course {
  display: flex; flex-direction: column; gap: 8px; padding: 14px 16px; cursor: pointer; border-radius: 14px;
  background: var(--bg-card); border: 1px solid var(--border-color); transition: border-color .15s, box-shadow .15s;
}
.cr-course:hover { border-color: var(--primary); box-shadow: 0 4px 14px rgba(0, 0, 0, .06); }
.cr-course-head { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
.cr-course-name { font-size: 16px; font-weight: 700; color: var(--text-primary); word-break: break-all; }
.cr-course-desc {
  font-size: 13px; color: var(--text-secondary); display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical;
  overflow: hidden; min-height: 36px; line-height: 1.4;
}
.cr-course-stats { display: flex; flex-wrap: wrap; gap: 4px 14px; font-size: 12px; color: var(--text-secondary); }
.cr-course-stats i { margin-right: 3px; }
.cr-pending { color: #c2790a; font-weight: 600; }
.cr-course-bar { height: 6px; border-radius: 999px; background: var(--bg-hover); overflow: hidden; }
.cr-course-bar i { display: block; height: 100%; background: var(--primary); border-radius: 999px; }
.cr-course-next { font-size: 12px; color: var(--text-muted); }

@media (max-width: 760px) {
  .cr-page { padding: 12px 14px 20px; }
  .cr-back { display: inline-flex; }
  .cr-next { flex-direction: column; align-items: stretch; }
  .cr-next-act { justify-content: flex-end; }
  .cr-week { gap: 4px; }
  .cr-day { padding: 6px 0; border-radius: 10px; }
  .cr-day b { font-size: 16px; }
  .cr-week-sum { display: none; }
}
</style>

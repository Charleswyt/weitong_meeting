<template>
  <Teleport to="body">
    <div v-if="open" class="cp" role="dialog" aria-label="课堂">
      <div class="cp-head">
        <div class="cp-head-main">
          <div class="cp-course"><i class="ri-graduation-cap-line" />{{ lesson?.courseTitle || '课堂' }}</div>
          <div class="cp-lesson">{{ lesson?.title }}</div>
        </div>
        <div class="cp-clock" :class="clockClass" :title="clockTitle">
          <i class="ri-timer-line" />{{ clockText }}
        </div>
        <button type="button" class="cp-x" aria-label="收起" @click="open = false"><i class="ri-close-line" /></button>
      </div>

      <div class="cp-tabs">
        <button type="button" class="cp-tab" :class="{ on: tab === 'checkin' }" @click="tab = 'checkin'">
          签到<i v-if="needSign" class="cp-dot" />
        </button>
        <button type="button" class="cp-tab" :class="{ on: tab === 'homework' }" @click="tab = 'homework'">
          作业<em v-if="props.pendingHomework">{{ props.pendingHomework }}</em>
        </button>
      </div>

      <div class="cp-body">
        <!-- 签到 -->
        <template v-if="tab === 'checkin'">
          <template v-if="!isTeacher">
            <div v-if="lesson?.myCheckin" class="cp-signed">
              <i class="ri-checkbox-circle-fill" />
              <div>
                <b>你已签到</b>
                <span class="cls-chip" :class="lesson.myCheckin">{{ checkinLabel(lesson.myCheckin) }}</span>
              </div>
            </div>
            <template v-else-if="lesson?.checkinOpen">
              <div class="cp-sign-tip">老师发起了签到，{{ checkinRemain }}后截止</div>
              <button type="button" class="cp-sign-btn" :disabled="busy" @click="doCheckin">
                <i class="ri-hand-heart-line" />签 到
              </button>
            </template>
            <div v-else class="cp-idle">
              <i class="ri-checkbox-circle-line" />
              老师暂未发起签到
              <small>发起后这里会自动弹出签到按钮</small>
            </div>
          </template>

          <template v-else>
            <div class="cp-stats">
              <div><b>{{ lesson ? lesson.present : 0 }}</b><span>已到</span></div>
              <div><b>{{ lesson ? lesson.late : 0 }}</b><span>迟到</span></div>
              <div><b>{{ lesson ? lesson.leave : 0 }}</b><span>请假</span></div>
              <div><b>{{ unsigned }}</b><span>未签</span></div>
            </div>
            <div v-if="lesson?.checkinOpen" class="cp-open">
              <span><i class="ri-timer-flash-line" />签到中，{{ checkinRemain }}后截止</span>
              <button type="button" class="cls-btn cls-btn-danger cls-btn-sm" :disabled="busy" @click="doClose">结束签到</button>
            </div>
            <div v-else class="cp-open">
              <select v-model.number="minutes" class="cls-select cp-min">
                <option v-for="m in [1, 2, 3, 5, 10]" :key="m" :value="m">{{ m }} 分钟内有效</option>
              </select>
              <button type="button" class="cls-btn cls-btn-sm" :disabled="busy" @click="doOpen"><i class="ri-checkbox-circle-line" />发起签到</button>
            </div>
            <div class="cp-roster">
              <div v-for="r in roster" :key="r.userId" class="cp-row">
                <span class="cp-row-name">{{ r.displayName }}</span>
                <span class="cls-chip" :class="r.checkedAt || r.status !== 'absent' ? r.status : 'none'">
                  {{ r.status === 'absent' && !r.checkedAt ? '未签到' : checkinLabel(r.status) }}
                </span>
              </div>
              <div v-if="!roster.length" class="cls-empty">没有学员</div>
            </div>
            <button type="button" class="cls-btn cls-btn-ghost cls-btn-sm cp-full" @click="showAttendance = true">
              <i class="ri-user-follow-line" />出勤明细 / 手动标记
            </button>
          </template>
        </template>

        <!-- 作业 -->
        <template v-else>
          <button v-if="isTeacher" type="button" class="cls-btn cls-btn-sm cp-full" @click="showPublish = true">
            <i class="ri-edit-box-line" />布置作业
          </button>
          <div v-if="homework.length" class="cp-hw-list">
            <div v-for="h in homework" :key="h.id" class="cp-hw" @click="openHomework(h.id)">
              <div class="cp-hw-title">{{ h.title }}</div>
              <div class="cp-hw-sub">
                <span>截止 {{ formatDateTime(h.dueTime) }}</span>
                <span v-if="isTeacher">已交 {{ h.submitted }}/{{ h.total }}</span>
                <span v-else-if="h.myStatus" class="cls-chip" :class="h.myStatus">{{ hwStatus(h.myStatus) }}</span>
              </div>
            </div>
          </div>
          <div v-else class="cp-idle"><i class="ri-file-list-3-line" />还没有作业</div>
        </template>
      </div>
    </div>
  </Teleport>

  <AttendanceDialog v-model="showAttendance" :lesson-id="lessonId" @changed="refresh" />
  <HomeworkDialog v-model="showHomework" :homework-id="homeworkId" @changed="onHomeworkChanged" />
  <HomeworkPublishDialog
    v-model="showPublish"
    :course-id="courseId"
    :lessons="lesson ? [lesson] : []"
    :default-lesson-id="lessonId"
    @published="onHomeworkChanged"
  />
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ElMessage, ElNotification } from 'element-plus'
import AttendanceDialog from './AttendanceDialog.vue'
import HomeworkDialog from './HomeworkDialog.vue'
import HomeworkPublishDialog from './HomeworkPublishDialog.vue'
import {
  checkin,
  closeCheckin,
  getCourse,
  getLesson,
  openCheckin,
  type ClassCheckinRowVo,
  type ClassHomeworkVo,
  type ClassLessonVo,
  type ClassRole,
  type ClassWsEvent,
} from '@/api/classroom'
import { checkinLabel, clock } from '@/utils/classroom'
import { formatDateTime } from '@/utils/time'

const props = defineProps<{
  lessonId: number
  courseId: number
  role: ClassRole
  endRemindMin: number
  pendingHomework: number
}>()
const open = defineModel<boolean>({ default: false })
const emit = defineEmits<{ (e: 'homework-count', n: number): void }>()

const isTeacher = computed(() => props.role === 'teacher')
const tab = ref<'checkin' | 'homework'>('checkin')
const lesson = ref<ClassLessonVo | null>(null)
const roster = ref<ClassCheckinRowVo[]>([])
const homework = ref<ClassHomeworkVo[]>([])
const busy = ref(false)
const minutes = ref(3)
const now = ref(Date.now())
const showAttendance = ref(false)
const showHomework = ref(false)
const homeworkId = ref<number | null>(null)
const showPublish = ref(false)
let tick: ReturnType<typeof setInterval> | null = null
let poll: ReturnType<typeof setInterval> | null = null

const unsigned = computed(() => (lesson.value ? Math.max(0, lesson.value.total - lesson.value.present - lesson.value.late - lesson.value.leave) : 0))
const needSign = computed(() => !isTeacher.value && !!lesson.value?.checkinOpen && !lesson.value?.myCheckin)
const checkinRemain = computed(() => {
  const until = lesson.value?.checkinUntil
  return until ? clock(new Date(until).getTime() - now.value) : '00:00'
})

// 下课倒计时：到点前 endRemindMin 分钟变橙，超时变红。
const leftMs = computed(() => (lesson.value ? new Date(lesson.value.endTime).getTime() - now.value : 0))
const clockText = computed(() => {
  if (!lesson.value) return '--:--'
  const startMs = new Date(lesson.value.startTime).getTime()
  if (now.value < startMs) return `距上课 ${clock(startMs - now.value)}`
  return leftMs.value >= 0 ? `距下课 ${clock(leftMs.value)}` : `已超时 ${clock(-leftMs.value)}`
})
const clockTitle = computed(() => '按课表时间计算，不会自动结束会议')
const clockClass = computed(() => {
  if (!lesson.value) return ''
  if (leftMs.value < 0) return 'over'
  if (leftMs.value <= props.endRemindMin * 60_000) return 'soon'
  return ''
})

function hwStatus(s: string) {
  return s === 'graded' ? '已批改' : s === 'submitted' ? '已提交' : '未提交'
}

async function refresh() {
  try {
    const d = await getLesson(props.lessonId)
    lesson.value = d.lesson
    roster.value = d.checkins
  } catch {
    // 拉取失败保留旧数据，下个轮询再试
  }
}

async function loadHomework() {
  try {
    const d = await getCourse(props.courseId)
    homework.value = d.homework
    const pending = isTeacher.value
      ? d.homework.reduce((n, h) => n + Math.max(0, h.submitted - h.graded), 0)
      : d.homework.filter((h) => h.myStatus === 'none' && !h.overdue).length
    emit('homework-count', pending)
  } catch {
    // 同上
  }
}

async function doOpen() {
  busy.value = true
  try {
    await openCheckin(props.lessonId, minutes.value)
    ElMessage.success('已发起签到')
    await refresh()
  } catch {
    // 提示已由拦截器给出
  } finally {
    busy.value = false
  }
}

async function doClose() {
  busy.value = true
  try {
    await closeCheckin(props.lessonId)
    await refresh()
  } catch {
    // 提示已由拦截器给出
  } finally {
    busy.value = false
  }
}

async function doCheckin() {
  busy.value = true
  try {
    const r = await checkin(props.lessonId)
    ElMessage.success(`签到成功：${checkinLabel(r.status)}`)
    await refresh()
  } catch {
    // 提示已由拦截器给出
  } finally {
    busy.value = false
  }
}

function openHomework(id: number) {
  homeworkId.value = id
  showHomework.value = true
}

function onHomeworkChanged() {
  void loadHomework()
}

/** InMeetingView 把 WS 的 class 帧转进来。 */
function handleEvent(e: ClassWsEvent) {
  if (e.lessonId && e.lessonId !== props.lessonId) return
  switch (e.action) {
    case 'checkin_open':
      void refresh()
      if (!isTeacher.value) {
        tab.value = 'checkin'
        open.value = true
        ElNotification({ title: '老师发起了签到', message: '请在课堂面板里点「签到」', type: 'success', duration: 6000 })
      }
      break
    case 'checkin_close':
    case 'checkin_update':
      void refresh()
      break
    case 'homework_new':
      void loadHomework()
      if (!isTeacher.value) {
        ElNotification({
          title: '新作业',
          message: e.title ? `「${e.title}」${e.dueTime ? ` 截止 ${formatDateTime(e.dueTime)}` : ''}` : '老师布置了新作业',
          type: 'info',
          duration: 8000,
          onClick: () => {
            tab.value = 'homework'
            open.value = true
          },
        })
      }
      break
  }
}

watch(open, (v) => {
  if (v) {
    void refresh()
    void loadHomework()
  }
})

onMounted(() => {
  void refresh()
  void loadHomework()
  tick = setInterval(() => (now.value = Date.now()), 1000)
  poll = setInterval(() => {
    void refresh()
    if (open.value && tab.value === 'homework') void loadHomework()
  }, 8000)
})
onBeforeUnmount(() => {
  if (tick) clearInterval(tick)
  if (poll) clearInterval(poll)
})

defineExpose({ handleEvent, needSign })
</script>

<style scoped>
.cp {
  position: fixed; right: 16px; bottom: 88px; z-index: 950; width: 340px; max-height: min(520px, calc(100vh - 140px));
  display: flex; flex-direction: column; border-radius: 14px; overflow: hidden;
  background: var(--bg-card); color: var(--text-primary); border: 1px solid var(--border-color);
  box-shadow: 0 12px 36px rgba(0, 0, 0, .28);
}
.cp-head { display: flex; align-items: center; gap: 8px; padding: 12px 12px 10px 14px; border-bottom: 1px solid var(--border-soft); }
.cp-head-main { flex: 1; min-width: 0; }
.cp-course { display: flex; align-items: center; gap: 5px; font-size: 12px; color: var(--primary-text); overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.cp-lesson { margin-top: 2px; font-size: 14px; font-weight: 700; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.cp-clock {
  display: inline-flex; align-items: center; gap: 4px; padding: 3px 8px; border-radius: 999px; font-size: 12px; font-weight: 600;
  font-variant-numeric: tabular-nums; background: var(--bg-hover); color: var(--text-secondary); white-space: nowrap;
}
.cp-clock.soon { background: rgba(245, 158, 11, .18); color: #c2790a; }
.cp-clock.over { background: rgba(229, 72, 77, .15); color: #e5484d; }
.cp-x { width: 28px; height: 28px; border: none; border-radius: 6px; background: transparent; color: var(--text-muted); font-size: 18px; cursor: pointer; }
.cp-x:hover { background: var(--bg-hover); }
.cp-tabs { display: flex; border-bottom: 1px solid var(--border-soft); }
.cp-tab {
  position: relative; flex: 1; padding: 9px 0; border: none; background: none; font-size: 14px; color: var(--text-secondary); cursor: pointer;
}
.cp-tab.on { color: var(--primary-text); font-weight: 700; }
.cp-tab.on::after { content: ''; position: absolute; left: 25%; right: 25%; bottom: -1px; height: 2px; background: var(--primary); border-radius: 2px; }
.cp-tab em { margin-left: 4px; padding: 0 6px; border-radius: 999px; font-style: normal; font-size: 11px; background: #e5484d; color: #fff; }
.cp-dot { position: absolute; top: 8px; margin-left: 4px; width: 7px; height: 7px; border-radius: 50%; background: #e5484d; }
.cp-body { padding: 14px; display: flex; flex-direction: column; gap: 12px; overflow-y: auto; min-height: 0; }

.cp-sign-tip { text-align: center; font-size: 13px; color: var(--text-secondary); }
.cp-sign-btn {
  align-self: center; width: 132px; height: 132px; border: none; border-radius: 50%; cursor: pointer; display: flex; flex-direction: column;
  align-items: center; justify-content: center; gap: 6px; font-size: 20px; font-weight: 800; letter-spacing: 4px; color: #fff;
  background: radial-gradient(circle at 30% 25%, #34d399, #0f9d6b); box-shadow: 0 8px 22px rgba(15, 157, 107, .45);
  animation: cp-breathe 1.8s ease-in-out infinite;
}
.cp-sign-btn i { font-size: 34px; letter-spacing: 0; }
.cp-sign-btn:disabled { opacity: .6; animation: none; }
@keyframes cp-breathe { 0%, 100% { transform: scale(1); } 50% { transform: scale(1.05); } }
.cp-signed { display: flex; align-items: center; gap: 12px; padding: 14px; border-radius: 12px; background: rgba(16, 185, 129, .12); }
.cp-signed > i { font-size: 32px; color: #0f9d6b; }
.cp-signed b { display: block; margin-bottom: 4px; }
.cp-idle { display: flex; flex-direction: column; align-items: center; gap: 4px; padding: 26px 0; font-size: 13px; color: var(--text-muted); }
.cp-idle i { font-size: 30px; opacity: .6; }
.cp-idle small { font-size: 12px; }

.cp-stats { display: grid; grid-template-columns: repeat(4, 1fr); gap: 6px; }
.cp-stats div { display: flex; flex-direction: column; align-items: center; padding: 8px 0; border-radius: 10px; background: var(--bg-soft); }
.cp-stats b { font-size: 18px; }
.cp-stats span { font-size: 11px; color: var(--text-muted); }
.cp-open { display: flex; align-items: center; justify-content: space-between; gap: 8px; font-size: 13px; color: #0f9d6b; font-weight: 600; }
.cp-min { height: 30px !important; padding: 0 8px !important; flex: 1; }
.cp-roster { display: flex; flex-direction: column; max-height: 190px; overflow-y: auto; border: 1px solid var(--border-soft); border-radius: 10px; }
.cp-row { display: flex; align-items: center; justify-content: space-between; gap: 8px; padding: 7px 10px; border-bottom: 1px solid var(--border-soft); font-size: 13px; }
.cp-row:last-child { border-bottom: none; }
.cp-row-name { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.cp-full { width: 100%; }

.cp-hw-list { display: flex; flex-direction: column; gap: 8px; }
.cp-hw { padding: 10px 12px; border: 1px solid var(--border-color); border-radius: 10px; cursor: pointer; }
.cp-hw:hover { border-color: var(--primary); }
.cp-hw-title { font-size: 14px; font-weight: 600; }
.cp-hw-sub { margin-top: 4px; display: flex; align-items: center; flex-wrap: wrap; gap: 4px 10px; font-size: 12px; color: var(--text-secondary); }

@media (max-width: 760px) {
  .cp { left: 8px; right: 8px; bottom: 76px; width: auto; max-height: 62vh; }
}
</style>

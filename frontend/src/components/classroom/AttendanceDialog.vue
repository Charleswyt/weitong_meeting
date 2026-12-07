<template>
  <ClsModal v-model="open" title="出勤与签到" icon="ri-user-follow-line" width="640px">
    <template v-if="detail">
      <div class="att-head">
        <div class="att-title">{{ detail.lesson.courseTitle }} · {{ detail.lesson.title }}</div>
        <div class="att-meta">
          {{ dayHeading(lessonDayKey(detail.lesson)) }} {{ lessonRange(detail.lesson) }}
          <span class="cls-chip" :class="[detail.lesson.state, { 'cls-pulse': detail.lesson.state === 'live' }]">{{ stateLabel(detail.lesson.state) }}</span>
        </div>
      </div>

      <div class="att-stats">
        <div><b>{{ detail.lesson.present }}</b><span>已到</span></div>
        <div><b>{{ detail.lesson.late }}</b><span>迟到</span></div>
        <div><b>{{ detail.lesson.leave }}</b><span>请假</span></div>
        <div><b>{{ unsigned }}</b><span>未到</span></div>
        <div><b>{{ detail.lesson.total }}</b><span>应到</span></div>
      </div>

      <div v-if="detail.lesson.state !== 'canceled'" class="att-ctrl">
        <template v-if="detail.lesson.checkinOpen">
          <span class="att-open"><i class="ri-timer-flash-line" />签到进行中，{{ remain }}后截止</span>
          <button type="button" class="cls-btn cls-btn-danger cls-btn-sm" :disabled="busy" @click="close">结束签到</button>
        </template>
        <template v-else>
          <select v-model.number="minutes" class="cls-select att-min">
            <option v-for="m in [1, 2, 3, 5, 10, 15]" :key="m" :value="m">{{ m }} 分钟内有效</option>
          </select>
          <button type="button" class="cls-btn cls-btn-sm" :disabled="busy" @click="start">
            <i class="ri-checkbox-circle-line" />发起签到
          </button>
          <span class="cls-hint att-tip">学员在会中会收到签到弹窗，也可以在课表里签到。</span>
        </template>
      </div>

      <div class="cls-table-wrap">
        <table class="cls-table">
          <thead>
            <tr><th>学员</th><th>状态</th><th>签到时间</th><th>修改</th></tr>
          </thead>
          <tbody>
            <tr v-for="r in detail.checkins" :key="r.userId">
              <td>{{ r.displayName }}</td>
              <td><span class="cls-chip" :class="r.checkedAt || r.status !== 'absent' ? r.status : 'none'">{{ rowLabel(r) }}</span></td>
              <td class="att-time">{{ r.checkedAt ? businessClock(r.checkedAt) : '—' }}</td>
              <td>
                <select class="cls-select att-mark" :value="r.status" @change="mark(r, ($event.target as HTMLSelectElement).value as CheckinStatus)">
                  <option v-for="c in CHECKIN_CHOICES" :key="c.value" :value="c.value">{{ c.label }}</option>
                </select>
              </td>
            </tr>
            <tr v-if="!detail.checkins.length"><td colspan="4" class="cls-empty">这门课还没有学员</td></tr>
          </tbody>
        </table>
      </div>
    </template>
    <div v-else class="cls-empty">{{ loading ? '加载中…' : '加载失败' }}</div>
    <template #footer>
      <button type="button" class="btn-confirm" @click="open = false">完成</button>
    </template>
  </ClsModal>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import ClsModal from './ClsModal.vue'
import {
  closeCheckin,
  getLesson,
  markCheckin,
  openCheckin,
  type CheckinStatus,
  type ClassCheckinRowVo,
  type ClassLessonDetailRes,
} from '@/api/classroom'
import { businessClock } from '@/utils/time'
import { CHECKIN_CHOICES, checkinLabel, clock, dayHeading, lessonDayKey, lessonRange, stateLabel } from '@/utils/classroom'

const props = defineProps<{ lessonId: number | null }>()
const open = defineModel<boolean>({ default: false })
const emit = defineEmits<{ (e: 'changed'): void }>()

const detail = ref<ClassLessonDetailRes | null>(null)
const loading = ref(false)
const busy = ref(false)
const minutes = ref(5)
const now = ref(Date.now())
let pollTimer: ReturnType<typeof setInterval> | null = null
let tickTimer: ReturnType<typeof setInterval> | null = null

const unsigned = computed(() => {
  const l = detail.value?.lesson
  return l ? Math.max(0, l.total - l.present - l.late - l.leave) : 0
})
const remain = computed(() => {
  const until = detail.value?.lesson.checkinUntil
  return until ? clock(new Date(until).getTime() - now.value) : '00:00'
})

function rowLabel(r: ClassCheckinRowVo) {
  return r.status === 'absent' && !r.checkedAt ? '未签到' : checkinLabel(r.status)
}

async function load(silent = false) {
  if (!props.lessonId) return
  if (!silent) loading.value = true
  try {
    detail.value = await getLesson(props.lessonId)
  } catch {
    if (!silent) detail.value = null
  } finally {
    loading.value = false
  }
}

function stop() {
  if (pollTimer) clearInterval(pollTimer)
  if (tickTimer) clearInterval(tickTimer)
  pollTimer = tickTimer = null
}

watch(open, (v) => {
  stop()
  if (!v) return
  detail.value = null
  void load()
  pollTimer = setInterval(() => void load(true), 6000)
  tickTimer = setInterval(() => (now.value = Date.now()), 1000)
})
onBeforeUnmount(stop)

async function act(fn: () => Promise<unknown>, ok: string) {
  busy.value = true
  try {
    await fn()
    ElMessage.success(ok)
    await load(true)
    emit('changed')
  } catch {
    // 提示已由拦截器给出
  } finally {
    busy.value = false
  }
}

const start = () => act(() => openCheckin(props.lessonId!, minutes.value), '已发起签到')
const close = () => act(() => closeCheckin(props.lessonId!), '签到已结束')
const mark = (r: ClassCheckinRowVo, status: CheckinStatus) =>
  act(() => markCheckin(props.lessonId!, r.userId, status), `已将 ${r.displayName} 标记为${checkinLabel(status)}`)
</script>

<style scoped>
.att-head .att-title { font-size: 15px; font-weight: 700; color: var(--text-primary); }
.att-meta { margin-top: 4px; display: flex; align-items: center; gap: 8px; font-size: 13px; color: var(--text-secondary); }
.att-stats { display: grid; grid-template-columns: repeat(5, 1fr); gap: 8px; }
.att-stats div {
  display: flex; flex-direction: column; align-items: center; padding: 10px 4px; border-radius: 10px;
  background: var(--bg-soft); border: 1px solid var(--border-soft);
}
.att-stats b { font-size: 20px; color: var(--text-primary); }
.att-stats span { font-size: 12px; color: var(--text-muted); }
.att-ctrl { display: flex; align-items: center; flex-wrap: wrap; gap: 10px; }
.att-open { display: inline-flex; align-items: center; gap: 6px; font-size: 13px; color: #0f9d6b; font-weight: 600; flex: 1; }
.att-min { width: 150px !important; height: 30px !important; padding: 0 8px !important; }
.att-tip { margin: 0; }
.att-time { color: var(--text-muted); font-variant-numeric: tabular-nums; }
.att-mark { width: 92px !important; height: 28px !important; padding: 0 6px !important; font-size: 13px !important; }
</style>

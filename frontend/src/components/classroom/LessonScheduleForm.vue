<template>
  <div class="cls-sched">
    <div class="cls-sched-gen">
      <div class="cls-sched-row">
        <div class="form-group-modal cls-grow">
          <label>首节课开始时间</label>
          <el-date-picker
            v-model="gen.start"
            type="datetime"
            format="YYYY-MM-DD HH:mm"
            value-format="YYYY-MM-DD HH:mm:ss"
            :disabled-date="disabledPastDate"
            :clearable="false"
            placeholder="选择开始时间"
            class="cls-picker"
            @change="syncWeekdayFromStart"
          />
        </div>
        <div class="form-group-modal cls-dur">
          <label>每节时长</label>
          <select v-model.number="gen.duration" class="form-select">
            <option v-for="d in DURATIONS" :key="d" :value="d">{{ durLabel(d) }}</option>
          </select>
        </div>
      </div>

      <div class="form-group-modal">
        <label>重复</label>
        <div class="cls-weekdays" role="group" aria-label="每周上课日">
          <button
            v-for="w in WEEKDAY_CHIPS"
            :key="w.value"
            type="button"
            class="cls-wd"
            :class="{ on: gen.weekdays.includes(w.value) }"
            @click="toggleWeekday(w.value)"
          >
            周{{ w.label }}
          </button>
        </div>
        <div class="cls-sched-gen-foot">
          <span class="cls-muted">共</span>
          <input v-model.number="gen.count" type="number" min="1" :max="MAX_LESSONS" class="cls-count" />
          <span class="cls-muted">节（最多 {{ MAX_LESSONS }} 节）</span>
          <button type="button" class="cls-btn cls-btn-ghost cls-btn-sm" :disabled="!gen.start" @click="generate">
            <i class="ri-magic-line" />生成课节
          </button>
          <button type="button" class="cls-btn cls-btn-ghost cls-btn-sm" @click="addOne">
            <i class="ri-add-line" />手动加一节
          </button>
        </div>
      </div>
    </div>

    <div v-if="model.length" class="cls-sched-list">
      <div v-for="(l, i) in model" :key="i" class="cls-sched-item">
        <span class="cls-sched-no">{{ i + 1 }}</span>
        <el-date-picker
          v-model="l.startTime"
          type="datetime"
          format="MM-DD HH:mm"
          value-format="YYYY-MM-DD HH:mm:ss"
          :disabled-date="disabledPastDate"
          :clearable="false"
          placeholder="开始时间"
          class="cls-picker cls-sched-time"
        />
        <select v-model.number="l.durationMinutes" class="form-select cls-sched-dur">
          <option v-for="d in DURATIONS" :key="d" :value="d">{{ durLabel(d) }}</option>
        </select>
        <input v-model="l.title" class="cls-sched-title" type="text" maxlength="48" placeholder="课节名称（可空）" />
        <button type="button" class="cls-icon-btn" title="删除这一节" @click="model.splice(i, 1)">
          <i class="ri-delete-bin-line" />
        </button>
      </div>
    </div>
    <p v-else class="cls-muted cls-sched-empty">还没有课节。可以先建课程，之后在课程里再排课。</p>
  </div>
</template>

<script setup lang="ts">
import { reactive } from 'vue'
import { ElMessage } from 'element-plus'
import type { ClassLessonInput } from '@/api/classroom'
import { disabledPastDate, nowWall, repeatWeekly, wallWeekday, WEEKDAY_CHIPS } from '@/utils/classroom'

const MAX_LESSONS = 40
const DURATIONS = [30, 40, 45, 60, 90, 120, 150, 180]

const model = defineModel<ClassLessonInput[]>({ default: () => [] })

const gen = reactive({
  start: '',
  duration: 45,
  weekdays: [] as number[],
  count: 8,
})

function durLabel(d: number) {
  if (d < 60) return `${d} 分钟`
  const h = d / 60
  return Number.isInteger(h) ? `${h} 小时` : `${d} 分钟`
}

// 选了开始时间而还没选重复日时，默认就是这天所在的星期（最常见的「每周同一天」）。
function syncWeekdayFromStart() {
  if (!gen.start) return
  if (!gen.weekdays.length) gen.weekdays = [wallWeekday(gen.start)]
}

function toggleWeekday(v: number) {
  gen.weekdays = gen.weekdays.includes(v) ? gen.weekdays.filter((x) => x !== v) : [...gen.weekdays, v]
}

function generate() {
  const count = Math.max(1, Math.min(MAX_LESSONS, Math.floor(Number(gen.count) || 1)))
  const room = MAX_LESSONS - model.value.length
  if (room <= 0) {
    ElMessage.warning(`一次最多排 ${MAX_LESSONS} 节课`)
    return
  }
  const starts = repeatWeekly(gen.start, gen.weekdays, Math.min(count, room))
  const now = nowWall()
  const fresh = starts.filter((s) => s > now)
  if (!fresh.length) {
    ElMessage.warning('所选时间都已过去，请选择未来的时间')
    return
  }
  const have = new Set(model.value.map((l) => l.startTime))
  const rows = fresh
    .filter((s) => !have.has(s))
    .map((s) => ({ title: '', startTime: s, durationMinutes: gen.duration }))
  model.value = [...model.value, ...rows].sort((a, b) => a.startTime.localeCompare(b.startTime))
  if (starts.length < count && count > room) ElMessage.info(`已按上限 ${MAX_LESSONS} 节截断`)
}

function addOne() {
  if (model.value.length >= MAX_LESSONS) {
    ElMessage.warning(`一次最多排 ${MAX_LESSONS} 节课`)
    return
  }
  const last = model.value[model.value.length - 1]
  const start = last ? last.startTime : gen.start
  model.value = [...model.value, { title: '', startTime: start || '', durationMinutes: gen.duration }]
}

/** 供父组件提交前校验：返回第一条问题；没问题返回空串。 */
function validate(): string {
  const now = nowWall()
  for (let i = 0; i < model.value.length; i++) {
    const l = model.value[i]
    if (!l.startTime) return `第 ${i + 1} 节课还没选开始时间`
    if (l.startTime <= now) return `第 ${i + 1} 节课的开始时间已经过去`
  }
  return ''
}

defineExpose({ validate })
</script>

<style scoped>
.cls-sched { display: flex; flex-direction: column; gap: 12px; }
.cls-sched-gen {
  padding: 12px; border: 1px solid var(--border-soft); border-radius: 10px; background: var(--bg-soft);
}
.cls-sched-gen .form-group-modal { margin-bottom: 10px; }
.cls-sched-gen .form-group-modal:last-child { margin-bottom: 0; }
.cls-sched-row { display: flex; gap: 12px; }
.cls-grow { flex: 1; min-width: 0; }
.cls-dur { width: 130px; flex-shrink: 0; }
.cls-picker, .cls-sched :deep(.el-date-editor.el-input) { width: 100% !important; }
.cls-weekdays { display: flex; flex-wrap: wrap; gap: 6px; }
.cls-wd {
  height: 30px; padding: 0 12px; border-radius: 999px; font-size: 13px; cursor: pointer;
  border: 1px solid var(--border-color); background: var(--bg-card); color: var(--text-secondary);
}
.cls-wd.on { border-color: var(--primary); background: var(--primary-soft); color: var(--primary-text); font-weight: 600; }
.cls-sched-gen-foot { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; margin-top: 10px; }
.cls-count {
  width: 64px !important; height: 30px !important; padding: 0 8px !important; text-align: center;
}
.cls-muted { color: var(--text-muted); font-size: 12px; }
.cls-sched-list {
  display: flex; flex-direction: column; gap: 8px; max-height: 240px; overflow-y: auto; padding-right: 2px;
}
.cls-sched-item { display: flex; align-items: center; gap: 8px; }
.cls-sched-no {
  width: 22px; height: 22px; border-radius: 50%; flex-shrink: 0; display: inline-flex; align-items: center; justify-content: center;
  font-size: 12px; background: var(--primary-soft); color: var(--primary-text);
}
.cls-sched-time { flex: 1.2; min-width: 0; }
.cls-sched-dur { width: 96px !important; flex-shrink: 0; height: 32px !important; padding: 0 6px !important; }
.cls-sched-title { flex: 1; min-width: 0; height: 32px !important; }
.cls-sched-empty { margin: 0; text-align: center; padding: 6px 0; }
.form-select {
  width: 100%; height: 38px; padding: 0 12px; border: 1px solid var(--border-color); border-radius: 8px;
  background: var(--bg-input); color: var(--text-primary); font-size: 14px; outline: none;
}
@media (max-width: 600px) {
  .cls-sched-item { flex-wrap: wrap; }
  .cls-sched-time { flex: 1 1 100%; }
  .cls-sched-dur { flex: 1; }
}
</style>

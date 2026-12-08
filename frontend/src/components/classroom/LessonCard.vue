<template>
  <div class="lc" :class="[lesson.state, { 'is-live': lesson.state === 'live' }]">
    <div class="lc-time">
      <b>{{ businessClock(lesson.startTime) }}</b>
      <span>{{ businessClock(lesson.endTime) }}</span>
    </div>
    <div class="lc-main">
      <div class="lc-title">
        <span class="lc-name">{{ lesson.title }}</span>
        <span class="cls-chip" :class="[lesson.state, { 'cls-pulse': lesson.state === 'live' }]">{{ stateLabel(lesson.state) }}</span>
        <span v-if="isTeacher && lesson.checkinOpen" class="cls-chip warn">签到中</span>
      </div>
      <div class="lc-sub">
        <span v-if="showCourse" class="lc-course"><i class="ri-book-open-line" />{{ lesson.courseTitle }}</span>
        <span>{{ lessonRange(lesson) }}（{{ lesson.durationMinutes }} 分钟）</span>
        <span v-if="countdown" class="lc-count"><i class="ri-timer-line" />{{ countdown }}</span>
        <span v-if="isTeacher && lesson.total && lesson.state !== 'upcoming' && lesson.state !== 'canceled'" class="lc-att">
          出勤 {{ lesson.present + lesson.late }}/{{ lesson.total }}
        </span>
        <span
          v-if="!isTeacher && lesson.state !== 'canceled' && (lesson.myCheckin || lesson.state === 'finished')"
          class="cls-chip"
          :class="lesson.myCheckin || 'none'"
        >
          {{ checkinLabel(lesson.myCheckin) }}
        </span>
      </div>
    </div>
    <div class="lc-actions">
      <template v-if="lesson.state !== 'canceled'">
        <button
          v-if="!isTeacher && lesson.checkinOpen && !lesson.myCheckin"
          type="button"
          class="cls-btn cls-btn-sm lc-sign"
          @click="$emit('checkin', lesson)"
        >
          <i class="ri-checkbox-circle-line" />签到
        </button>
        <button
          v-if="lesson.state !== 'finished'"
          type="button"
          class="cls-btn cls-btn-sm"
          @click="$emit('enter', lesson)"
        >
          <i class="ri-video-on-line" />{{ enterText }}
        </button>
        <button v-if="isTeacher" type="button" class="cls-btn cls-btn-ghost cls-btn-sm" @click="$emit('attendance', lesson)">
          <i class="ri-user-follow-line" />出勤
        </button>
        <template v-if="manage && isTeacher && lesson.state === 'upcoming'">
          <button type="button" class="cls-btn cls-btn-ghost cls-btn-sm" @click="$emit('edit', lesson)">改期</button>
          <button type="button" class="cls-btn cls-btn-danger cls-btn-sm" @click="$emit('cancel', lesson)">取消</button>
        </template>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { ClassLessonVo } from '@/api/classroom'
import { businessClock } from '@/utils/time'
import { checkinLabel, clock, lessonRange, stateLabel, untilText } from '@/utils/classroom'

const props = defineProps<{ lesson: ClassLessonVo; showCourse?: boolean; manage?: boolean; now?: number }>()
defineEmits<{
  (e: 'enter', l: ClassLessonVo): void
  (e: 'attendance', l: ClassLessonVo): void
  (e: 'checkin', l: ClassLessonVo): void
  (e: 'edit', l: ClassLessonVo): void
  (e: 'cancel', l: ClassLessonVo): void
}>()

const isTeacher = computed(() => props.lesson.role === 'teacher')
const enterText = computed(() => {
  if (props.lesson.state === 'live') return '进入课堂'
  return isTeacher.value ? '开始上课' : '进入课堂'
})
const countdown = computed(() => {
  const now = props.now ?? Date.now()
  const l = props.lesson
  if (l.state === 'upcoming') {
    const t = untilText(l.startTime, now)
    return t ? `${t}开课` : ''
  }
  if (l.state === 'live') {
    const left = new Date(l.endTime).getTime() - now
    return left > 0 ? `距下课 ${clock(left)}` : '已到下课时间'
  }
  return ''
})
</script>

<style scoped>
.lc {
  display: flex; align-items: center; gap: 14px; padding: 12px 14px; background: var(--bg-card);
  border: 1px solid var(--border-color); border-radius: 12px;
}
.lc.is-live { border-color: rgba(16, 185, 129, .55); box-shadow: 0 0 0 3px rgba(16, 185, 129, .08); }
.lc.finished, .lc.canceled { opacity: .78; }
.lc-time { width: 52px; flex-shrink: 0; display: flex; flex-direction: column; align-items: center; font-variant-numeric: tabular-nums; }
.lc-time b { font-size: 16px; color: var(--text-primary); }
.lc-time span { font-size: 12px; color: var(--text-muted); }
.lc-main { flex: 1; min-width: 0; }
.lc-title { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
.lc-name { font-size: 15px; font-weight: 600; color: var(--text-primary); word-break: break-all; }
.lc-sub { margin-top: 4px; display: flex; align-items: center; flex-wrap: wrap; gap: 4px 12px; font-size: 12px; color: var(--text-secondary); }
.lc-course { display: inline-flex; align-items: center; gap: 3px; color: var(--primary-text); }
.lc-count { display: inline-flex; align-items: center; gap: 3px; color: #0f9d6b; font-weight: 600; }
.lc-att { color: var(--text-secondary); }
.lc-actions { display: flex; align-items: center; flex-wrap: wrap; justify-content: flex-end; gap: 8px; }
.lc-sign { background: #0f9d6b; }
@media (max-width: 640px) {
  .lc { flex-wrap: wrap; align-items: flex-start; }
  .lc-main { flex: 1 1 calc(100% - 70px); }
  .lc-actions { width: 100%; justify-content: flex-start; }
}
</style>

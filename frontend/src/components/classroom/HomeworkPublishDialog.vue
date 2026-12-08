<template>
  <ClsModal v-model="open" title="布置作业" icon="ri-edit-box-line" width="600px">
    <div class="form-group-modal">
      <label>作业标题 <span class="required">*</span></label>
      <input v-model="form.title" type="text" maxlength="100" placeholder="例如：第 3 章课后习题" />
    </div>
    <div class="form-group-modal">
      <label>作业要求 <span class="required">*</span></label>
      <textarea v-model="form.content" maxlength="5000" placeholder="写清楚做什么、怎么提交、评分要点" style="min-height: 120px" />
    </div>
    <div class="form-row-2">
      <div class="form-group-modal">
        <label>截止时间 <span class="required">*</span></label>
        <el-date-picker
          v-model="form.dueTime"
          type="datetime"
          format="YYYY-MM-DD HH:mm"
          value-format="YYYY-MM-DD HH:mm:ss"
          :disabled-date="disabledPastDate"
          :clearable="false"
          placeholder="选择截止时间"
        />
      </div>
      <div class="form-group-modal">
        <label>满分</label>
        <input v-model.number="form.fullScore" type="number" min="1" max="1000" />
      </div>
    </div>
    <div class="form-group-modal">
      <label>关联课节</label>
      <select v-model.number="form.lessonId" class="cls-select">
        <option :value="0">不关联课节</option>
        <option v-for="l in lessons" :key="l.id" :value="l.id">
          {{ l.title }}（{{ dayHeading(lessonDayKey(l)) }} {{ lessonRange(l) }}）
        </option>
      </select>
      <p class="cls-hint">发布后全体学员会收到提醒；上课中发布会直接弹到课堂里。逾期仍可补交，但会标记为「迟交」。</p>
    </div>
    <template #footer>
      <button type="button" class="btn-cancel" @click="open = false">取消</button>
      <button type="button" class="btn-confirm" :disabled="saving" @click="submit">{{ saving ? '发布中…' : '发布作业' }}</button>
    </template>
  </ClsModal>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import ClsModal from './ClsModal.vue'
import { publishHomework, type ClassLessonVo } from '@/api/classroom'
import { dayHeading, disabledPastDate, formatWall, lessonDayKey, lessonRange, nowWall, parseWall } from '@/utils/classroom'

const props = defineProps<{ courseId: number; lessons?: ClassLessonVo[]; defaultLessonId?: number }>()
const open = defineModel<boolean>({ default: false })
const emit = defineEmits<{ (e: 'published'): void }>()

const lessons = ref<ClassLessonVo[]>([])
const saving = ref(false)
const form = reactive({ title: '', content: '', dueTime: '', fullScore: 100, lessonId: 0 })

watch(open, (v) => {
  if (!v) return
  lessons.value = (props.lessons || []).filter((l) => l.state !== 'canceled')
  form.title = ''
  form.content = ''
  form.fullScore = 100
  form.lessonId = props.defaultLessonId || 0
  // 默认三天后同一时刻截止。
  const base = parseWall(nowWall())
  form.dueTime = base === null ? '' : formatWall(base + 3 * 86_400_000).replace(/:\d{2}$/, ':00')
})

async function submit() {
  const title = form.title.trim()
  const content = form.content.trim()
  if (!title || !content) {
    ElMessage.warning('请填写作业标题和要求')
    return
  }
  if (!form.dueTime || form.dueTime <= nowWall()) {
    ElMessage.warning('截止时间需要晚于现在')
    return
  }
  const full = Math.floor(Number(form.fullScore) || 0)
  if (full < 1 || full > 1000) {
    ElMessage.warning('满分请填 1～1000')
    return
  }
  saving.value = true
  try {
    await publishHomework(props.courseId, {
      lessonId: form.lessonId || undefined,
      title,
      content,
      dueTime: form.dueTime,
      fullScore: full,
    })
    ElMessage.success('作业已发布')
    open.value = false
    emit('published')
  } catch {
    // 提示已由拦截器给出
  } finally {
    saving.value = false
  }
}
</script>

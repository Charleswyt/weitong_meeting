<template>
  <ClsModal v-model="open" :title="detail?.homework.title || '作业'" icon="ri-file-list-3-line" width="680px">
    <template v-if="detail">
      <div class="hw-meta">
        <span>{{ detail.homework.courseTitle }}<template v-if="detail.homework.lessonTitle"> · {{ detail.homework.lessonTitle }}</template></span>
        <span><i class="ri-time-line" />截止 {{ formatDateTime(detail.homework.dueTime) }}</span>
        <span>满分 {{ detail.homework.fullScore }}</span>
        <span v-if="detail.homework.overdue" class="cls-chip warn">已截止</span>
      </div>
      <div class="hw-content">{{ detail.homework.content }}</div>

      <!-- 老师：提交列表 + 批改 -->
      <template v-if="detail.role === 'teacher'">
        <div class="hw-stats">
          已交 <b>{{ detail.homework.submitted }}</b>/{{ detail.homework.total }}，已批改 <b>{{ detail.homework.graded }}</b>
        </div>
        <div class="hw-list">
          <div v-for="s in detail.submissions" :key="s.userId" class="hw-sub">
            <div class="hw-sub-head">
              <strong>{{ s.displayName }}</strong>
              <span class="cls-chip" :class="s.status">{{ subLabel(s.status) }}</span>
              <span v-if="s.late" class="cls-chip warn">迟交</span>
              <span v-if="s.submittedAt" class="hw-time">{{ formatDateTime(s.submittedAt) }}</span>
              <span v-if="s.status === 'graded'" class="hw-score">{{ s.score }}/{{ detail.homework.fullScore }}</span>
            </div>
            <template v-if="s.status !== 'none'">
              <div class="hw-sub-body">{{ s.content }}</div>
              <div class="hw-grade">
                <input
                  v-model.number="grades[s.userId].score"
                  type="number"
                  min="0"
                  :max="detail.homework.fullScore"
                  class="hw-score-in"
                  placeholder="分数"
                />
                <input v-model="grades[s.userId].comment" type="text" maxlength="500" class="hw-comment-in" placeholder="评语（可选）" />
                <button type="button" class="cls-btn cls-btn-sm" :disabled="busy" @click="grade(s)">
                  {{ s.status === 'graded' ? '更新' : '批改' }}
                </button>
              </div>
            </template>
          </div>
          <div v-if="!detail.submissions.length" class="cls-empty">没有学员</div>
        </div>
      </template>

      <!-- 学员：提交 / 查看成绩 -->
      <template v-else>
        <div v-if="mine?.status === 'graded'" class="hw-result">
          <div class="hw-result-score">{{ mine.score }}<small>/{{ detail.homework.fullScore }}</small></div>
          <div class="hw-result-comment">老师评语：{{ mine.comment || '（无）' }}</div>
        </div>
        <div v-if="mine?.status === 'graded'" class="cls-hint">已批改，不能再修改提交内容。</div>
        <template v-else>
          <div class="form-group-modal">
            <label>
              我的作业
              <span v-if="mine?.status === 'submitted'" class="cls-chip submitted">已提交，批改前可修改</span>
              <span v-if="mine?.late" class="cls-chip warn">迟交</span>
            </label>
            <textarea v-model="answer" maxlength="5000" placeholder="在这里填写你的作业内容" style="min-height: 140px" />
            <p v-if="detail.homework.overdue" class="cls-hint">已过截止时间，现在提交会标记为「迟交」。</p>
          </div>
        </template>
      </template>
    </template>
    <div v-else class="cls-empty">{{ loading ? '加载中…' : '加载失败' }}</div>

    <template #footer>
      <template v-if="detail?.role === 'teacher'">
        <button type="button" class="cls-btn cls-btn-danger" :disabled="busy" @click="remove">删除作业</button>
        <button type="button" class="btn-confirm" @click="open = false">关闭</button>
      </template>
      <template v-else>
        <button type="button" class="btn-cancel" @click="open = false">关闭</button>
        <button v-if="detail && mine?.status !== 'graded'" type="button" class="btn-confirm" :disabled="busy" @click="submit">
          {{ mine?.status === 'submitted' ? '更新提交' : '提交作业' }}
        </button>
      </template>
    </template>
  </ClsModal>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import ClsModal from './ClsModal.vue'
import {
  deleteHomework,
  getHomework,
  gradeHomework,
  submitHomework,
  type ClassHomeworkDetailRes,
  type ClassSubmissionVo,
} from '@/api/classroom'
import { formatDateTime } from '@/utils/time'

const props = defineProps<{ homeworkId: number | null }>()
const open = defineModel<boolean>({ default: false })
const emit = defineEmits<{ (e: 'changed'): void }>()

const detail = ref<ClassHomeworkDetailRes | null>(null)
const loading = ref(false)
const busy = ref(false)
const answer = ref('')
const grades = reactive<Record<number, { score: number | null; comment: string }>>({})

const mine = computed<ClassSubmissionVo | null>(() => (detail.value?.role === 'student' ? detail.value.submissions[0] ?? null : null))

function subLabel(s: ClassSubmissionVo['status']) {
  return s === 'graded' ? '已批改' : s === 'submitted' ? '待批改' : '未提交'
}

async function load() {
  if (!props.homeworkId) return
  loading.value = true
  try {
    const d = await getHomework(props.homeworkId)
    detail.value = d
    for (const s of d.submissions) {
      grades[s.userId] = { score: s.score ?? null, comment: s.comment || '' }
    }
    if (d.role === 'student') answer.value = d.submissions[0]?.content || ''
  } catch {
    detail.value = null
  } finally {
    loading.value = false
  }
}

watch(open, (v) => {
  if (!v) return
  detail.value = null
  answer.value = ''
  void load()
})

async function submit() {
  const content = answer.value.trim()
  if (!content) {
    ElMessage.warning('请先填写作业内容')
    return
  }
  busy.value = true
  try {
    await submitHomework(props.homeworkId!, content)
    ElMessage.success('作业已提交')
    emit('changed')
    open.value = false
  } catch {
    // 提示已由拦截器给出
  } finally {
    busy.value = false
  }
}

async function grade(s: ClassSubmissionVo) {
  const g = grades[s.userId]
  const full = detail.value!.homework.fullScore
  if (g.score === null || !Number.isFinite(Number(g.score)) || g.score < 0 || g.score > full) {
    ElMessage.warning(`分数请填 0～${full}`)
    return
  }
  busy.value = true
  try {
    await gradeHomework(props.homeworkId!, s.userId, Math.floor(g.score), g.comment.trim())
    ElMessage.success(`已批改 ${s.displayName}`)
    await load()
    emit('changed')
  } catch {
    // 提示已由拦截器给出
  } finally {
    busy.value = false
  }
}

async function remove() {
  try {
    await ElMessageBox.confirm('删除后学员将看不到这份作业，确定删除吗？', '删除作业', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }
  busy.value = true
  try {
    await deleteHomework(props.homeworkId!)
    ElMessage.success('作业已删除')
    emit('changed')
    open.value = false
  } catch {
    // 提示已由拦截器给出
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.hw-meta { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 14px; font-size: 13px; color: var(--text-secondary); }
.hw-meta i { margin-right: 3px; }
.hw-content {
  padding: 12px 14px; border-radius: 10px; background: var(--bg-soft); border: 1px solid var(--border-soft);
  font-size: 14px; line-height: 1.7; white-space: pre-wrap; word-break: break-word; color: var(--text-primary);
}
.hw-stats { font-size: 13px; color: var(--text-secondary); }
.hw-stats b { color: var(--text-primary); }
.hw-list { display: flex; flex-direction: column; gap: 10px; max-height: 340px; overflow-y: auto; }
.hw-sub { padding: 10px 12px; border: 1px solid var(--border-color); border-radius: 10px; }
.hw-sub-head { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
.hw-time { font-size: 12px; color: var(--text-muted); }
.hw-score { margin-left: auto; font-weight: 700; color: var(--primary-text); }
.hw-sub-body { margin: 8px 0; font-size: 13px; line-height: 1.6; white-space: pre-wrap; word-break: break-word; color: var(--text-primary); }
.hw-grade { display: flex; gap: 8px; align-items: center; }
.hw-score-in { width: 76px !important; height: 32px !important; padding: 0 8px !important; }
.hw-comment-in { flex: 1; min-width: 0; height: 32px !important; }
.hw-result { padding: 14px; border-radius: 10px; background: rgba(16, 185, 129, .1); }
.hw-result-score { font-size: 32px; font-weight: 800; color: #0f9d6b; }
.hw-result-score small { font-size: 14px; font-weight: 600; color: var(--text-muted); }
.hw-result-comment { margin-top: 6px; font-size: 13px; color: var(--text-secondary); white-space: pre-wrap; }
</style>

<template>
  <ClsModal v-model="open" :title="isEdit ? '课程设置' : '新建培训课程'" width="640px">
    <div class="form-group-modal">
      <label>课程名称 <span class="required">*</span></label>
      <input v-model="form.title" type="text" maxlength="64" placeholder="例如：高一数学·函数专题班" />
    </div>
    <div class="form-group-modal">
      <label>课程简介</label>
      <textarea v-model="form.description" maxlength="1000" placeholder="课程目标、上课要求、需要提前准备的资料（可选）" />
    </div>

    <template v-if="!isEdit">
      <div class="form-group-modal">
        <label>学员（{{ form.studentIds.length }}/{{ MAX_STUDENTS }}）</label>
        <ContactPicker v-model="form.studentIds" max-height="170px" @navigate="open = false" />
        <p class="cls-hint">学员从通讯录里选，之后也能在课程里继续添加。每门课最多 {{ MAX_STUDENTS }} 人。</p>
      </div>

      <div class="cls-section-title">排课</div>
      <LessonScheduleForm ref="schedRef" v-model="form.lessons" />
      <label class="cls-check">
        <input v-model="form.cloudRecord" type="checkbox" />
        上课自动云录制，方便学员回看
      </label>
    </template>

    <div class="cls-section-title">提醒与签到规则</div>
    <div class="form-row-2">
      <div class="form-group-modal">
        <label>上课前提醒</label>
        <select v-model.number="form.remindMin" class="cls-select">
          <option v-for="m in [5, 10, 15, 30, 60]" :key="m" :value="m">提前 {{ m }} 分钟</option>
        </select>
      </div>
      <div class="form-group-modal">
        <label>下课前提醒</label>
        <select v-model.number="form.endRemindMin" class="cls-select">
          <option v-for="m in [3, 5, 10, 15]" :key="m" :value="m">提前 {{ m }} 分钟</option>
        </select>
      </div>
    </div>
    <div class="form-group-modal">
      <label>迟到判定</label>
      <select v-model.number="form.lateMin" class="cls-select">
        <option v-for="m in [0, 3, 5, 10, 15, 20]" :key="m" :value="m">
          {{ m === 0 ? '开课后签到即算迟到' : `开课后 ${m} 分钟内签到算正常，超过算迟到` }}
        </option>
      </select>
      <p class="cls-hint">提醒会同时发给老师和学员；签到由老师在课上点「发起签到」。</p>
    </div>

    <template #footer>
      <button type="button" class="btn-cancel" @click="open = false">取消</button>
      <button type="button" class="btn-confirm" :disabled="saving" @click="submit">
        {{ saving ? '保存中…' : isEdit ? '保存' : form.lessons.length ? `创建并排 ${form.lessons.length} 节课` : '创建课程' }}
      </button>
    </template>
  </ClsModal>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import ClsModal from './ClsModal.vue'
import LessonScheduleForm from './LessonScheduleForm.vue'
import ContactPicker from '@/components/ContactPicker.vue'
import {
  createCourse,
  updateCourse,
  type ClassCourseVo,
  type ClassLessonInput,
} from '@/api/classroom'

const MAX_STUDENTS = 50

const props = defineProps<{ course?: ClassCourseVo | null }>()
const open = defineModel<boolean>({ default: false })
const emit = defineEmits<{ (e: 'saved', courseId: number): void }>()

const isEdit = computed(() => !!props.course)
const saving = ref(false)
const schedRef = ref<InstanceType<typeof LessonScheduleForm> | null>(null)

const form = reactive({
  title: '',
  description: '',
  studentIds: [] as number[],
  lessons: [] as ClassLessonInput[],
  cloudRecord: false,
  remindMin: 10,
  endRemindMin: 5,
  lateMin: 10,
})

watch(open, (v) => {
  if (!v) return
  const c = props.course
  form.title = c?.title ?? ''
  form.description = c?.description ?? ''
  form.studentIds = []
  form.lessons = []
  form.cloudRecord = false
  form.remindMin = c?.remindMin || 10
  form.endRemindMin = c?.endRemindMin || 5
  form.lateMin = c ? c.lateMin : 10
})

async function submit() {
  const title = form.title.trim()
  if (!title) {
    ElMessage.warning('请填写课程名称')
    return
  }
  saving.value = true
  try {
    if (props.course) {
      await updateCourse(props.course.id, {
        title,
        description: form.description.trim(),
        remindMin: form.remindMin,
        endRemindMin: form.endRemindMin,
        lateMin: form.lateMin,
      })
      ElMessage.success('已保存')
      open.value = false
      emit('saved', props.course.id)
      return
    }
    const problem = schedRef.value?.validate()
    if (problem) {
      ElMessage.warning(problem)
      return
    }
    const res = await createCourse({
      title,
      description: form.description.trim(),
      studentIds: form.studentIds,
      remindMin: form.remindMin,
      endRemindMin: form.endRemindMin,
      lateMin: form.lateMin,
      cloudRecord: form.cloudRecord,
      lessons: form.lessons.map((l) => ({
        title: (l.title || '').trim(),
        startTime: l.startTime,
        durationMinutes: l.durationMinutes,
      })),
    })
    open.value = false
    if (res.failed?.length) {
      await ElMessageBox.alert(
        `课程已创建，但有 ${res.failed.length} 节课没排成功：${res.failed.join('；')}。可以进入课程后重新排课。`,
        '部分课节未创建',
        { confirmButtonText: '知道了' },
      ).catch(() => {})
    } else {
      ElMessage.success(res.lessons?.length ? `课程已创建，已排 ${res.lessons.length} 节课` : '课程已创建')
    }
    emit('saved', res.course.id)
  } catch {
    // 业务错误已由 request 拦截器统一提示
  } finally {
    saving.value = false
  }
}
</script>

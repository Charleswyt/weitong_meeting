<template>
  <div class="cd-page">
    <div v-if="!detail" class="cls-empty">{{ loading ? '加载中…' : '课程不存在或无权查看' }}</div>
    <template v-else>
      <div class="cd-head">
        <button type="button" class="cd-back" aria-label="返回" @click="router.push('/classroom')"><i class="ri-arrow-left-s-line" /></button>
        <div class="cd-head-main">
          <div class="cd-name">
            {{ course.title }}
            <span class="cls-chip" :class="course.role">{{ isTeacher ? '我教的课' : '我上的课' }}</span>
            <span v-if="archived" class="cls-chip finished">已结课</span>
          </div>
          <div class="cd-desc">{{ course.description || (isTeacher ? '暂无简介' : `授课老师：${course.teacherName}`) }}</div>
          <div class="cd-stats">
            <span><i class="ri-user-star-line" />{{ course.teacherName }}</span>
            <span><i class="ri-team-line" />{{ course.studentCount }} 名学员</span>
            <span><i class="ri-calendar-check-line" />已上 {{ course.finishedLessons }}/{{ course.lessonCount }} 节</span>
            <span>上课前 {{ course.remindMin }} 分钟 / 下课前 {{ course.endRemindMin }} 分钟提醒</span>
          </div>
        </div>
        <div v-if="isTeacher && !archived" class="cd-actions">
          <button type="button" class="cls-btn cls-btn-sm" @click="showAddLessons = true"><i class="ri-calendar-event-line" />排课</button>
          <button type="button" class="cls-btn cls-btn-ghost cls-btn-sm" @click="showPublish = true"><i class="ri-edit-box-line" />布置作业</button>
        </div>
      </div>

      <div class="cd-tabs">
        <button v-for="t in tabs" :key="t.key" type="button" class="cd-tab" :class="{ on: tab === t.key }" @click="tab = t.key">
          {{ t.label }}<em v-if="t.count">{{ t.count }}</em>
        </button>
      </div>

      <!-- 课节 -->
      <div v-if="tab === 'lessons'" class="cd-body">
        <template v-if="activeLessons.length || doneLessons.length">
          <div v-if="activeLessons.length" class="cd-group">待上课 / 上课中</div>
          <LessonCard
            v-for="l in activeLessons"
            :key="l.id"
            :lesson="l"
            :now="now"
            :manage="!archived"
            @enter="enter"
            @checkin="doCheckin"
            @attendance="openAttendance"
            @edit="openEdit"
            @cancel="doCancel"
          />
          <div v-if="doneLessons.length" class="cd-group">已结束 / 已取消</div>
          <LessonCard
            v-for="l in doneLessons"
            :key="l.id"
            :lesson="l"
            :now="now"
            @attendance="openAttendance"
          />
        </template>
        <div v-else class="cls-empty">
          还没有课节
          <div v-if="isTeacher && !archived"><button type="button" class="cls-btn cd-empty-btn" @click="showAddLessons = true"><i class="ri-calendar-event-line" />去排课</button></div>
        </div>
      </div>

      <!-- 学员 -->
      <div v-else-if="tab === 'students'" class="cd-body">
        <div v-if="isTeacher && !archived" class="cd-bar">
          <button type="button" class="cls-btn cls-btn-sm" @click="showAddStudents = true"><i class="ri-user-add-line" />添加学员</button>
          <span class="cls-hint">每门课最多 50 人；新学员会自动加入尚未开始的课节。</span>
        </div>
        <div class="cd-students">
          <div v-for="s in detail.students" :key="s.userId" class="cd-stu">
            <span class="cd-avatar">{{ (s.displayName || s.username).charAt(0) }}</span>
            <span class="cd-stu-name">{{ s.displayName || s.username }}</span>
            <button v-if="isTeacher && !archived" type="button" class="cls-icon-btn" title="移出课程" @click="doRemove(s)"><i class="ri-user-unfollow-line" /></button>
          </div>
          <div v-if="!detail.students.length" class="cls-empty">还没有学员</div>
        </div>
      </div>

      <!-- 作业 -->
      <div v-else-if="tab === 'homework'" class="cd-body">
        <div v-if="isTeacher && !archived" class="cd-bar">
          <button type="button" class="cls-btn cls-btn-sm" @click="showPublish = true"><i class="ri-add-line" />布置作业</button>
        </div>
        <div v-for="h in detail.homework" :key="h.id" class="cd-hw" @click="openHomework(h.id)">
          <div class="cd-hw-main">
            <div class="cd-hw-title">
              {{ h.title }}
              <span v-if="h.overdue" class="cls-chip finished">已截止</span>
              <span v-if="!isTeacher && h.myStatus" class="cls-chip" :class="h.myStatus">{{ myStatusLabel(h.myStatus) }}</span>
            </div>
            <div class="cd-hw-sub">
              <span v-if="h.lessonTitle"><i class="ri-bookmark-line" />{{ h.lessonTitle }}</span>
              <span><i class="ri-time-line" />截止 {{ formatDateTime(h.dueTime) }}</span>
              <span>满分 {{ h.fullScore }}</span>
              <span v-if="!isTeacher && h.myStatus === 'graded'" class="cd-score">我的成绩 {{ h.myScore }}/{{ h.fullScore }}</span>
            </div>
          </div>
          <div v-if="isTeacher" class="cd-hw-prog">
            <b>{{ h.submitted }}/{{ h.total }}</b><span>已交</span>
            <span class="cd-hw-g">已批改 {{ h.graded }}</span>
          </div>
          <i class="ri-arrow-right-s-line cd-hw-arrow" />
        </div>
        <div v-if="!detail.homework.length" class="cls-empty">还没有作业</div>
      </div>

      <!-- 设置 -->
      <div v-else class="cd-body cd-settings">
        <div class="cd-set-row">
          <div>
            <b>课程信息与提醒规则</b>
            <p class="cls-hint">修改课程名称、简介、上下课提醒时间、迟到判定。</p>
          </div>
          <button type="button" class="cls-btn cls-btn-ghost cls-btn-sm" @click="showEdit = true">编辑</button>
        </div>
        <div class="cd-set-row">
          <div>
            <b>结课</b>
            <p class="cls-hint">结课后课程移出课表，不能再排课和布置作业；已有记录仍可查看。</p>
          </div>
          <button type="button" class="cls-btn cls-btn-danger cls-btn-sm" :disabled="archived" @click="doArchive">{{ archived ? '已结课' : '结课' }}</button>
        </div>
      </div>
    </template>

    <CourseDialog v-model="showEdit" :course="detail?.course" @saved="load" />
    <AttendanceDialog v-model="showAttendance" :lesson-id="attendanceLessonId" @changed="load" />
    <HomeworkDialog v-model="showHomework" :homework-id="homeworkId" @changed="load" />
    <HomeworkPublishDialog v-model="showPublish" :course-id="courseId" :lessons="detail?.lessons" @published="afterPublish" />

    <!-- 排课 -->
    <ClsModal v-model="showAddLessons" title="排课" icon="ri-calendar-event-line" width="640px">
      <LessonScheduleForm ref="addSchedRef" v-model="newLessons" />
      <label class="cls-check">
        <input v-model="newCloudRecord" type="checkbox" />
        上课自动云录制，方便学员回看
      </label>
      <template #footer>
        <button type="button" class="btn-cancel" @click="showAddLessons = false">取消</button>
        <button type="button" class="btn-confirm" :disabled="busy || !newLessons.length" @click="submitAddLessons">
          {{ busy ? '排课中…' : `确认排 ${newLessons.length} 节课` }}
        </button>
      </template>
    </ClsModal>

    <!-- 改期 -->
    <ClsModal v-model="showEditLesson" title="修改课节" icon="ri-edit-line" width="520px">
      <div class="form-group-modal">
        <label>课节名称</label>
        <input v-model="editForm.title" type="text" maxlength="48" />
      </div>
      <div class="form-row-2">
        <div class="form-group-modal">
          <label>开始时间</label>
          <el-date-picker
            v-model="editForm.startTime"
            type="datetime"
            format="YYYY-MM-DD HH:mm"
            value-format="YYYY-MM-DD HH:mm:ss"
            :clearable="false"
          />
        </div>
        <div class="form-group-modal">
          <label>时长</label>
          <select v-model.number="editForm.durationMinutes" class="cls-select">
            <option v-for="d in [30, 40, 45, 60, 90, 120, 150, 180]" :key="d" :value="d">{{ d }} 分钟</option>
          </select>
        </div>
      </div>
      <p class="cls-hint">改期后学员会在课表里看到新的时间，并按新时间收到上课提醒。</p>
      <template #footer>
        <button type="button" class="btn-cancel" @click="showEditLesson = false">取消</button>
        <button type="button" class="btn-confirm" :disabled="busy" @click="submitEditLesson">保存</button>
      </template>
    </ClsModal>

    <!-- 添加学员 -->
    <ClsModal v-model="showAddStudents" title="添加学员" icon="ri-user-add-line" width="520px">
      <ContactPicker v-model="newStudentIds" max-height="320px" :exclude-ids="excludeIds" @navigate="showAddStudents = false" />
      <template #footer>
        <button type="button" class="btn-cancel" @click="showAddStudents = false">取消</button>
        <button type="button" class="btn-confirm" :disabled="busy || !newStudentIds.length" @click="submitAddStudents">
          添加 {{ newStudentIds.length || '' }} 人
        </button>
      </template>
    </ClsModal>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import ClsModal from '@/components/classroom/ClsModal.vue'
import LessonCard from '@/components/classroom/LessonCard.vue'
import LessonScheduleForm from '@/components/classroom/LessonScheduleForm.vue'
import CourseDialog from '@/components/classroom/CourseDialog.vue'
import AttendanceDialog from '@/components/classroom/AttendanceDialog.vue'
import HomeworkDialog from '@/components/classroom/HomeworkDialog.vue'
import HomeworkPublishDialog from '@/components/classroom/HomeworkPublishDialog.vue'
import ContactPicker from '@/components/ContactPicker.vue'
import {
  addLessons,
  addStudents,
  archiveCourse,
  cancelLesson,
  checkin,
  getCourse,
  removeStudent,
  updateLesson,
  type ClassCourseDetailRes,
  type ClassLessonInput,
  type ClassLessonVo,
  type ClassStudentVo,
} from '@/api/classroom'
import { enterLesson } from '@/utils/classEnter'
import { formatDateTime } from '@/utils/time'
import { checkinLabel } from '@/utils/classroom'

const route = useRoute()
const router = useRouter()
const courseId = computed(() => Number(route.params.id) || 0)

const detail = ref<ClassCourseDetailRes | null>(null)
const loading = ref(false)
const busy = ref(false)
type TabKey = 'lessons' | 'students' | 'homework' | 'settings'
const tab = ref<TabKey>('lessons')
const now = ref(Date.now())
let tick: ReturnType<typeof setInterval> | null = null
let poll: ReturnType<typeof setInterval> | null = null

const showEdit = ref(false)
const showAttendance = ref(false)
const attendanceLessonId = ref<number | null>(null)
const showHomework = ref(false)
const homeworkId = ref<number | null>(null)
const showPublish = ref(false)
const showAddLessons = ref(false)
const showEditLesson = ref(false)
const showAddStudents = ref(false)

const course = computed(() => detail.value!.course)
const isTeacher = computed(() => detail.value?.course.role === 'teacher')
const archived = computed(() => detail.value?.course.status === 'archived')

const activeLessons = computed(() =>
  (detail.value?.lessons || []).filter((l) => l.state === 'upcoming' || l.state === 'live').sort((a, b) => a.startTime.localeCompare(b.startTime)),
)
const doneLessons = computed(() =>
  (detail.value?.lessons || []).filter((l) => l.state === 'finished' || l.state === 'canceled').sort((a, b) => b.startTime.localeCompare(a.startTime)),
)

const tabs = computed(() => {
  const d = detail.value
  const list: Array<{ key: TabKey; label: string; count: number }> = [
    { key: 'lessons', label: '课节', count: d?.lessons.filter((l) => l.state !== 'canceled').length || 0 },
    { key: 'students', label: '学员', count: d?.students.length || 0 },
    { key: 'homework', label: '作业', count: d?.homework.length || 0 },
  ]
  if (isTeacher.value) list.push({ key: 'settings', label: '设置', count: 0 })
  return list
})

function myStatusLabel(s: string) {
  return s === 'graded' ? '已批改' : s === 'submitted' ? '已提交' : '未提交'
}

async function load() {
  if (!courseId.value) return
  if (!detail.value) loading.value = true
  try {
    detail.value = await getCourse(courseId.value)
  } catch {
    if (!detail.value) detail.value = null
  } finally {
    loading.value = false
  }
}

watch(courseId, () => {
  detail.value = null
  tab.value = 'lessons'
  void load()
})

onMounted(() => {
  void load()
  tick = setInterval(() => (now.value = Date.now()), 1000)
  poll = setInterval(() => {
    if (!document.hidden) void load()
  }, 30_000)
})
onBeforeUnmount(() => {
  if (tick) clearInterval(tick)
  if (poll) clearInterval(poll)
})

const enter = (l: ClassLessonVo) => enterLesson(router, l)

async function doCheckin(l: ClassLessonVo) {
  try {
    const r = await checkin(l.id)
    ElMessage.success(`签到成功：${checkinLabel(r.status)}`)
    await load()
  } catch {
    // 提示已由拦截器给出
  }
}

function openAttendance(l: ClassLessonVo) {
  attendanceLessonId.value = l.id
  showAttendance.value = true
}

function openHomework(id: number) {
  homeworkId.value = id
  showHomework.value = true
}

function afterPublish() {
  tab.value = 'homework'
  void load()
}

// ---- 排课 ----
const addSchedRef = ref<InstanceType<typeof LessonScheduleForm> | null>(null)
const newLessons = ref<ClassLessonInput[]>([])
const newCloudRecord = ref(false)
watch(showAddLessons, (v) => {
  if (v) {
    newLessons.value = []
    newCloudRecord.value = false
  }
})
async function submitAddLessons() {
  const problem = addSchedRef.value?.validate()
  if (problem) {
    ElMessage.warning(problem)
    return
  }
  busy.value = true
  try {
    const res = await addLessons(courseId.value, {
      cloudRecord: newCloudRecord.value,
      lessons: newLessons.value.map((l) => ({ title: (l.title || '').trim(), startTime: l.startTime, durationMinutes: l.durationMinutes })),
    })
    showAddLessons.value = false
    if (res.failed?.length) {
      await ElMessageBox.alert(`有 ${res.failed.length} 节没排成功：${res.failed.join('；')}`, '部分课节未创建', { confirmButtonText: '知道了' }).catch(() => {})
    } else {
      ElMessage.success(`已排 ${res.lessons?.length || 0} 节课`)
    }
    tab.value = 'lessons'
    await load()
  } catch {
    // 提示已由拦截器给出
  } finally {
    busy.value = false
  }
}

// ---- 改期 / 取消 ----
const editForm = reactive({ id: 0, title: '', startTime: '', durationMinutes: 45 })
function openEdit(l: ClassLessonVo) {
  editForm.id = l.id
  editForm.title = l.title
  editForm.durationMinutes = l.durationMinutes
  // 接口给的是带时区的 ISO，表单要业务时区墙钟。
  editForm.startTime = new Date(l.startTime).toLocaleString('sv-SE', { timeZone: 'Asia/Shanghai' })
  showEditLesson.value = true
}
async function submitEditLesson() {
  if (!editForm.startTime) {
    ElMessage.warning('请选择开始时间')
    return
  }
  busy.value = true
  try {
    await updateLesson(editForm.id, { title: editForm.title.trim(), startTime: editForm.startTime, durationMinutes: editForm.durationMinutes })
    ElMessage.success('课节已更新')
    showEditLesson.value = false
    await load()
  } catch {
    // 提示已由拦截器给出
  } finally {
    busy.value = false
  }
}
async function doCancel(l: ClassLessonVo) {
  try {
    await ElMessageBox.confirm(`确定取消「${l.title}」？学员会在课表里看到该节已取消。`, '取消课节', {
      type: 'warning',
      confirmButtonText: '取消这节课',
      cancelButtonText: '返回',
    })
  } catch {
    return
  }
  try {
    await cancelLesson(l.id)
    ElMessage.success('已取消')
    await load()
  } catch {
    // 提示已由拦截器给出
  }
}

// ---- 学员 ----
const newStudentIds = ref<number[]>([])
const excludeIds = computed(() => [course.value.teacherId, ...(detail.value?.students.map((s) => s.userId) || [])])
watch(showAddStudents, (v) => {
  if (v) newStudentIds.value = []
})
async function submitAddStudents() {
  busy.value = true
  try {
    await addStudents(courseId.value, newStudentIds.value)
    ElMessage.success('已添加学员')
    showAddStudents.value = false
    await load()
  } catch {
    // 提示已由拦截器给出
  } finally {
    busy.value = false
  }
}
async function doRemove(s: ClassStudentVo) {
  try {
    await ElMessageBox.confirm(`将「${s.displayName || s.username}」移出课程？其未开始课节的参会资格会一并移除。`, '移出学员', {
      type: 'warning',
      confirmButtonText: '移出',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }
  try {
    await removeStudent(courseId.value, s.userId)
    ElMessage.success('已移出')
    await load()
  } catch {
    // 提示已由拦截器给出
  }
}

async function doArchive() {
  try {
    await ElMessageBox.confirm('结课后课程会移出课表，不能再排课和布置作业。确定结课吗？', '结课', {
      type: 'warning',
      confirmButtonText: '结课',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }
  try {
    await archiveCourse(courseId.value)
    ElMessage.success('已结课')
    await load()
  } catch {
    // 提示已由拦截器给出
  }
}
</script>

<style scoped>
.cd-page { display: flex; flex-direction: column; height: 100%; min-height: 0; padding: 16px 24px 24px; gap: 14px; overflow-y: auto; }
.cd-head { display: flex; align-items: flex-start; gap: 12px; }
.cd-back {
  width: 32px; height: 32px; flex-shrink: 0; display: inline-flex; align-items: center; justify-content: center; border: none;
  border-radius: 8px; background: transparent; color: var(--text-primary); font-size: 22px; cursor: pointer;
}
.cd-back:hover { background: var(--bg-hover); }
.cd-head-main { flex: 1; min-width: 0; }
.cd-name { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; font-size: 20px; font-weight: 700; color: var(--text-primary); }
.cd-desc { margin-top: 4px; font-size: 13px; color: var(--text-secondary); white-space: pre-wrap; word-break: break-word; }
.cd-stats { margin-top: 8px; display: flex; flex-wrap: wrap; gap: 4px 16px; font-size: 12px; color: var(--text-muted); }
.cd-stats i { margin-right: 3px; }
.cd-actions { display: flex; gap: 8px; flex-shrink: 0; }

.cd-tabs { display: flex; gap: 22px; border-bottom: 1px solid var(--border-color); }
.cd-tab { position: relative; padding: 8px 2px 10px; border: none; background: none; font-size: 15px; color: var(--text-secondary); cursor: pointer; }
.cd-tab.on { color: var(--primary-text); font-weight: 700; }
.cd-tab.on::after { content: ''; position: absolute; left: 0; right: 0; bottom: -1px; height: 2px; background: var(--primary); border-radius: 2px; }
.cd-tab em { margin-left: 5px; padding: 0 6px; border-radius: 999px; font-style: normal; font-size: 12px; background: var(--bg-hover); color: var(--text-secondary); }

.cd-body { display: flex; flex-direction: column; gap: 10px; }
.cd-group { margin-top: 4px; font-size: 13px; font-weight: 700; color: var(--text-secondary); }
.cd-bar { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
.cd-empty-btn { margin-top: 12px; }

.cd-students { display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 10px; }
.cd-stu { display: flex; align-items: center; gap: 10px; padding: 10px 12px; border: 1px solid var(--border-color); border-radius: 12px; background: var(--bg-card); }
.cd-avatar {
  width: 32px; height: 32px; border-radius: 50%; flex-shrink: 0; display: inline-flex; align-items: center; justify-content: center;
  background: var(--primary-soft); color: var(--primary-text); font-weight: 700;
}
.cd-stu-name { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--text-primary); }

.cd-hw {
  display: flex; align-items: center; gap: 14px; padding: 12px 14px; cursor: pointer; border-radius: 12px;
  background: var(--bg-card); border: 1px solid var(--border-color);
}
.cd-hw:hover { border-color: var(--primary); }
.cd-hw-main { flex: 1; min-width: 0; }
.cd-hw-title { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; font-size: 15px; font-weight: 600; color: var(--text-primary); }
.cd-hw-sub { margin-top: 4px; display: flex; flex-wrap: wrap; gap: 4px 14px; font-size: 12px; color: var(--text-secondary); }
.cd-score { color: #0f9d6b; font-weight: 600; }
.cd-hw-prog { display: flex; flex-direction: column; align-items: center; font-size: 12px; color: var(--text-muted); }
.cd-hw-prog b { font-size: 16px; color: var(--text-primary); }
.cd-hw-g { margin-top: 2px; }
.cd-hw-arrow { font-size: 20px; color: var(--text-muted); }

.cd-settings { max-width: 640px; }
.cd-set-row {
  display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 14px 16px; border-radius: 12px;
  background: var(--bg-card); border: 1px solid var(--border-color);
}
.cd-set-row p { margin: 4px 0 0; }

@media (max-width: 760px) {
  .cd-page { padding: 12px 14px 20px; }
  .cd-head { flex-wrap: wrap; }
  .cd-actions { width: 100%; }
}
</style>
